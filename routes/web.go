package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/agenda"
	billinghandler "app/handlers/billing"
	"app/handlers/catalogs"
	"app/handlers/clinical"
	"app/handlers/dashboard"
	"app/handlers/pharmacy"
	securityhandler "app/handlers/security"
	"app/handlers/sessions"
	"app/handlers/twofactor"
	"app/handlers/webops"
	"app/security"
	"app/tenancy"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", webops.Landing).Name("home")
	route.Get("/sitemap.xml", webops.Sitemap).Name("sitemap")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Middleware(security.RateLimit{Name: "web-login", MaxRequests: 20, Window: time.Minute}).
			Post("/login", sessions.Store)
		route.Get("/two-factor-challenge", twofactor.Create).Name("two-factor.login")
		route.Middleware(security.RateLimit{Name: "web-2fa", MaxRequests: 15, Window: time.Minute}).
			Post("/two-factor-challenge", twofactor.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Middleware(tenancy.RequireTenant{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")
			route.Get("/admin", webops.AdminIndex).Name("admin.index")
			route.Post("/admin/tenants", webops.AdminStoreTenant).Name("admin.tenants.store")
			route.Post("/admin/tenants/{id}/estado", webops.AdminToggleTenant).Name("admin.tenants.toggle")
			route.Post("/admin/planes", webops.AdminStorePlan).Name("admin.planes.store")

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

			route.Middleware(
				security.RequireLicense{Module: "expediente"},
				security.RequirePermission{Permission: "expediente.read"},
			).Group(func(route *routing.Router) {
				route.Get("/expediente", clinical.Index).Name("clinical.index")
				route.Post("/expediente/pacientes", clinical.StorePatient).Name("clinical.patients.store")
				route.Post("/expediente/notas", clinical.StoreNote).Name("clinical.notes.store")
				route.Patch("/expediente/notas/{note}", clinical.UpdateNote).Name("clinical.notes.update")
				route.Post("/expediente/notas/{note}/firmar", clinical.SignNote).Name("clinical.notes.sign")
				route.Post("/expediente/notas/{note}/enmienda", clinical.AmendNote).Name("clinical.notes.amend")
				route.Post("/expediente/laboratorio", clinical.StoreLabOrder).Name("clinical.lab.store")
				route.Post("/expediente/hospital", clinical.StoreAdmission).Name("clinical.hospital.store")

				route.Get("/certificacion", webops.CertificationIndex).Name("certification.index")
				route.Get("/hospital", webops.HospitalIndex).Name("hospital.index")
				route.Post("/hospital/camas", webops.HospitalStoreBed).Name("hospital.beds.store")
				route.Post("/hospital/admisiones", webops.HospitalStoreAdmission).Name("hospital.admissions.store")
				route.Post("/hospital/admisiones/{admision}/alta", webops.HospitalDischarge).Name("hospital.admissions.discharge")
			})

			route.Middleware(
				security.RequireLicense{Module: "farmacia"},
				security.RequirePermission{Permission: "farmacia.read"},
			).Group(func(route *routing.Router) {
				route.Get("/farmacia", pharmacy.Index).Name("pharmacy.index")
				route.Post("/farmacia/productos", pharmacy.StoreItem).Name("pharmacy.items.store")
				route.Post("/farmacia/movimientos", pharmacy.StoreMovement).Name("pharmacy.ledger.store")
				route.Post("/farmacia/pos", pharmacy.StoreSale).Name("pharmacy.pos.store")
				route.Post("/farmacia/personal", pharmacy.StoreEmployee).Name("pharmacy.employees.store")

				route.Get("/compras", webops.ComprasIndex).Name("compras.index")
				route.Post("/compras/proveedores", webops.ComprasStoreProveedor).Name("compras.proveedores.store")
				route.Post("/compras/ordenes/{orden}/recibir", webops.ComprasReceiveOrden).Name("compras.ordenes.receive")
			})

			route.Middleware(
				security.RequireLicense{Module: "facturacion"},
				security.RequirePermission{Permission: "facturacion.create"},
			).Group(func(route *routing.Router) {
				route.Get("/facturacion", billinghandler.Index).Name("billing.index")
				route.Post("/facturacion/perfil", billinghandler.SaveProfile).Name("billing.profile.save")
				route.Post("/facturacion/cfdi", billinghandler.StoreInvoice).Name("billing.cfdi.store")

				route.Get("/finanzas", webops.FinanceIndex).Name("finance.index")
				route.Post("/finanzas/cotizaciones", webops.FinanceStoreCotizacion).Name("finance.cotizaciones.store")
				route.Post("/finanzas/nomina/corridas/{corrida}/aprobar", webops.FinanceApproveCorrida).Name("finance.nomina.approve")
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
