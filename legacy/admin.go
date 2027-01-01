package legacy

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
)

type AdminTenant struct {
	ID                 int64      `json:"id" db:"id"`
	OwnerUserID        *int64     `json:"owner_user_id" db:"owner_user_id"`
	OwnerName          *string    `json:"owner_name,omitempty" db:"owner_name"`
	OwnerEmail         *string    `json:"owner_email,omitempty" db:"owner_email"`
	Name               string     `json:"name" db:"name"`
	RFC                *string    `json:"rfc" db:"rfc"`
	Email              *string    `json:"email" db:"email"`
	IsActive           bool       `json:"is_active" db:"is_active"`
	Estado             *string    `json:"estado" db:"estado"`
	PlanID             *int64     `json:"plan_id" db:"plan_id"`
	HexafactSyncStatus *string    `json:"hexafact_sync_status" db:"hexafact_sync_status"`
	DeshabilitadoEn    *time.Time `json:"deshabilitado_en,omitempty" db:"deshabilitado_en"`
	PurgarDespuesDe    *time.Time `json:"purgar_despues_de,omitempty" db:"purgar_despues_de"`
	CreatedAt          *time.Time `json:"created_at" db:"created_at"`
}

type AdminPlan struct {
	ID                   int64    `json:"id" db:"id"`
	Nombre               string   `json:"nombre" db:"nombre"`
	Slug                 string   `json:"slug" db:"slug"`
	Descripcion          *string  `json:"descripcion" db:"descripcion"`
	Precio               float64  `json:"precio" db:"precio"`
	LimiteUsuarios       int      `json:"limite_usuarios" db:"limite_usuarios"`
	LimiteMedicos        *int     `json:"limite_medicos" db:"limite_medicos"`
	LimiteConsultorios   *int     `json:"limite_consultorios" db:"limite_consultorios"`
	LimiteCamas          *int     `json:"limite_camas" db:"limite_camas"`
	LimiteCamasUrgencias *int     `json:"limite_camas_urgencias" db:"limite_camas_urgencias"`
	LimiteQuirofanos     *int     `json:"limite_quirofanos" db:"limite_quirofanos"`
	DeploymentMode       string   `json:"deployment_mode" db:"deployment_mode"`
	IsActive             bool     `json:"is_active" db:"is_active"`
	Modulos              []string `json:"modulos" db:"-"`
	ModuloSlugs          []string `json:"modulo_slugs" db:"-"`
}

type AdminSuscripcion struct {
	ID                   int64   `json:"id" db:"id"`
	TenantID             int64   `json:"tenant_id" db:"tenant_id"`
	PlanID               int64   `json:"plan_id" db:"plan_id"`
	Estado               string  `json:"estado" db:"estado"`
	Ciclo                string  `json:"ciclo" db:"ciclo"`
	FechaInicio          string  `json:"fecha_inicio" db:"fecha_inicio"`
	FechaFin             *string `json:"fecha_fin" db:"fecha_fin"`
	DiasGracia           int     `json:"dias_gracia" db:"dias_gracia"`
	PrecioPactado        float64 `json:"precio_pactado" db:"precio_pactado"`
	Moneda               string  `json:"moneda" db:"moneda"`
	EstadoPago           *string `json:"estado_pago" db:"estado_pago"`
	RenovacionAutomatica bool    `json:"renovacion_automatica" db:"renovacion_automatica"`
	AccessStatus         string  `json:"access_status" db:"-"`
	GraceEndsOn          *string `json:"grace_ends_on,omitempty" db:"-"`
	DaysLeft             *int    `json:"days_left,omitempty" db:"-"`
}

type AdminLicencia struct {
	ID             int64   `json:"id" db:"id"`
	CodigoLicencia string  `json:"codigo_licencia" db:"codigo_licencia"`
	TenantID       int64   `json:"tenant_id" db:"tenant_id"`
	ModuloID       int64   `json:"modulo_id" db:"modulo_id"`
	FechaInicio    *string `json:"fecha_inicio" db:"fecha_inicio"`
	FechaFin       *string `json:"fecha_fin" db:"fecha_fin"`
	LimiteUsuarios *int    `json:"limite_usuarios" db:"limite_usuarios"`
	IsActive       bool    `json:"is_active" db:"is_active"`
}

type PlatformBackup struct {
	ID         int64      `json:"id" db:"id"`
	Filename   string     `json:"filename" db:"filename"`
	Status     string     `json:"status" db:"status"`
	SizeBytes  *int64     `json:"size_bytes" db:"size_bytes"`
	SHA256     *string    `json:"sha256" db:"sha256"`
	VerifyOK   *bool      `json:"verify_ok" db:"verify_ok"`
	Trigger    *string    `json:"trigger" db:"trigger"`
	VerifiedAt *time.Time `json:"verified_at" db:"verified_at"`
	FinishedAt *time.Time `json:"finished_at" db:"finished_at"`
}

type PlatformOverview struct {
	TenantsTotal         int `json:"tenants_total"`
	TenantsActivos       int `json:"tenants_activos"`
	PlanesActivos        int `json:"planes_activos"`
	SuscripcionesActivas int `json:"suscripciones_activas"`
	LicenciasActivas     int `json:"licencias_activas"`
	LicenciasVencidas    int `json:"licencias_vencidas"`
	BackupsVerificados   int `json:"backups_verificados"`
}

func ListAdminTenants(ctx context.Context, limit int) ([]AdminTenant, error) {
	limit = clampLimit(limit, 50, 200)
	return db.Select[AdminTenant](Conn(ctx),
		`select t.id, t.owner_user_id, u.name as owner_name, u.email as owner_email,
		        t.name, t.rfc, t.email, coalesce(t.is_active,false) as is_active, t.estado,
		        t.plan_id, t.hexafact_sync_status, t.deshabilitado_en, t.purgar_despues_de, t.created_at
		 from public.tenants t
		 left join public.users u on u.id = t.owner_user_id
		 order by t.id desc limit ?`,
		limit,
	)
}

func ListAdminPlanes(ctx context.Context) ([]AdminPlan, error) {
	planes, err := db.Select[AdminPlan](Conn(ctx),
		`select id, nombre, slug, descripcion, coalesce(precio,0)::float8 as precio, coalesce(limite_usuarios,0) as limite_usuarios,
		        limite_medicos, limite_consultorios, limite_camas, limite_camas_urgencias, limite_quirofanos,
		        coalesce(deployment_mode,'saas') as deployment_mode, coalesce(is_active,false) as is_active
		 from public.planes order by id asc`,
	)
	if err != nil {
		return nil, err
	}
	type pmRow struct {
		PlanID int64  `db:"plan_id"`
		Nombre string `db:"nombre"`
		Slug   string `db:"slug"`
	}
	rows, err := db.Select[pmRow](Conn(ctx),
		`select mp.plan_id, m.nombre, m.slug
		 from public.modulo_plan mp
		 join public.modulos m on m.id = mp.modulo_id
		 order by m.nombre asc`,
	)
	if err == nil {
		byPlan := map[int64][]string{}
		slugsByPlan := map[int64][]string{}
		for _, r := range rows {
			byPlan[r.PlanID] = append(byPlan[r.PlanID], r.Nombre)
			slugsByPlan[r.PlanID] = append(slugsByPlan[r.PlanID], r.Slug)
		}
		for i := range planes {
			planes[i].Modulos = byPlan[planes[i].ID]
			if planes[i].Modulos == nil {
				planes[i].Modulos = []string{}
			}
			planes[i].ModuloSlugs = slugsByPlan[planes[i].ID]
			if planes[i].ModuloSlugs == nil {
				planes[i].ModuloSlugs = []string{}
			}
		}
	}
	return planes, nil
}

// SyncPlanModulesToTenant syncs tenants.plan_id and all Go runtime module keys
// to match the plan's modulo_plan slugs. Modules included in the plan are enabled;
// modules no longer in the plan are disabled (while keeping core seguridad and
// integracion enabled for all plans, matching published commercial plans).
func SyncPlanModulesToTenant(ctx context.Context, tenantID, planID int64, expiresAt *time.Time) error {
	type slugRow struct {
		Slug string `db:"slug"`
	}
	rows, err := db.Select[slugRow](Conn(ctx),
		`select m.slug
		 from public.modulo_plan mp
		 join public.modulos m on m.id = mp.modulo_id
		 where mp.plan_id = ?`,
		planID,
	)
	if err != nil {
		return err
	}
	_, _ = db.Exec(Conn(ctx),
		`update public.tenants set plan_id = ?, updated_at = now() where id = ?`,
		planID, tenantID,
	)
	mapKey := map[string]string{
		"salud":           "expediente",
		"urgencias":       "expediente",
		"hospitalizacion": "expediente",
		"quirofanos":      "expediente",
		"diagnostico":     "expediente",
		"agenda":          "agenda",
		"farmacia":        "farmacia",
		"facturacion":     "facturacion",
		"cuentas":         "facturacion",
		"rrhh":            "facturacion",
		"nomina":          "facturacion",
		"integracion":     "integracion",
		"gobierno":        "seguridad",
		"respaldo":        "seguridad",
	}
	allRuntimeKeys := []string{"expediente", "agenda", "farmacia", "facturacion", "integracion", "seguridad"}
	enabledKeys := map[string]bool{
		"seguridad":   true,
		"integracion": true, // WhatsApp + Mercado Pago + APIs included in all plans
	}
	for _, r := range rows {
		if k, ok := mapKey[strings.ToLower(strings.TrimSpace(r.Slug))]; ok {
			enabledKeys[k] = true
		}
	}
	for _, k := range allRuntimeKeys {
		if err := UpsertAdminTenantModule(ctx, tenantID, k, enabledKeys[k], expiresAt); err != nil {
			return err
		}
	}
	return nil
}

// ComputePlanPrice returns the official MXN price for a plan and billing cycle.
// Annual billing applies the official 20% upfront discount.
func ComputePlanPrice(ctx context.Context, planID int64, ciclo string) (float64, error) {
	type priceRow struct {
		Precio float64 `db:"precio"`
	}
	row, err := db.SelectOne[priceRow](Conn(ctx),
		`select coalesce(precio, 0)::float8 as precio from public.planes where id = ? limit 1`,
		planID,
	)
	if err != nil {
		return 0, err
	}
	base := row.Precio
	if strings.ToLower(strings.TrimSpace(ciclo)) == "anual" {
		return float64(int64(base*12*0.80*100+0.5)) / 100, nil
	}
	return base, nil
}

func ListAdminSuscripciones(ctx context.Context, limit int) ([]AdminSuscripcion, error) {
	limit = clampLimit(limit, 50, 200)
	subs, err := db.Select[AdminSuscripcion](Conn(ctx),
		`select id, tenant_id, plan_id, estado, ciclo, fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
		        coalesce(dias_gracia,10) as dias_gracia,
		        coalesce(precio_pactado,0)::float8 as precio_pactado, coalesce(moneda,'MXN') as moneda,
		        estado_pago, coalesce(renovacion_automatica,false) as renovacion_automatica
		 from public.suscripciones order by id desc limit ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	for i := range subs {
		st := ComputeSubscriptionStatus(subs[i].FechaFin, subs[i].DiasGracia, today)
		subs[i].AccessStatus = st.Access
		subs[i].GraceEndsOn = st.GraceEndsOn
		subs[i].DaysLeft = st.DaysLeft
	}
	return subs, nil
}

func ListAdminLicencias(ctx context.Context, limit int) ([]AdminLicencia, error) {
	limit = clampLimit(limit, 50, 200)
	return db.Select[AdminLicencia](Conn(ctx),
		`select id, codigo_licencia, tenant_id, modulo_id, fecha_inicio::text as fecha_inicio,
		        fecha_fin::text as fecha_fin, limite_usuarios, coalesce(is_active,false) as is_active
		 from public.licencias order by id desc limit ?`,
		limit,
	)
}

func ListPlatformBackups(ctx context.Context, limit int) ([]PlatformBackup, error) {
	limit = clampLimit(limit, 20, 100)
	return db.Select[PlatformBackup](Conn(ctx),
		`select id, filename, status, size_bytes, sha256, verify_ok, trigger, verified_at, finished_at
		 from public.platform_backups order by id desc limit ?`,
		limit,
	)
}

func countQuery(ctx context.Context, sql string) (int, error) {
	type row struct {
		C int `db:"c"`
	}
	r, err := db.SelectOne[row](Conn(ctx), sql)
	if err != nil {
		return 0, err
	}
	return r.C, nil
}

func GetPlatformOverview(ctx context.Context) (PlatformOverview, error) {
	var ov PlatformOverview
	var err error
	if ov.TenantsTotal, err = countQuery(ctx, `select count(*)::int as c from public.tenants`); err != nil {
		return ov, err
	}
	if ov.TenantsActivos, err = countQuery(ctx, `select count(*)::int as c from public.tenants where is_active = true`); err != nil {
		return ov, err
	}
	if ov.PlanesActivos, err = countQuery(ctx, `select count(*)::int as c from public.planes where is_active = true`); err != nil {
		return ov, err
	}
	if ov.SuscripcionesActivas, err = countQuery(ctx, `select count(*)::int as c from public.suscripciones where estado = 'activa'`); err != nil {
		return ov, err
	}
	if ov.LicenciasActivas, err = countQuery(ctx, `select count(*)::int as c from public.licencias where is_active = true`); err != nil {
		return ov, err
	}
	if ov.LicenciasVencidas, err = countQuery(ctx, `select count(*)::int as c from public.licencias where is_active = true and fecha_fin is not null and fecha_fin < current_date`); err != nil {
		return ov, err
	}
	if ov.BackupsVerificados, err = countQuery(ctx, `select count(*)::int as c from public.platform_backups where verify_ok = true`); err != nil {
		return ov, err
	}
	return ov, nil
}

type AdminModulo struct {
	ID       int64  `json:"id" db:"id"`
	Nombre   string `json:"nombre" db:"nombre"`
	Slug     string `json:"slug" db:"slug"`
	IsActive bool   `json:"is_active" db:"is_active"`
}

type AdminAuditEntry struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   *int64    `json:"tenant_id" db:"tenant_id"`
	UserID     *int64    `json:"user_id" db:"user_id"`
	Action     string    `json:"action" db:"action"`
	Resource   *string   `json:"resource" db:"resource"`
	ResourceID *int64    `json:"resource_id" db:"resource_id"`
	IPAddress  *string   `json:"ip_address" db:"ip_address"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type AdminTenantModule struct {
	ID        int64      `json:"id" db:"id"`
	TenantID  int64      `json:"tenant_id" db:"tenant_id"`
	ModuleKey string     `json:"module_key" db:"module_key"`
	Enabled   bool       `json:"enabled" db:"enabled"`
	ExpiresAt *time.Time `json:"expires_at" db:"expires_at"`
}

func ListAdminModulos(ctx context.Context) ([]AdminModulo, error) {
	return db.Select[AdminModulo](Conn(ctx),
		`select id, nombre, slug, coalesce(is_active,true) as is_active
		 from public.modulos order by nombre asc`,
	)
}

func ListAdminTenantModules(ctx context.Context, limit int) ([]AdminTenantModule, error) {
	limit = clampLimit(limit, 100, 500)
	return db.Select[AdminTenantModule](Conn(ctx),
		`select id, tenant_id, module_key, coalesce(enabled,false) as enabled, expires_at
		 from public.tenant_modules order by tenant_id asc, module_key asc limit ?`,
		limit,
	)
}

func UpsertAdminTenantModule(ctx context.Context, tenantID int64, moduleKey string, enabled bool, expiresAt *time.Time) error {
	_, err := db.Exec(Conn(ctx),
		`insert into public.tenant_modules (tenant_id, module_key, enabled, expires_at, created_at, updated_at)
		 values (?, ?, ?, ?, now(), now())
		 on conflict (tenant_id, module_key)
		 do update set enabled = excluded.enabled, expires_at = excluded.expires_at, updated_at = now()`,
		tenantID, strings.ToLower(strings.TrimSpace(moduleKey)), enabled, expiresAt,
	)
	return err
}

func UpdateAdminTenant(ctx context.Context, id int64, name, email, rfc string) (AdminTenant, error) {
	return db.SelectOne[AdminTenant](Conn(ctx),
		`update public.tenants
		 set name = ?, email = ?, rfc = ?, updated_at = now()
		 where id = ?
		 returning id, name, rfc, email, coalesce(is_active,false) as is_active, estado, plan_id, hexafact_sync_status, created_at`,
		strings.TrimSpace(name), strings.TrimSpace(email), nullableStr(strings.ToUpper(strings.TrimSpace(rfc))), id,
	)
}

func ToggleAdminPlan(ctx context.Context, id int64, active bool) (AdminPlan, error) {
	return db.SelectOne[AdminPlan](Conn(ctx),
		`update public.planes
		 set is_active = ?, updated_at = now()
		 where id = ?
		 returning id, nombre, slug, descripcion, coalesce(precio,0)::float8 as precio, coalesce(limite_usuarios,0) as limite_usuarios,
		           limite_medicos, limite_consultorios, limite_camas, limite_camas_urgencias, limite_quirofanos,
		           coalesce(deployment_mode,'saas') as deployment_mode, coalesce(is_active,false) as is_active`,
		active, id,
	)
}

func ToggleAdminLicencia(ctx context.Context, id int64, active bool) (AdminLicencia, error) {
	return db.SelectOne[AdminLicencia](Conn(ctx),
		`update public.licencias
		 set is_active = ?, updated_at = now()
		 where id = ?
		 returning id, codigo_licencia::text as codigo_licencia, tenant_id, modulo_id,
		           fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
		           limite_usuarios, coalesce(is_active,false) as is_active`,
		active, id,
	)
}

func UpdateAdminSuscripcionEstado(ctx context.Context, id int64, estado string) (AdminSuscripcion, error) {
	return db.SelectOne[AdminSuscripcion](Conn(ctx),
		`update public.suscripciones
		 set estado = ?, updated_at = now()
		 where id = ?
		 returning id, tenant_id, plan_id, estado, ciclo, fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
		           coalesce(precio_pactado,0)::float8 as precio_pactado, coalesce(moneda,'MXN') as moneda,
		           estado_pago, coalesce(renovacion_automatica,false) as renovacion_automatica`,
		strings.TrimSpace(estado), id,
	)
}

func RenewAdminSuscripcion(ctx context.Context, id int64, months int) (AdminSuscripcion, error) {
	if months <= 0 {
		months = 1
	}
	sub, err := db.SelectOne[AdminSuscripcion](Conn(ctx),
		`update public.suscripciones
		 set estado = 'activa',
		     fecha_fin = (greatest(coalesce(fecha_fin, current_date), current_date) + (? || ' months')::interval)::date,
		     updated_at = now()
		 where id = ?
		 returning id, tenant_id, plan_id, estado, ciclo, fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
		           coalesce(precio_pactado,0)::float8 as precio_pactado, coalesce(moneda,'MXN') as moneda,
		           estado_pago, coalesce(renovacion_automatica,false) as renovacion_automatica`,
		months, id,
	)
	if err != nil {
		return sub, err
	}
	if sub.FechaFin != nil && *sub.FechaFin != "" {
		if parsed, perr := time.Parse("2006-01-02", *sub.FechaFin); perr == nil {
			exp := parsed.AddDate(0, 0, sub.DiasGracia+1)
			_, _ = db.Exec(Conn(ctx),
				`update public.tenant_modules
				 set expires_at = ?, updated_at = now()
				 where tenant_id = ? and enabled = true`,
				exp, sub.TenantID,
			)
		}
	}
	return sub, nil
}

// ModuleExpiryWithGrace returns fecha_fin + graceDays + 1 day (matching Mozzarella Cloud's
// syncLicense) so plan-managed modules stay readable through the paid period and grace window.
func ModuleExpiryWithGrace(fechaFin string, graceDays int) *time.Time {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(fechaFin))
	if err != nil {
		return nil
	}
	if graceDays < 0 {
		graceDays = 0
	}
	t := parsed.AddDate(0, 0, graceDays+1)
	return &t
}

type AssignTenantPlanInput struct {
	TenantID      int64
	PlanID        int64
	Ciclo         string
	FechaInicio   string
	FechaFin      string
	DiasGracia    int
	HasPrecio     bool
	PrecioPactado float64
	Notes         string
}

// AssignTenantPlan mirrors Mozzarella Cloud's SubscriptionsService.assign():
// upserts the tenant's active subscription (no duplicate rows) and syncs all
// runtime modules immediately using a grace-aware expires_at.
func AssignTenantPlan(ctx context.Context, actorUserID int64, in AssignTenantPlanInput) (AdminSuscripcion, error) {
	if in.TenantID <= 0 || in.PlanID <= 0 {
		return AdminSuscripcion{}, errors.New("clínica y plan son obligatorios")
	}
	type planInfo struct {
		ID     int64   `db:"id"`
		Slug   string  `db:"slug"`
		Precio float64 `db:"precio"`
	}
	plan, err := db.SelectOne[planInfo](Conn(ctx),
		`select id, slug, coalesce(precio, 0)::float8 as precio from public.planes where id = ? limit 1`,
		in.PlanID,
	)
	if err != nil {
		return AdminSuscripcion{}, errors.New("plan no válido")
	}
	ciclo := strings.ToLower(strings.TrimSpace(in.Ciclo))
	switch ciclo {
	case "mensual", "anual", "prueba_60", "cortesia":
	default:
		ciclo = "mensual"
	}
	if ciclo == "prueba_60" && plan.Slug == "corporativo-on-premise" {
		return AdminSuscripcion{}, errors.New("el plan Corporativo On-Premise no incluye prueba gratuita de 60 días")
	}
	diasGracia := in.DiasGracia
	if diasGracia < 0 {
		diasGracia = 0
	}
	if diasGracia > 60 {
		diasGracia = 60
	}

	now := time.Now().UTC()
	fechaInicio := strings.TrimSpace(in.FechaInicio)
	if fechaInicio == "" {
		fechaInicio = now.Format("2006-01-02")
	}
	fechaFin := strings.TrimSpace(in.FechaFin)
	if fechaFin == "" {
		start, perr := time.Parse("2006-01-02", fechaInicio)
		if perr != nil {
			start = now
			fechaInicio = now.Format("2006-01-02")
		}
		switch ciclo {
		case "prueba_60":
			fechaFin = start.AddDate(0, 0, 60).Format("2006-01-02")
		case "anual":
			fechaFin = start.AddDate(1, 0, 0).Format("2006-01-02")
		default:
			fechaFin = start.AddDate(0, 1, 0).Format("2006-01-02")
		}
	}

	precio := in.PrecioPactado
	isZeroCycle := ciclo == "prueba_60" || ciclo == "cortesia"
	if !isZeroCycle && plan.Slug == "corporativo-on-premise" && (!in.HasPrecio || precio <= 0) {
		return AdminSuscripcion{}, errors.New("para Corporativo On-Premise debes capturar el precio pactado en MXN")
	}
	if isZeroCycle {
		precio = 0
	} else if !in.HasPrecio || precio <= 0 {
		if computed, cerr := ComputePlanPrice(ctx, in.PlanID, ciclo); cerr == nil {
			precio = computed
		}
	}

	estadoPago := "pagado"
	switch ciclo {
	case "prueba_60":
		estadoPago = "prueba"
	case "cortesia":
		estadoPago = "cortesia"
	}

	var existingID int64
	type idRow struct {
		ID int64 `db:"id"`
	}
	if ex, eerr := db.SelectOne[idRow](Conn(ctx),
		`select id from public.suscripciones where tenant_id = ? order by id desc limit 1`,
		in.TenantID,
	); eerr == nil {
		existingID = ex.ID
	}

	var sub AdminSuscripcion
	if existingID > 0 {
		sub, err = db.SelectOne[AdminSuscripcion](Conn(ctx),
			`update public.suscripciones
			 set plan_id = ?,
			     estado = 'activa',
			     ciclo = ?,
			     fecha_inicio = ?::date,
			     fecha_fin = ?::date,
			     dias_gracia = ?,
			     precio_pactado = ?,
			     estado_pago = ?,
			     notas = nullif(?, ''),
			     updated_at = now()
			 where id = ?
			 returning id, tenant_id, plan_id, estado, ciclo, fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
			           coalesce(dias_gracia,10) as dias_gracia,
			           coalesce(precio_pactado,0)::float8 as precio_pactado, coalesce(moneda,'MXN') as moneda,
			           estado_pago, coalesce(renovacion_automatica,false) as renovacion_automatica`,
			in.PlanID, ciclo, fechaInicio, fechaFin, diasGracia, precio, estadoPago, strings.TrimSpace(in.Notes), existingID,
		)
	} else {
		sub, err = db.SelectOne[AdminSuscripcion](Conn(ctx),
			`insert into public.suscripciones (
				tenant_id, plan_id, estado, ciclo, fecha_inicio, fecha_fin, dias_gracia,
				precio_pactado, moneda, estado_pago, renovacion_automatica, notas, creada_por, created_at, updated_at
			) values (?, ?, 'activa', ?, ?::date, ?::date, ?, ?, 'MXN', ?, false, nullif(?, ''), nullif(?, 0), now(), now())
			returning id, tenant_id, plan_id, estado, ciclo, fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
			          coalesce(dias_gracia,10) as dias_gracia,
			          coalesce(precio_pactado,0)::float8 as precio_pactado, coalesce(moneda,'MXN') as moneda,
			          estado_pago, coalesce(renovacion_automatica,false) as renovacion_automatica`,
			in.TenantID, in.PlanID, ciclo, fechaInicio, fechaFin, diasGracia, precio, estadoPago, strings.TrimSpace(in.Notes), actorUserID,
		)
	}
	if err != nil {
		return AdminSuscripcion{}, err
	}

	expPtr := ModuleExpiryWithGrace(fechaFin, diasGracia)
	if err := SyncPlanModulesToTenant(ctx, in.TenantID, in.PlanID, expPtr); err != nil {
		return sub, err
	}
	return sub, nil
}

func ListPlatformAuditLogs(ctx context.Context, limit int) ([]AdminAuditEntry, error) {
	limit = clampLimit(limit, 50, 200)
	return db.Select[AdminAuditEntry](Conn(ctx),
		`select id, tenant_id, user_id, action, resource, resource_id, ip_address, created_at
		 from public.audit_logs order by id desc limit ?`,
		limit,
	)
}
