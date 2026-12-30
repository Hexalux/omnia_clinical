package legacy

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
)

type TenantUserItem struct {
	ID                     int64      `json:"id" db:"id"`
	TenantID               int64      `json:"tenant_id" db:"tenant_id"`
	SucursalID             *int64     `json:"sucursal_id" db:"sucursal_id"`
	Name                   string     `json:"name" db:"name"`
	Email                  string     `json:"email" db:"email"`
	Role                   string     `json:"role" db:"role"`
	MFAEnabled             bool       `json:"mfa_enabled" db:"mfa_enabled"`
	IsActive               bool       `json:"is_active" db:"is_active"`
	PasswordChangeRequired bool       `json:"password_change_required" db:"password_change_required"`
	CreatedAt              *time.Time `json:"created_at" db:"created_at"`
	Permissions            []string   `json:"permissions" db:"-"`
}

type TenantSucursal struct {
	ID                   int64      `json:"id" db:"id"`
	TenantID             int64      `json:"tenant_id" db:"tenant_id"`
	Nombre               string     `json:"nombre" db:"nombre"`
	TipoSede             string     `json:"tipo_sede" db:"tipo_sede"`
	Direccion            *string    `json:"direccion" db:"direccion"`
	Telefono             *string    `json:"telefono" db:"telefono"`
	CLUES                *string    `json:"clues" db:"clues"`
	ResponsableSanitario *string    `json:"responsable_sanitario" db:"responsable_sanitario"`
	CedulaResponsable    *string    `json:"cedula_responsable" db:"cedula_responsable"`
	IsActive             bool       `json:"is_active" db:"is_active"`
	CreatedAt            *time.Time `json:"created_at" db:"created_at"`
}

type CreateTenantUserInput struct {
	Name         string
	Email        string
	PasswordHash string
	Role         string
	SucursalID   *int64
	Permissions  []string
}

type SaveSucursalInput struct {
	Nombre               string
	TipoSede             string
	Direccion            string
	Telefono             string
	CLUES                string
	ResponsableSanitario string
	CedulaResponsable    string
}

func NormalizeTipoSede(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "clinica", "cedis", "farmacia", "laboratorio":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "clinica"
	}
}

func ListTenantUsers(ctx context.Context, tenantID int64) ([]TenantUserItem, error) {
	users, err := SelectInTenant[TenantUserItem](ctx, tenantID,
		`select id, tenant_id, sucursal_id, name, email, coalesce(role,'medico') as role,
		        coalesce(mfa_enabled,false) as mfa_enabled,
		        coalesce(is_active,true) as is_active,
		        coalesce(password_change_required,false) as password_change_required,
		        created_at
		 from public.users
		 where tenant_id = ?
		 order by id asc`,
		tenantID,
	)
	if err != nil {
		return nil, err
	}

	type permRow struct {
		UserID     int64  `db:"user_id"`
		Permission string `db:"permission"`
	}
	perms, err := db.Select[permRow](Conn(ctx),
		`select up.user_id, up.permission
		 from public.user_permissions up
		 join public.users u on u.id = up.user_id
		 where u.tenant_id = ?
		 order by up.permission asc`,
		tenantID,
	)
	if err == nil {
		byUser := map[int64][]string{}
		for _, p := range perms {
			byUser[p.UserID] = append(byUser[p.UserID], p.Permission)
		}
		for i := range users {
			users[i].Permissions = byUser[users[i].ID]
			if users[i].Permissions == nil {
				users[i].Permissions = []string{}
			}
		}
	}
	return users, nil
}

func CreateTenantUser(ctx context.Context, tenantID int64, in CreateTenantUserInput) (TenantUserItem, error) {
	var out TenantUserItem
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = InsertTenantUser(txCtx, tenantID, in)
		return qerr
	})
	return out, err
}

// InsertTenantUser inserts a clinic user and its permissions inside the transaction carried by ctx.
func InsertTenantUser(txCtx context.Context, tenantID int64, in CreateTenantUserInput) (TenantUserItem, error) {
	role := strings.ToLower(strings.TrimSpace(in.Role))
	if role == "" {
		role = "medico"
	}
	out, qerr := db.SelectOne[TenantUserItem](txCtx,
		`insert into public.users
		 (tenant_id, sucursal_id, name, email, password, role, mfa_enabled, password_change_required, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, false, true, now(), now())
		 returning id, tenant_id, sucursal_id, name, email, coalesce(role,'medico') as role,
		           coalesce(mfa_enabled,false) as mfa_enabled,
		           coalesce(is_active,true) as is_active,
		           coalesce(password_change_required,false) as password_change_required,
		           created_at`,
		tenantID, in.SucursalID, strings.TrimSpace(in.Name), strings.ToLower(strings.TrimSpace(in.Email)),
		in.PasswordHash, role,
	)
	if qerr != nil {
		return out, qerr
	}
	for _, perm := range in.Permissions {
		p := strings.TrimSpace(perm)
		if p == "" {
			continue
		}
		_, _ = db.Exec(txCtx,
			`insert into public.user_permissions (user_id, permission, created_at, updated_at)
			 values (?, ?, now(), now())
			 on conflict (user_id, permission) do nothing`,
			out.ID, p,
		)
	}
	out.Permissions = in.Permissions
	return out, nil
}

func UpdateTenantUserAccess(ctx context.Context, tenantID, userID int64, role string, sucursalID *int64, permissions []string) error {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		role = "medico"
	}
	return WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx,
			`update public.users
			 set role = ?, sucursal_id = ?, updated_at = now()
			 where tenant_id = ? and id = ?`,
			role, sucursalID, tenantID, userID,
		); err != nil {
			return err
		}
		if _, err := db.Exec(txCtx, `delete from public.user_permissions where user_id = ?`, userID); err != nil {
			return err
		}
		for _, perm := range permissions {
			p := strings.TrimSpace(perm)
			if p == "" {
				continue
			}
			if _, err := db.Exec(txCtx,
				`insert into public.user_permissions (user_id, permission, created_at, updated_at)
				 values (?, ?, now(), now())
				 on conflict (user_id, permission) do nothing`,
				userID, p,
			); err != nil {
				return err
			}
		}
		return nil
	})
}

func ListTenantSucursales(ctx context.Context, tenantID int64) ([]TenantSucursal, error) {
	return SelectInTenant[TenantSucursal](ctx, tenantID,
		`select id, tenant_id, nombre, coalesce(tipo_sede,'clinica') as tipo_sede, direccion, telefono, clues,
		        responsable_sanitario, cedula_responsable,
		        coalesce(is_active,true) as is_active, created_at
		 from public.sucursales
		 where tenant_id = ?
		 order by id asc`,
		tenantID,
	)
}

func CreateTenantSucursal(ctx context.Context, tenantID int64, in SaveSucursalInput) (TenantSucursal, error) {
	tipoSede := NormalizeTipoSede(in.TipoSede)
	var out TenantSucursal
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantSucursal](txCtx,
			`insert into public.sucursales
			 (tenant_id, nombre, tipo_sede, direccion, telefono, clues, responsable_sanitario, cedula_responsable, is_active, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, true, now(), now())
			 returning id, tenant_id, nombre, coalesce(tipo_sede,'clinica') as tipo_sede, direccion, telefono, clues,
			           responsable_sanitario, cedula_responsable,
			           coalesce(is_active,true) as is_active, created_at`,
			tenantID, strings.TrimSpace(in.Nombre), tipoSede, nullableStr(in.Direccion), nullableStr(in.Telefono),
			nullableStr(strings.ToUpper(strings.TrimSpace(in.CLUES))),
			nullableStr(in.ResponsableSanitario), nullableStr(in.CedulaResponsable),
		)
		return qerr
	})
	return out, err
}

func UpdateTenantSucursal(ctx context.Context, tenantID, id int64, in SaveSucursalInput) (TenantSucursal, error) {
	tipoSede := NormalizeTipoSede(in.TipoSede)
	var out TenantSucursal
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantSucursal](txCtx,
			`update public.sucursales
			 set nombre = ?, tipo_sede = ?, direccion = ?, telefono = ?, clues = ?,
			     responsable_sanitario = ?, cedula_responsable = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, nombre, coalesce(tipo_sede,'clinica') as tipo_sede, direccion, telefono, clues,
			           responsable_sanitario, cedula_responsable,
			           coalesce(is_active,true) as is_active, created_at`,
			strings.TrimSpace(in.Nombre), tipoSede, nullableStr(in.Direccion), nullableStr(in.Telefono),
			nullableStr(strings.ToUpper(strings.TrimSpace(in.CLUES))),
			nullableStr(in.ResponsableSanitario), nullableStr(in.CedulaResponsable),
			tenantID, id,
		)
		return qerr
	})
	return out, err
}

func ToggleTenantSucursal(ctx context.Context, tenantID, id int64, active bool) (TenantSucursal, error) {
	var out TenantSucursal
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantSucursal](txCtx,
			`update public.sucursales
			 set is_active = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, nombre, direccion, telefono, clues,
			           responsable_sanitario, cedula_responsable,
			           coalesce(is_active,true) as is_active, created_at`,
			active, tenantID, id,
		)
		return qerr
	})
	return out, err
}

func ListTenantModulesForTenant(ctx context.Context, tenantID int64) ([]AdminTenantModule, error) {
	return db.Select[AdminTenantModule](Conn(ctx),
		`select id, tenant_id, module_key, coalesce(enabled,false) as enabled, expires_at
		 from public.tenant_modules where tenant_id = ? order by module_key asc`,
		tenantID,
	)
}

func ListTenantLicenciasForTenant(ctx context.Context, tenantID int64) ([]AdminLicencia, error) {
	return db.Select[AdminLicencia](Conn(ctx),
		`select id, codigo_licencia::text as codigo_licencia, tenant_id, modulo_id,
		        fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
		        limite_usuarios, coalesce(is_active,false) as is_active
		 from public.licencias where tenant_id = ? order by id desc`,
		tenantID,
	)
}
