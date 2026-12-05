package certification

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
)

func allGuideCodes() []string {
	codes := make([]string, 0, len(OfficialGuides))
	for _, g := range OfficialGuides {
		codes = append(codes, g.Code)
	}
	return codes
}

// AllowedGuidesForUser resolves which GIIS guides are authorized for a user
// based on their role, professional profile, medical specialty, and tenant overrides
// (1:1 port of EspecialidadGuiaResolver::allowedGuidesFor).
func AllowedGuidesForUser(ctx context.Context, tenantID, userID int64, role string) ([]GuideInfo, error) {
	lowerRole := strings.ToLower(strings.TrimSpace(role))
	if lowerRole == "superadmin" || lowerRole == "super-admin" || lowerRole == "admin" || lowerRole == "tenant-admin" {
		return OfficialGuides, nil
	}

	type perfilRow struct {
		EspecialidadID *int64  `db:"especialidad_id"`
		Especialidad   *string `db:"especialidad"`
	}
	perfil, err := db.SelectOne[perfilRow](ctx,
		`select especialidad_id, especialidad from salud.perfiles_profesionales where tenant_id = ? and user_id = ? limit 1`,
		tenantID, userID,
	)
	if err != nil {
		if db.IsNotFound(err) {
			return OfficialGuides, nil
		}
		return nil, err
	}

	var espID int64
	if perfil.EspecialidadID != nil && *perfil.EspecialidadID > 0 {
		espID = *perfil.EspecialidadID
	} else if perfil.Especialidad != nil && strings.TrimSpace(*perfil.Especialidad) != "" {
		if id, err := db.SelectOne[int64](ctx,
			`select id from salud.especialidades_medicas where (tenant_id = ? or tenant_id is null) and activo = true and lower(nombre) = lower(?) order by tenant_id nulls last limit 1`,
			tenantID, strings.TrimSpace(*perfil.Especialidad),
		); err == nil {
			espID = id
		}
	}

	if espID <= 0 {
		return []GuideInfo{OfficialGuides[0]}, nil
	}

	codes, err := ActiveGuideCodesForSpecialty(ctx, tenantID, espID)
	if err != nil {
		return nil, err
	}
	if len(codes) == 0 {
		return []GuideInfo{OfficialGuides[0]}, nil
	}

	out := make([]GuideInfo, 0, len(codes))
	for _, g := range OfficialGuides {
		if slices.Contains(codes, g.Code) {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return []GuideInfo{OfficialGuides[0]}, nil
	}
	return out, nil
}

// ActiveGuideCodesForSpecialty prioritizes tenant overrides over global defaults.
func ActiveGuideCodesForSpecialty(ctx context.Context, tenantID, especialidadID int64) ([]string, error) {
	type guideRow struct {
		GuiaTipo string `db:"guia_tipo"`
		Activo   bool   `db:"activo"`
	}

	tenantRows, err := db.Select[guideRow](ctx,
		`select guia_tipo, activo from salud.especialidad_guia_dgis where tenant_id = ? and especialidad_id = ?`,
		tenantID, especialidadID,
	)
	if err != nil {
		return nil, err
	}

	if len(tenantRows) > 0 {
		active := make([]string, 0, len(tenantRows))
		for _, r := range tenantRows {
			if r.Activo {
				active = append(active, r.GuiaTipo)
			}
		}
		return active, nil
	}

	globalRows, err := db.Select[guideRow](ctx,
		`select guia_tipo, activo from salud.especialidad_guia_dgis where tenant_id is null and especialidad_id = ? and activo = true`,
		especialidadID,
	)
	if err != nil {
		return nil, err
	}
	active := make([]string, 0, len(globalRows))
	for _, r := range globalRows {
		active = append(active, r.GuiaTipo)
	}
	return active, nil
}

// SyncSpecialtyGuides synchronizes the tenant's GIIS guide matrix for a specialty.
func SyncSpecialtyGuides(ctx context.Context, tenantID, especialidadID int64, selected []string) error {
	valid := allGuideCodes()
	now := time.Now().UTC()

	return db.Transaction(ctx, func(txCtx context.Context) error {
		for _, guia := range valid {
			active := slices.Contains(selected, guia)
			existingID, err := db.SelectOne[int64](txCtx,
				`select id from salud.especialidad_guia_dgis where tenant_id = ? and especialidad_id = ? and guia_tipo = ? limit 1`,
				tenantID, especialidadID, guia,
			)
			if err != nil {
				if !db.IsNotFound(err) {
					return err
				}
				if _, err := db.Exec(txCtx,
					`insert into salud.especialidad_guia_dgis (tenant_id, especialidad_id, guia_tipo, activo, created_at, updated_at) values (?, ?, ?, ?, ?, ?)`,
					tenantID, especialidadID, guia, active, now, now,
				); err != nil {
					return err
				}
			} else {
				if _, err := db.Exec(txCtx,
					`update salud.especialidad_guia_dgis set activo = ?, updated_at = ? where id = ?`,
					active, now, existingID,
				); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
