package security

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support"
	"app/tenancy"
)

func HasLicense(ctx context.Context, tenantID int64, moduleKey string) (bool, error) {
	if tenantID <= 0 || moduleKey == "" {
		return false, nil
	}

	mod, err := model.Query[models.TenantModule]().
		WhereEq("tenant_id", tenantID).
		WhereEq("module_key", moduleKey).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}

	return mod.IsActiveAt(time.Now().UTC()), nil
}

func ActiveLicenses(ctx context.Context, tenantID int64) ([]string, error) {
	if tenantID <= 0 {
		return nil, nil
	}

	mods, err := model.Query[models.TenantModule]().
		WhereEq("tenant_id", tenantID).
		WhereEq("enabled", true).
		OrderBy("module_key").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	active := make([]string, 0, len(mods))
	for _, m := range mods {
		if m.IsActiveAt(now) {
			active = append(active, m.ModuleKey)
		}
	}
	return active, nil
}

func HasPermission(ctx context.Context, user *models.User, permission string) (bool, error) {
	if user == nil || permission == "" {
		return false, nil
	}
	// When operating inside a support session, NEVER bypass via superadmin role.
	if active, ok := support.FromContext(ctx); ok {
		return support.IsPermissionAllowed(active.Mode, permission), nil
	}
	if user.Role == "superadmin" {
		return true, nil
	}

	_, err := model.Query[models.UserPermission]().
		WhereEq("user_id", user.ID).
		WhereEq("permission", permission).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func UserPermissions(ctx context.Context, user *models.User) ([]string, error) {
	if user == nil {
		return nil, nil
	}

	rows, err := model.Query[models.UserPermission]().
		WhereEq("user_id", user.ID).
		OrderBy("permission").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	perms := make([]string, 0, len(rows))
	for _, r := range rows {
		perms = append(perms, r.Permission)
	}
	return perms, nil
}

// RequireLicense enforces that the active tenant has an active, unexpired license
// for Module. Must run behind tenancy.RequireTenant.
type RequireLicense struct {
	Module string
}

func (m RequireLicense) Handle(r *web.Request, next web.Next) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	allowed, err := HasLicense(r, tenant.ID, m.Module)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

// RequirePermission enforces that the authenticated user holds Permission.
type RequirePermission struct {
	Permission string
}

func (m RequirePermission) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	allowed, err := HasPermission(r, user, m.Permission)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

// RequireSuperAdmin restricts routes strictly to platform superadmin users.
type RequireSuperAdmin struct{}

func (RequireSuperAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	role := strings.ToLower(strings.TrimSpace(user.Role))
	if role != "superadmin" && role != "super_admin" {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}
