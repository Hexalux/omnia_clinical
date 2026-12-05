package twofactor

import (
	"errors"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sessions"
	"app/models"
	"app/security"
)

type Challenge struct {
	Code string `json:"code"`
}

func (f *Challenge) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Min(6), rule.Max(8)),
	)
}

func Create(r *web.Request) *web.Response {
	if _, ok := r.Session().Value[int64](sessions.PendingTwoFactorUserKey); !ok {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/TwoFactorChallenge", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	userID, ok := r.Session().Value[int64](sessions.PendingTwoFactorUserKey)
	if !ok || userID <= 0 {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[Challenge]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := fmt.Sprintf("totp:%d|%s", userID, r.IP())
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("code", "Demasiados intentos de verificación. Espera un minuto."))
		}
		return web.Fail(err)
	}

	user, err := model.Find[models.User](r, userID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.RedirectRoute("login")
		}
		return web.Fail(err)
	}
	if !user.HasTOTP() {
		return web.RedirectRoute("login")
	}

	secret, err := crypt.DecryptString(r, *user.TOTPSecret)
	if err != nil {
		return web.Fail(err)
	}

	if !security.VerifyTOTP(secret, form.Code, time.Now().UTC()) {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("code", "El código de autenticación de dos factores no es válido.")
	}

	_ = rate.Clear(r, key)
	_, _ = r.Session().Pull[int64](sessions.PendingTwoFactorUserKey)
	remember, _ := r.Session().Pull[bool](sessions.PendingTwoFactorRememberKey)

	if err := auth.Login(r, &user, remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
