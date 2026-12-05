package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/agenda"
	"app/handlers/catalogs"
	"app/handlers/dashboard"
	securityhandler "app/handlers/security"
	"app/handlers/sessions"
	"app/handlers/twofactor"
	"app/security"
	"app/tenancy"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if auth.Check(r) {
			return web.RedirectRoute("dashboard")
		}
		return web.RedirectRoute("login")
	}).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/two-factor-challenge", twofactor.Create).Name("two-factor.login")
		route.Post("/two-factor-challenge", twofactor.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Middleware(tenancy.RequireTenant{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")

			route.Middleware(
				security.RequireLicense{Module: "seguridad"},
				security.RequirePermission{Permission: "seguridad.manage"},
			).Group(func(route *routing.Router) {
				route.Get("/seguridad", securityhandler.Index).Name("security.index")
				route.Post("/seguridad/totp/enable", securityhandler.EnableTOTP).Name("security.totp.enable")
				route.Post("/seguridad/totp/confirm", securityhandler.ConfirmTOTP).Name("security.totp.confirm")
				route.Delete("/seguridad/totp", securityhandler.DisableTOTP).Name("security.totp.disable")
			})

			route.Middleware(
				security.RequireLicense{Module: "agenda"},
				security.RequirePermission{Permission: "agenda.read"},
			).Group(func(route *routing.Router) {
				route.Get("/agenda", agenda.Index).Name("agenda.index")
				route.Post("/agenda", agenda.Store).Name("agenda.store")
				route.Patch("/agenda/{appointment}", agenda.Update).Name("agenda.update")

				route.Get("/catalogos", catalogs.Index).Name("catalogs.index")
				route.Post("/catalogos", catalogs.Store).Name("catalogs.store")
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
