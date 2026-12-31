package security

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

const PasswordConfirmedAtSessionKey = "auth.password_confirmed_at"

// RequirePasswordChange enforces mandatory rotation of temporary passwords
// before accessing operational clinic modules.
type RequirePasswordChange struct{}

func (RequirePasswordChange) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.PasswordChangeRequired {
		return next(r)
	}

	path := r.URL.Path
	if strings.HasPrefix(path, "/password/cambiar") || path == "/logout" {
		return next(r)
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]string{
			"message": "Debes cambiar tu contraseña temporal antes de continuar.",
		}).WithStatus(http.StatusForbidden)
	}

	return web.RedirectRoute("password.change.edit")
}

// RequirePasswordConfirmed requires a recent password confirmation in session
// before sensitive actions.
type RequirePasswordConfirmed struct {
	MaxAge time.Duration
}

func (m RequirePasswordConfirmed) Handle(r *web.Request, next web.Next) *web.Response {
	maxAge := m.MaxAge
	if maxAge <= 0 {
		maxAge = 3 * time.Hour
	}

	if confirmedAt, ok := r.Session().Value[int64](PasswordConfirmedAtSessionKey); ok && confirmedAt > 0 {
		if time.Since(time.Unix(confirmedAt, 0)) <= maxAge {
			return next(r)
		}
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]string{
			"message": "Se requiere confirmar tu contraseña para continuar.",
		}).WithStatus(http.StatusLocked)
	}

	return web.RedirectRoute("password.confirm")
}

// RegistrationGateOpen mirrors PHP RegistrationGate::isOpen():
// fail-closed unless zero super_admin users exist in the database.
func RegistrationGateOpen(ctx context.Context) bool {
	type countRow struct {
		Total int64 `db:"total"`
	}
	row, err := db.SelectOne[countRow](ctx, `select count(*) as total from users where lower(trim(role)) in ('superadmin', 'super_admin')`)
	if err != nil {
		return false
	}
	return row.Total == 0
}
