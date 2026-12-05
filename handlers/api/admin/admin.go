package admin

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/legacy"
	"app/models"
)

func requireSuperAdmin(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		res := web.JSON(map[string]string{"message": "Autenticación requerida."})
		res.Status = http.StatusUnauthorized
		return res
	}
	role := strings.ToLower(strings.TrimSpace(user.Role))
	if role != "superadmin" && role != "super_admin" {
		res := web.JSON(map[string]string{"message": "Acceso restringido a Super-Admin."})
		res.Status = http.StatusForbidden
		return res
	}
	return nil
}

func Overview(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	ov, err := legacy.GetPlatformOverview(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(ov)
}

func Tenants(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListAdminTenants(r, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Planes(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	items, err := legacy.ListAdminPlanes(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Suscripciones(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListAdminSuscripciones(r, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Licencias(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListAdminLicencias(r, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Backups(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListPlatformBackups(r, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}
