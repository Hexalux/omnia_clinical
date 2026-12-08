package registrations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
)

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *RegisterInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	if !security.RegistrationGateOpen(r) {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Auth/Register", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if !security.RegistrationGateOpen(r) {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[RegisterInput]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Role:     "super_admin",
		Password: hashed,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	_ = auth.SendVerificationLink(r, &user)

	return web.RedirectRoute("dashboard").With("status", "Cuenta de Super-Admin inicial creada.")
}
