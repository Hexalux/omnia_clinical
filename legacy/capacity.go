package legacy

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
)

type TenantAddon struct {
	ID        int64      `json:"id" db:"id"`
	TenantID  int64      `json:"tenant_id" db:"tenant_id"`
	AddonType string     `json:"addon_type" db:"addon_type"` // usuarios | medicos | camas_hospitalizacion | camas_urgencias | quirofanos
	Quantity  int        `json:"quantity" db:"quantity"`
	Precio    float64    `json:"precio" db:"precio"`
	IsActive  bool       `json:"is_active" db:"is_active"`
	ExpiresAt *string    `json:"expires_at" db:"expires_at"`
	CreatedAt *time.Time `json:"created_at" db:"created_at"`
}

type CreateTenantAddonInput struct {
	TenantID  int64
	AddonType string
	Quantity  int
	Precio    float64
	ExpiresAt string
}

// TenantCapacity represents effective capacity (Plan + Active Add-ons) vs current live usage.
// A limit of -1 means unlimited (e.g. Corporativo On-Premise or NULL in plan).
type TenantCapacity struct {
	PlanName          string `json:"plan_name"`
	DeploymentMode    string `json:"deployment_mode"`
	UsersUsed         int    `json:"users_used"`
	UsersLimit        int    `json:"users_limit"`
	MedicosUsed       int    `json:"medicos_used"`
	MedicosLimit      int    `json:"medicos_limit"`
	SedesUsed         int    `json:"sedes_used"`
	SedesLimit        int    `json:"sedes_limit"`
	ConsultoriosUsed  int    `json:"consultorios_used"`
	ConsultoriosLimit int    `json:"consultorios_limit"`
	CamasHospUsed     int    `json:"camas_hosp_used"`
	CamasHospLimit    int    `json:"camas_hosp_limit"`
	CamasUrgUsed      int    `json:"camas_urg_used"`
	CamasUrgLimit     int    `json:"camas_urg_limit"`
	QuirofanosUsed    int    `json:"quirofanos_used"`
	QuirofanosLimit   int    `json:"quirofanos_limit"`
	StorageLimitMB    int    `json:"storage_limit_mb"`
}

func ListAdminTenantAddons(ctx context.Context, limit int) ([]TenantAddon, error) {
	limit = clampLimit(limit, 100, 300)
	return db.Select[TenantAddon](Conn(ctx),
		`select id, tenant_id, addon_type, quantity, coalesce(precio,0)::float8 as precio,
		        coalesce(is_active,true) as is_active, expires_at::text as expires_at, created_at
		 from public.tenant_addons
		 order by id desc limit ?`,
		limit,
	)
}

func ListTenantAddonsForTenant(ctx context.Context, tenantID int64) ([]TenantAddon, error) {
	return db.Select[TenantAddon](Conn(ctx),
		`select id, tenant_id, addon_type, quantity, coalesce(precio,0)::float8 as precio,
		        coalesce(is_active,true) as is_active, expires_at::text as expires_at, created_at
		 from public.tenant_addons
		 where tenant_id = ?
		 order by id desc`,
		tenantID,
	)
}

func CreateAdminTenantAddon(ctx context.Context, in CreateTenantAddonInput) (TenantAddon, error) {
	qty := in.Quantity
	if qty <= 0 {
		qty = 1
	}
	var exp any
	if strings.TrimSpace(in.ExpiresAt) != "" {
		exp = strings.TrimSpace(in.ExpiresAt)
	}
	return db.SelectOne[TenantAddon](Conn(ctx),
		`insert into public.tenant_addons (tenant_id, addon_type, quantity, precio, is_active, expires_at, created_at, updated_at)
		 values (?, ?, ?, ?, true, ?::date, now(), now())
		 returning id, tenant_id, addon_type, quantity, coalesce(precio,0)::float8 as precio,
		           coalesce(is_active,true) as is_active, expires_at::text as expires_at, created_at`,
		in.TenantID, strings.ToLower(strings.TrimSpace(in.AddonType)), qty, in.Precio, exp,
	)
}

func ToggleAdminTenantAddon(ctx context.Context, id int64, active bool) (TenantAddon, error) {
	return db.SelectOne[TenantAddon](Conn(ctx),
		`update public.tenant_addons
		 set is_active = ?, updated_at = now()
		 where id = ?
		 returning id, tenant_id, addon_type, quantity, coalesce(precio,0)::float8 as precio,
		           coalesce(is_active,true) as is_active, expires_at::text as expires_at, created_at`,
		active, id,
	)
}

func IsUserActive(ctx context.Context, userID int64) bool {
	type row struct {
		Active bool `db:"active"`
	}
	r, err := db.SelectOne[row](Conn(ctx), `select coalesce(is_active, true) as active from public.users where id = ?`, userID)
	if err != nil {
		return true
	}
	return r.Active
}

func ToggleTenantUserActive(ctx context.Context, tenantID, userID int64, active bool) error {
	return WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update public.users set is_active = ?, updated_at = now() where tenant_id = ? and id = ?`,
			active, tenantID, userID,
		)
		return err
	})
}

func GetTenantCapacity(ctx context.Context, tenantID int64) TenantCapacity {
	capOut := TenantCapacity{
		PlanName:          "Sin plan asignado",
		DeploymentMode:    "saas",
		UsersLimit:        -1,
		MedicosLimit:      -1,
		SedesLimit:        -1,
		ConsultoriosLimit: -1,
		CamasHospLimit:    -1,
		CamasUrgLimit:     -1,
		QuirofanosLimit:   -1,
		StorageLimitMB:    -1,
	}

	type planRow struct {
		Nombre             string `db:"nombre"`
		Slug               string `db:"slug"`
		DeploymentMode     string `db:"deployment_mode"`
		LimiteUsuarios     int    `db:"limite_usuarios"`
		LimiteMedicos      *int   `db:"limite_medicos"`
		LimiteSedes        *int   `db:"limite_sedes"`
		LimiteConsultorios *int   `db:"limite_consultorios"`
		LimiteCamas        *int   `db:"limite_camas"`
		LimiteCamasUrg     *int   `db:"limite_camas_urgencias"`
		LimiteQuirofanos   *int   `db:"limite_quirofanos"`
		LimiteStorageMB    *int   `db:"limite_storage_mb"`
	}

	plan, err := db.SelectOne[planRow](Conn(ctx),
		`select p.nombre, p.slug, coalesce(p.deployment_mode,'saas') as deployment_mode,
		        coalesce(p.limite_usuarios,0) as limite_usuarios,
		        p.limite_medicos, p.limite_sedes, p.limite_consultorios,
		        p.limite_camas, p.limite_camas_urgencias, p.limite_quirofanos,
		        p.limite_storage_mb
		 from public.suscripciones s
		 join public.planes p on p.id = s.plan_id
		 where s.tenant_id = ? and s.estado = 'activa'
		 order by s.id desc limit 1`,
		tenantID,
	)
	if err != nil {
		plan, err = db.SelectOne[planRow](Conn(ctx),
			`select p.nombre, p.slug, coalesce(p.deployment_mode,'saas') as deployment_mode,
			        coalesce(p.limite_usuarios,0) as limite_usuarios,
			        p.limite_medicos, p.limite_sedes, p.limite_consultorios,
			        p.limite_camas, p.limite_camas_urgencias, p.limite_quirofanos,
			        p.limite_storage_mb
			 from public.tenants t
			 join public.planes p on p.id = t.plan_id
			 where t.id = ? limit 1`,
			tenantID,
		)
	}

	if err == nil {
		capOut.PlanName = plan.Nombre
		capOut.DeploymentMode = plan.DeploymentMode
		if plan.LimiteUsuarios > 0 {
			capOut.UsersLimit = plan.LimiteUsuarios
		}
		if plan.LimiteMedicos != nil {
			capOut.MedicosLimit = *plan.LimiteMedicos
		}
		if plan.LimiteSedes != nil {
			capOut.SedesLimit = *plan.LimiteSedes
		} else if plan.LimiteConsultorios != nil {
			capOut.SedesLimit = *plan.LimiteConsultorios
		}
		if plan.LimiteConsultorios != nil {
			capOut.ConsultoriosLimit = *plan.LimiteConsultorios
		}
		if plan.LimiteCamas != nil {
			capOut.CamasHospLimit = *plan.LimiteCamas
		}
		if plan.LimiteCamasUrg != nil {
			capOut.CamasUrgLimit = *plan.LimiteCamasUrg
		}
		if plan.LimiteQuirofanos != nil {
			capOut.QuirofanosLimit = *plan.LimiteQuirofanos
		}
		if plan.LimiteStorageMB != nil && *plan.LimiteStorageMB > 0 {
			capOut.StorageLimitMB = *plan.LimiteStorageMB
		}
	}

	// Sum active add-ons for this tenant
	type addonSum struct {
		AddonType string `db:"addon_type"`
		Total     int    `db:"total"`
	}
	addons, err := db.Select[addonSum](Conn(ctx),
		`select addon_type, coalesce(sum(quantity),0)::int as total
		 from public.tenant_addons
		 where tenant_id = ? and is_active = true
		   and (expires_at is null or expires_at >= current_date)
		 group by addon_type`,
		tenantID,
	)
	if err == nil {
		add := func(cur, extra int) int {
			if cur < 0 {
				return cur
			}
			return cur + extra
		}
		for _, a := range addons {
			switch a.AddonType {
			case "usuarios":
				capOut.UsersLimit = add(capOut.UsersLimit, a.Total)
			case "medicos":
				capOut.MedicosLimit = add(capOut.MedicosLimit, a.Total)
			case "sedes":
				capOut.SedesLimit = add(capOut.SedesLimit, a.Total)
			case "consultorios":
				capOut.ConsultoriosLimit = add(capOut.ConsultoriosLimit, a.Total)
			case "camas_hospitalizacion":
				capOut.CamasHospLimit = add(capOut.CamasHospLimit, a.Total)
			case "camas_urgencias":
				capOut.CamasUrgLimit = add(capOut.CamasUrgLimit, a.Total)
			case "quirofanos":
				capOut.QuirofanosLimit = add(capOut.QuirofanosLimit, a.Total)
			case "storage_gb":
				capOut.StorageLimitMB = add(capOut.StorageLimitMB, a.Total*1024)
			}
		}
	}

	type countRow struct {
		C int `db:"c"`
	}
	if r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(*)::int as c from public.users where tenant_id = ? and coalesce(is_active,true) = true`, tenantID); err == nil {
		capOut.UsersUsed = r.C
	}
	if r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(*)::int as c from salud.medicos where tenant_id = ? and deleted_at is null`, tenantID); err == nil {
		capOut.MedicosUsed = r.C
	}
	if r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(*)::int as c from public.users where tenant_id = ? and coalesce(is_active,true) = true and lower(coalesce(role,'')) = 'medico'`, tenantID); err == nil && r.C > capOut.MedicosUsed {
		capOut.MedicosUsed = r.C
	}
	if r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(*)::int as c from public.sucursales where tenant_id = ? and coalesce(is_active,true) = true`, tenantID); err == nil {
		capOut.SedesUsed = r.C
	}
	_ = WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if r, err := db.SelectOne[countRow](txCtx,
			`select count(*)::int as c from salud.consultorios where tenant_id = ? and coalesce(activo,true) = true`, tenantID); err == nil {
			capOut.ConsultoriosUsed = r.C
		}
		return nil
	})
	if r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(*)::int as c from salud.camas where tenant_id = ? and coalesce(tipo_cama,'hospitalizacion') not like 'urgencias%'`, tenantID); err == nil {
		capOut.CamasHospUsed = r.C
	}
	if r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(*)::int as c from salud.camas where tenant_id = ? and coalesce(tipo_cama,'hospitalizacion') like 'urgencias%'`, tenantID); err == nil {
		capOut.CamasUrgUsed = r.C
	}
	if r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(distinct lower(trim(sala)))::int as c from public.quirofano_casos where tenant_id = ? and estado not in ('finalizado','cancelado')`, tenantID); err == nil {
		capOut.QuirofanosUsed = r.C
	}

	return capOut
}

func HasActiveQuirofanoSala(ctx context.Context, tenantID int64, sala string) bool {
	type countRow struct {
		C int `db:"c"`
	}
	r, err := db.SelectOne[countRow](Conn(ctx),
		`select count(*)::int as c from public.quirofano_casos where tenant_id = ? and lower(trim(sala)) = lower(trim(?)) and estado not in ('finalizado','cancelado')`,
		tenantID, sala,
	)
	return err == nil && r.C > 0
}

func UpdateBedTipoCama(ctx context.Context, tenantID, bedID int64, tipoCama string) error {
	tipoCama = strings.ToLower(strings.TrimSpace(tipoCama))
	if tipoCama == "" {
		tipoCama = "hospitalizacion"
	}
	return WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		return SetBedTipoCamaTx(txCtx, tenantID, bedID, tipoCama)
	})
}

// SetBedTipoCamaTx sets a bed's type inside the tenant transaction carried by txCtx.
func SetBedTipoCamaTx(txCtx context.Context, tenantID, bedID int64, tipoCama string) error {
	tipoCama = strings.ToLower(strings.TrimSpace(tipoCama))
	if tipoCama == "" {
		tipoCama = "hospitalizacion"
	}
	_, err := db.Exec(txCtx, `update salud.camas set tipo_cama = ? where tenant_id = ? and id = ?`, tipoCama, tenantID, bedID)
	return err
}
