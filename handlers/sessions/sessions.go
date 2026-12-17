package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/security"
)

const (
	PendingTwoFactorUserKey     = "two_factor.user_id"
	PendingTwoFactorRememberKey = "two_factor.remember"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Demasiados intentos de inicio de sesión. Intenta de nuevo en un minuto."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", "Las credenciales no coinciden con nuestros registros.")
	}
	if !legacy.IsUserActive(r, user.ID) {
		return web.Invalid("email", "Tu acceso a la clínica está suspendido (asiento inactivo). Contacta a tu administrador.")
	}

	_ = rate.Clear(r, key)

	if user.HasTOTP() {
		r.Session().Put(PendingTwoFactorUserKey, user.ID)
		r.Session().Put(PendingTwoFactorRememberKey, form.Remember)

		return web.RedirectRoute("two-factor.login")
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return security.RedirectAfterLogin(r, user)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
