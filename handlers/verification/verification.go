package verification

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{
		"email": user.Email,
	})
}

func Resend(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("verification.notice").
		With("status", "Enviamos un nuevo enlace de verificación a tu correo.")
}

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		return web.RedirectRoute("verification.notice").
			With("status", "El enlace de verificación expiró o no es válido. Solicita uno nuevo.")
	case err != nil:
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard").With("status", "Tu correo electrónico ha sido verificado.")
}
