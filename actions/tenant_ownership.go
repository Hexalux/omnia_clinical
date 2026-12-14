package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/mails"
	"app/models"
	"app/security"
)

var allowedPreviousOwnerRoles = map[string]bool{
	"medico":       true,
	"admin":        true,
	"tenant_admin": true,
	"enfermeria":   true,
	"recepcion":    true,
	"suspendido":   true,
}

type TransferOwnershipInput struct {
	TenantID             int64
	ToUserID             int64
	ActorUserID          *int64
	ActorType            string // "superadmin" | "owner" | "cli_recovery"
	ActorLabel           string
	PreviousOwnerNewRole string
	UpdateTenantEmail    bool
	Reason               string
	IPAddress            string
}

type TransferOwnershipResult struct {
	TransferID           int64     `json:"transfer_id"`
	TenantID             int64     `json:"tenant_id"`
	TenantName           string    `json:"tenant_name"`
	FromUserID           *int64    `json:"from_user_id"`
	FromUserName         string    `json:"from_user_name"`
	ToUserID             int64     `json:"to_user_id"`
	ToUserName           string    `json:"to_user_name"`
	ToUserEmail          string    `json:"to_user_email"`
	PreviousOwnerNewRole string    `json:"previous_owner_new_role"`
	OccurredAt           time.Time `json:"occurred_at"`
}

type OwnershipTransferEntry struct {
	ID                   int64     `json:"id" db:"id"`
	TenantID             int64     `json:"tenant_id" db:"tenant_id"`
	FromUserID           *int64    `json:"from_user_id" db:"from_user_id"`
	FromUserName         *string   `json:"from_user_name" db:"from_user_name"`
	ToUserID             int64     `json:"to_user_id" db:"to_user_id"`
	ToUserName           *string   `json:"to_user_name" db:"to_user_name"`
	ToUserEmail          *string   `json:"to_user_email" db:"to_user_email"`
	ActorUserID          *int64    `json:"actor_user_id" db:"actor_user_id"`
	ActorName            *string   `json:"actor_name" db:"actor_name"`
	ActorType            string    `json:"actor_type" db:"actor_type"`
	PreviousOwnerNewRole string    `json:"previous_owner_new_role" db:"previous_owner_new_role"`
	Reason               string    `json:"reason" db:"reason"`
	IPAddress            *string   `json:"ip_address" db:"ip_address"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

type OwnershipCandidate struct {
	ID       int64  `json:"id" db:"id"`
	TenantID int64  `json:"tenant_id" db:"tenant_id"`
	Name     string `json:"name" db:"name"`
	Email    string `json:"email" db:"email"`
	Role     string `json:"role" db:"role"`
	IsActive bool   `json:"is_active" db:"is_active"`
}

type ownershipUserRow struct {
	ID       int64  `db:"id"`
	TenantID *int64 `db:"tenant_id"`
	Name     string `db:"name"`
	Email    string `db:"email"`
	Role     string `db:"role"`
	IsActive bool   `db:"is_active"`
}

func TransferOwnership(ctx context.Context, in TransferOwnershipInput) (*TransferOwnershipResult, error) {
	if in.TenantID <= 0 || in.ToUserID <= 0 {
		return nil, errors.New("tenant_id y to_user_id son obligatorios")
	}
	reason := strings.TrimSpace(in.Reason)
	if len(reason) < 10 {
		return nil, errors.New("el motivo del cambio de titularidad debe tener al menos 10 caracteres")
	}

	prevRole := strings.ToLower(strings.TrimSpace(in.PreviousOwnerNewRole))
	if prevRole == "" {
		prevRole = "medico"
	}
	if !allowedPreviousOwnerRoles[prevRole] {
		return nil, fmt.Errorf("rol destino inválido para el titular anterior: %q", prevRole)
	}

	actorType := strings.ToLower(strings.TrimSpace(in.ActorType))
	if actorType != "superadmin" && actorType != "owner" && actorType != "cli_recovery" {
		actorType = "superadmin"
	}

	type tenantRow struct {
		ID          int64   `db:"id"`
		OwnerUserID *int64  `db:"owner_user_id"`
		Name        string  `db:"name"`
		Estado      *string `db:"estado"`
	}

	now := time.Now().UTC()
	var result TransferOwnershipResult
	var prevUser *ownershipUserRow
	var nextUser ownershipUserRow

	err := db.Transaction(ctx, func(txCtx context.Context) error {
		tRow, err := db.SelectOne[tenantRow](txCtx,
			`select id, owner_user_id, name, estado
			 from public.tenants
			 where id = ?
			 for update`,
			in.TenantID,
		)
		if err != nil {
			return errors.New("no se encontró la clínica especificada")
		}
		if tRow.Estado != nil && strings.EqualFold(strings.TrimSpace(*tRow.Estado), "purgado") {
			return errors.New("no se puede transferir la titularidad de una clínica purgada")
		}

		candidate, err := db.SelectOne[ownershipUserRow](txCtx,
			`select id, tenant_id, name, email, coalesce(role,'') as role, coalesce(is_active,true) as is_active
			 from public.users
			 where id = ?
			 for update`,
			in.ToUserID,
		)
		if err != nil {
			return errors.New("no se encontró el usuario candidato a nuevo titular")
		}
		if candidate.TenantID == nil || *candidate.TenantID != tRow.ID {
			return errors.New("el nuevo titular debe pertenecer a la misma clínica")
		}
		if !candidate.IsActive {
			return errors.New("el nuevo titular debe ser un usuario activo")
		}
		candRole := strings.ToLower(strings.TrimSpace(candidate.Role))
		if candRole == "superadmin" || candRole == "super_admin" {
			return errors.New("un Super-Admin de plataforma no puede ser asignado como titular de clínica")
		}
		if tRow.OwnerUserID != nil && *tRow.OwnerUserID == candidate.ID {
			return errors.New("el usuario seleccionado ya es el titular actual de la clínica")
		}

		if tRow.OwnerUserID != nil && *tRow.OwnerUserID > 0 {
			if prev, perr := db.SelectOne[ownershipUserRow](txCtx,
				`select id, tenant_id, name, email, coalesce(role,'') as role, coalesce(is_active,true) as is_active
				 from public.users
				 where id = ?
				 for update`,
				*tRow.OwnerUserID,
			); perr == nil {
				prevUser = &prev
			}
		}

		// Promote new owner to tenant_admin while keeping their medicos profile & clinical permissions intact.
		if _, err := db.Exec(txCtx,
			`update public.users set role = 'tenant_admin', updated_at = ? where id = ?`,
			now, candidate.ID,
		); err != nil {
			return err
		}

		// Transition previous owner (never delete for NOM-024 clinical traceability).
		if prevUser != nil && prevUser.ID != candidate.ID {
			if prevRole == "suspendido" {
				if _, err := db.Exec(txCtx,
					`update public.users set is_active = false, updated_at = ? where id = ?`,
					now, prevUser.ID,
				); err != nil {
					return err
				}
			} else {
				if _, err := db.Exec(txCtx,
					`update public.users set role = ?, updated_at = ? where id = ?`,
					prevRole, now, prevUser.ID,
				); err != nil {
					return err
				}
			}
		}

		if in.UpdateTenantEmail {
			if _, err := db.Exec(txCtx,
				`update public.tenants set owner_user_id = ?, email = ?, updated_at = ? where id = ?`,
				candidate.ID, candidate.Email, now, tRow.ID,
			); err != nil {
				return err
			}
		} else {
			if _, err := db.Exec(txCtx,
				`update public.tenants set owner_user_id = ?, updated_at = ? where id = ?`,
				candidate.ID, now, tRow.ID,
			); err != nil {
				return err
			}
		}

		type idRow struct {
			ID int64 `db:"id"`
		}
		var ipVal any
		if strings.TrimSpace(in.IPAddress) != "" {
			ipVal = strings.TrimSpace(in.IPAddress)
		}
		ins, err := db.SelectOne[idRow](txCtx,
			`insert into public.tenant_ownership_transfers
			 (tenant_id, from_user_id, to_user_id, actor_user_id, actor_type, previous_owner_new_role, reason, ip_address, created_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?)
			 returning id`,
			tRow.ID, tRow.OwnerUserID, candidate.ID, in.ActorUserID, actorType, prevRole, reason, ipVal, now,
		)
		if err != nil {
			return err
		}

		nextUser = candidate
		result = TransferOwnershipResult{
			TransferID:           ins.ID,
			TenantID:             tRow.ID,
			TenantName:           tRow.Name,
			FromUserID:           tRow.OwnerUserID,
			ToUserID:             candidate.ID,
			ToUserName:           candidate.Name,
			ToUserEmail:          candidate.Email,
			PreviousOwnerNewRole: prevRole,
			OccurredAt:           now,
		}
		if prevUser != nil {
			result.FromUserName = prevUser.Name
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = security.RecordAudit(ctx, "tenant.ownership_transferred", "public.tenants", result.TenantID, map[string]any{
		"transfer_id":             result.TransferID,
		"from_user_id":            result.FromUserID,
		"to_user_id":              result.ToUserID,
		"actor_type":              actorType,
		"previous_owner_new_role": prevRole,
		"reason":                  reason,
	})

	notifyOwnershipTransfer(ctx, &result, prevUser, &nextUser, actorType, in.ActorLabel, reason)
	return &result, nil
}

func notifyOwnershipTransfer(
	ctx context.Context,
	res *TransferOwnershipResult,
	prevUser *ownershipUserRow,
	nextUser *ownershipUserRow,
	actorType, actorLabel, reason string,
) {
	baseURL := strings.TrimRight(config.From(ctx).App.URL, "/")
	if baseURL == "" {
		baseURL = "http://localhost"
	}
	panelURL := baseURL + "/administracion"
	if strings.TrimSpace(actorLabel) == "" {
		switch actorType {
		case "superadmin":
			actorLabel = "Super-Admin de plataforma"
		case "cli_recovery":
			actorLabel = "Consola del servidor (CLI On-Premise)"
		default:
			actorLabel = "Titular anterior de la clínica"
		}
	}
	prevName := "Sin titular previo"
	if prevUser != nil && prevUser.Name != "" {
		prevName = prevUser.Name
	}

	newOwner := models.User{Name: nextUser.Name, Email: nextUser.Email}
	_ = mail.To(newOwner).Queue(ctx, mails.TenantOwnershipTransferred{
		ClinicName:           res.TenantName,
		RecipientName:        nextUser.Name,
		IsNewOwner:           true,
		PreviousOwnerName:    prevName,
		NewOwnerName:         nextUser.Name,
		NewOwnerEmail:        nextUser.Email,
		PreviousOwnerNewRole: res.PreviousOwnerNewRole,
		ActorLabel:           actorLabel,
		Reason:               reason,
		OccurredAt:           res.OccurredAt.Format("2006-01-02 15:04:05 UTC"),
		PanelURL:             panelURL,
	})

	if prevUser != nil && strings.TrimSpace(prevUser.Email) != "" {
		oldOwner := models.User{Name: prevUser.Name, Email: prevUser.Email}
		_ = mail.To(oldOwner).Queue(ctx, mails.TenantOwnershipTransferred{
			ClinicName:           res.TenantName,
			RecipientName:        prevUser.Name,
			IsNewOwner:           false,
			PreviousOwnerName:    prevName,
			NewOwnerName:         nextUser.Name,
			NewOwnerEmail:        nextUser.Email,
			PreviousOwnerNewRole: res.PreviousOwnerNewRole,
			ActorLabel:           actorLabel,
			Reason:               reason,
			OccurredAt:           res.OccurredAt.Format("2006-01-02 15:04:05 UTC"),
			PanelURL:             panelURL,
		})
	}
}

func ListOwnershipTransfers(ctx context.Context, tenantID int64, limit int) ([]OwnershipTransferEntry, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	return db.Select[OwnershipTransferEntry](ctx,
		`select tr.id, tr.tenant_id, tr.from_user_id, fu.name as from_user_name,
		        tr.to_user_id, tu.name as to_user_name, tu.email as to_user_email,
		        tr.actor_user_id, au.name as actor_name, tr.actor_type,
		        tr.previous_owner_new_role, tr.reason, tr.ip_address, tr.created_at
		 from public.tenant_ownership_transfers tr
		 left join public.users fu on fu.id = tr.from_user_id
		 left join public.users tu on tu.id = tr.to_user_id
		 left join public.users au on au.id = tr.actor_user_id
		 where tr.tenant_id = ?
		 order by tr.created_at desc, tr.id desc
		 limit ?`,
		tenantID, limit,
	)
}

func ListAllOwnershipCandidates(ctx context.Context) ([]OwnershipCandidate, error) {
	return db.Select[OwnershipCandidate](ctx,
		`select id, tenant_id, name, email, coalesce(role,'') as role, coalesce(is_active,true) as is_active
		 from public.users
		 where tenant_id is not null
		   and coalesce(is_active, true) = true
		   and lower(coalesce(role, '')) not in ('superadmin', 'super_admin')
		 order by tenant_id asc, name asc`,
	)
}
