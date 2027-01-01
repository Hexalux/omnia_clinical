package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activations"
	"app/handlers/agenda"
	"app/handlers/aisettings"
	billinghandler "app/handlers/billing"
	"app/handlers/catalogs"
	"app/handlers/clinical"
	"app/handlers/clinicalattachments"
	"app/handlers/dashboard"
	"app/handlers/directory"
	"app/handlers/expediente"
	"app/handlers/financereceipts"
	"app/handlers/hospitalassets"
	"app/handlers/hospitaldischarge"
	"app/handlers/hospitalops"
	"app/handlers/indicators"
	"app/handlers/informedconsents"
	"app/handlers/inventario"
	"app/handlers/knowledge"
	"app/handlers/labops"
	legalhandler "app/handlers/legal"
	"app/handlers/mercadopago"
	"app/handlers/onboarding"
	"app/handlers/opsclosure"
	"app/handlers/passwords"
	"app/handlers/pharmacy"
	"app/handlers/prescriptions"
	"app/handlers/prescriptiontemplates"
	"app/handlers/printing"
	"app/handlers/profile"
	"app/handlers/registrations"
	"app/handlers/rrhhops"
	securityhandler "app/handlers/security"
	"app/handlers/sessions"
	"app/handlers/specialtyrecords"
	"app/handlers/supportaccess"
	"app/handlers/tenantadmin"
	"app/handlers/tenantownership"
	"app/handlers/twofactor"
	"app/handlers/vaccinations"
	"app/handlers/verification"
	"app/handlers/webops"
	"app/handlers/whatsappinbox"
	"app/handlers/whatsappoptin"
	"app/security"
	"app/tenancy"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", webops.Landing).Name("home")
	route.Get("/especialidades", webops.PublicSpecialties).Name("public.specialties")
	route.Get("/planes", webops.PublicPlans).Name("public.plans")
	route.Get("/seguridad-nom024", webops.PublicSecurityNom024).Name("public.security")
	route.Middleware(security.RateLimit{Name: "web-demo-request", MaxRequests: 10, Window: time.Minute}).
		Post("/solicitar-demo", webops.SubmitDemoRequest).Name("landing.demo.store")
	route.Middleware(security.RateLimit{Name: "web-hire-request", MaxRequests: 10, Window: time.Minute}).
		Post("/contratar", webops.SubmitHireRequest).Name("landing.hire.store")
	route.Get("/sitemap.xml", webops.Sitemap).Name("sitemap")
	route.Get("/robots.txt", webops.Robots).Name("robots")
	route.Get("/llms.txt", webops.LLMsTxt).Name("llms")
	route.Get("/terminos", legalhandler.Terms).Name("legal.terms")
	route.Get("/privacidad", legalhandler.Privacy).Name("legal.privacy")
	route.Get("/verificar-receta/{folio}", prescriptions.VerifyPublic).Name("prescriptions.verify.public")
	route.Get("/directorio", directory.PublicIndex).Name("directory.public.index")
	route.Get("/directorio/fotos/{filename}", directory.PublicPhoto).Name("directory.public.photo")
	route.Get("/directorio/{code}", directory.PublicShow).Name("directory.public.show")
	route.Middleware(security.RateLimit{Name: "web-directory-book", MaxRequests: 10, Window: time.Minute}).
		Post("/directorio/{code}/agendar", directory.PublicBook).Name("directory.public.book")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Middleware(security.RateLimit{Name: "web-register", MaxRequests: 10, Window: time.Minute}).
			Post("/register", registrations.Store)

		route.Get("/login", sessions.Create).Name("login")
		route.Middleware(security.RateLimit{Name: "web-login", MaxRequests: 20, Window: time.Minute}).
			Post("/login", sessions.Store)

		route.Get("/two-factor-challenge", twofactor.Create).Name("two-factor.login")
		route.Middleware(security.RateLimit{Name: "web-2fa", MaxRequests: 15, Window: time.Minute}).
			Post("/two-factor-challenge", twofactor.Store)

		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Middleware(security.RateLimit{Name: "web-password-email", MaxRequests: 6, Window: time.Minute}).
			Post("/forgot-password", passwords.SendResetLink).Name("password.email")

		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Middleware(security.RateLimit{Name: "web-password-reset", MaxRequests: 6, Window: time.Minute}).
			Post("/reset-password", passwords.ResetPassword).Name("password.store")

		route.Get("/activar-cuenta/{token}", activations.Show).Name("tenant.activation.show")
		route.Middleware(security.RateLimit{Name: "web-tenant-activation", MaxRequests: 10, Window: time.Minute}).
			Post("/activar-cuenta", activations.Store).Name("tenant.activation.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		// Cambio obligatorio de contraseña temporal
		route.Get("/password/cambiar", passwords.EditForcedChange).Name("password.change.edit")
		route.Middleware(security.RateLimit{Name: "web-password-change", MaxRequests: 6, Window: time.Minute}).
			Put("/password/cambiar", passwords.UpdateForcedChange).Name("password.change.update")

		// Verificación de correo electrónico
		route.Get("/verify-email", verification.Notice).Name("verification.notice")
		route.Middleware(security.RateLimit{Name: "web-verification-verify", MaxRequests: 6, Window: time.Minute}).
			Get("/verify-email/{id}/{hash}", verification.Verify).Name("verification.verify")
		route.Middleware(security.RateLimit{Name: "web-verification-resend", MaxRequests: 6, Window: time.Minute}).
			Post("/email/verification-notification", verification.Resend).Name("verification.send")

		// Confirmación de contraseña para acciones sensibles y cambio desde perfil
		route.Get("/confirm-password", passwords.ShowConfirm).Name("password.confirm")
		route.Middleware(security.RateLimit{Name: "web-password-confirm", MaxRequests: 10, Window: time.Minute}).
			Post("/confirm-password", passwords.StoreConfirm)
		route.Put("/password", passwords.Update).Name("password.update")

		// Perfil de usuario y 2FA autoservicio (disponible para todos los médicos y usuarios)
		route.Get("/profile", profile.Edit).Name("profile.edit")
		route.Patch("/profile", profile.Update).Name("profile.update")
		route.Post("/profile/profesional", profile.UpdateProfessional).Name("profile.professional.update")
		route.Delete("/profile", profile.Destroy).Name("profile.destroy")
		route.Post("/seguridad/totp/enable", securityhandler.EnableTOTP).Name("security.totp.enable")
		route.Post("/seguridad/totp/confirm", securityhandler.ConfirmTOTP).Name("security.totp.confirm")
		route.Delete("/seguridad/totp", securityhandler.DisableTOTP).Name("security.totp.disable")

		// Alias de configuración MFA (paridad con routes/auth.php)
		route.Get("/mfa/setup", profile.Edit).Name("mfa.setup")

		// Salir de modo soporte autorizado (disponible siempre para el partner)
		route.Post("/soporte/salir", supportaccess.ExitSupport).Name("support.exit")

		// Estado del tour guiado de onboarding (disponible incluso en solo lectura)
		route.Post("/onboarding/estado", onboarding.Update).Name("onboarding.state.update")

		// Base de Conocimiento (manuales PDF y videotutoriales disponibles para todos los usuarios)
		route.Get("/base-conocimiento", knowledge.Index).Name("knowledge.index")
		route.Get("/base-conocimiento/manuales/{slug}", knowledge.DownloadManual).Name("knowledge.manuals.download")

		// Indicadores SaaS de plataforma para Super-Admin (sin requerir TenantID)
		route.Middleware(security.RequirePasswordChange{}, security.RequireSuperAdmin{}).Group(func(route *routing.Router) {
			route.Get("/admin/indicadores", indicators.PlatformIndex).Name("admin.indicators.index")
		})

		route.Middleware(security.RequirePasswordChange{}, tenancy.RequireTenant{}, security.RequireSubscriptionWritable{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")
			route.Post("/profile/directorio/publicar", directory.Publish).Name("profile.directory.publish")
			route.Post("/profile/directorio/revocar", directory.Revoke).Name("profile.directory.revoke")
			route.Middleware(security.RequirePermission{Permission: "finanzas.read"}).Group(func(route *routing.Router) {
				route.Get("/indicadores", indicators.Index).Name("indicators.index")
				route.Get("/indicadores/exportar", indicators.ExportCSV).Name("indicators.export")
			})
			route.Middleware(security.RequirePermission{Permission: "expediente.read"}).Group(func(route *routing.Router) {
				route.Get("/indicadores/suive-1", specialtyrecords.ExportSUIVE1CSV).Name("indicators.suive1")
			})
			// Cartas de Consentimiento Informado NOM-004 (disponible para todo el personal clínico y todos los planes)
			route.Middleware(security.NoStoreClinical{}).Group(func(route *routing.Router) {
				route.Middleware(security.RequirePermission{Permission: "expediente.read"}).Group(func(route *routing.Router) {
					route.Get("/consentimientos", informedconsents.Index).Name("informed_consents.index")
					route.Get("/consentimientos/{id}/imprimir", informedconsents.Print).Name("informed_consents.print")
				})
				route.Middleware(security.RequirePermission{Permission: "expediente.write"}).Group(func(route *routing.Router) {
					route.Post("/consentimientos", informedconsents.Store).Name("informed_consents.store")
					route.Post("/consentimientos/{id}/revocar", informedconsents.Revoke).Name("informed_consents.revoke")
				})
				route.Middleware(security.RequirePermission{Permission: "expediente.sign"}).Group(func(route *routing.Router) {
					route.Post("/consentimientos/{id}/firmar", informedconsents.Sign).Name("informed_consents.sign")
					route.Post("/consentimientos/{id}/completar", informedconsents.Complete).Name("informed_consents.complete")
				})
			})
			route.Post("/soporte/expediente-acceso", supportaccess.UnlockPatientChart).Name("support.patient.unlock")

			// Panel Super-Admin protegido por middleware centralizado
			route.Prefix("/admin").Middleware(security.RequireSuperAdmin{}).Group(func(route *routing.Router) {
				route.Get("", webops.AdminIndex).Name("admin.index")
				route.Post("/tenants", webops.AdminStoreTenant).Name("admin.tenants.store")
				route.Post("/tenants/{id}", webops.AdminUpdateTenant).Name("admin.tenants.update")
				route.Post("/tenants/{id}/estado", webops.AdminToggleTenant).Name("admin.tenants.toggle")
				route.Post("/tenants/{id}/purgar", webops.AdminPurgeTenant).Name("admin.tenants.purge")
				route.Post("/tenants/{id}/reenviar-activacion", webops.AdminResendActivation).Name("admin.tenants.resend_activation")
				route.Post("/tenants/{id}/titularidad", tenantownership.StoreBySuperAdmin).Name("admin.tenants.ownership.store")
				route.Post("/tenants/{id}/plan", webops.AdminAssignTenantPlan).Name("admin.tenants.plan.assign")
				route.Post("/planes", webops.AdminStorePlan).Name("admin.planes.store")
				route.Post("/planes/{id}/estado", webops.AdminTogglePlan).Name("admin.planes.toggle")
				route.Post("/addons", webops.AdminStoreAddon).Name("admin.addons.store")
				route.Post("/addons/{id}/estado", webops.AdminToggleAddon).Name("admin.addons.toggle")
				route.Post("/suscripciones", webops.AdminStoreSuscripcion).Name("admin.suscripciones.store")
				route.Get("/suscripciones/export", webops.AdminExportSuscripcionesCSV).Name("admin.suscripciones.export")
				route.Post("/suscripciones/{id}/renovar", webops.AdminRenewSuscripcion).Name("admin.suscripciones.renew")
				route.Post("/suscripciones/{id}/pagos", webops.AdminRecordSuscripcionPayment).Name("admin.suscripciones.payments.store")
				route.Get("/suscripciones/{id}/pagos", webops.AdminListSuscripcionPayments).Name("admin.suscripciones.payments.index")
				route.Post("/suscripciones/{id}/estado", webops.AdminToggleSuscripcion).Name("admin.suscripciones.toggle")
				route.Post("/licencias", webops.AdminStoreLicencia).Name("admin.licencias.store")
				route.Post("/licencias/{id}/estado", webops.AdminToggleLicencia).Name("admin.licencias.toggle")
				route.Post("/modulos/tenant", webops.AdminSaveTenantModule).Name("admin.modulos.tenant")
				route.Post("/mail/smtp", webops.AdminSaveSMTP).Name("admin.mail.smtp.save")
				route.Post("/mail/smtp/verify", webops.AdminVerifySMTP).Name("admin.mail.smtp.verify")
				route.Post("/mail/test", webops.AdminSendTestMail).Name("admin.mail.test")
				route.Post("/mail/cola/reintentar", webops.AdminRetryFailedMail).Name("admin.mail.queue.retry")
				route.Post("/integraciones", webops.AdminSavePlatformIntegrations).Name("admin.integrations.save")
				route.Post("/soporte/{tenant}/entrar", supportaccess.EnterSupport).Name("admin.support.enter")
			})

			// Administración de la Clínica (Usuarios/Permisos, Sucursales y Licencias)
			route.Prefix("/administracion").Group(func(route *routing.Router) {
				route.Get("", tenantadmin.Index).Name("tenant.admin.index")
				route.Post("/usuarios", tenantadmin.StoreUser).Name("tenant.admin.users.store")
				route.Post("/usuarios/{id}/permisos", tenantadmin.UpdateUserAccess).Name("tenant.admin.users.access")
				route.Post("/usuarios/{id}/estado", tenantadmin.ToggleUserActive).Name("tenant.admin.users.toggle")
				route.Post("/sucursales", tenantadmin.StoreSucursal).Name("tenant.admin.sucursales.store")
				route.Post("/consultorios", tenantadmin.StoreConsultorio).Name("tenant.admin.consultorios.store")
				route.Post("/sucursales/{id}", tenantadmin.UpdateSucursal).Name("tenant.admin.sucursales.update")
				route.Post("/sucursales/{id}/estado", tenantadmin.ToggleSucursal).Name("tenant.admin.sucursales.toggle")
				route.Post("/soporte", supportaccess.StoreGrant).Name("tenant.admin.support.store")
				route.Post("/soporte/revocar", supportaccess.RevokeGrant).Name("tenant.admin.support.revoke")
				route.Post("/titularidad", tenantownership.StoreByOwner).Name("tenant.admin.ownership.store")
				route.Post("/whatsapp-optin", whatsappoptin.Store).Name("tenant.admin.whatsapp_optin.store")
				route.Post("/whatsapp-optin/revocar", whatsappoptin.Destroy).Name("tenant.admin.whatsapp_optin.destroy")
				route.Post("/directorio/publicar", directory.Publish).Name("tenant.admin.directory.publish")
				route.Post("/directorio/revocar", directory.Revoke).Name("tenant.admin.directory.revoke")
			})

			// WhatsApp Business Embedded Signup v4+ y Bandeja de Mensajes (incluido en todos los planes vía 'integracion')
			route.Middleware(security.RequireLicense{Module: "integracion"}).Group(func(route *routing.Router) {
				route.Get("/configuracion/whatsapp", whatsappinbox.SettingsIndex).Name("whatsapp.settings.index")
				route.Post("/configuracion/whatsapp", whatsappinbox.SettingsStore).Name("whatsapp.settings.store")
				route.Post("/configuracion/whatsapp/registrar", whatsappinbox.RegisterPIN).Name("whatsapp.settings.register")
				route.Get("/mensajes", whatsappinbox.InboxIndex).Name("messages.inbox.index")
				route.Post("/mensajes/{id}/responder", whatsappinbox.Reply).Name("messages.inbox.reply")
				route.Post("/mensajes/{id}/leido", whatsappinbox.MarkRead).Name("messages.inbox.read")
				route.Post("/mensajes/{id}/sugerir-ia", aisettings.SuggestReply).Name("messages.inbox.ai_suggest")
				route.Get("/configuracion/ia", aisettings.Index).Name("ai.settings.index")
				route.Post("/configuracion/ia", aisettings.Store).Name("ai.settings.store")
				route.Get("/configuracion/mercadopago", mercadopago.Index).Name("mercadopago.settings.index")
				route.Get("/configuracion/mercadopago/oauth/start", mercadopago.StartOAuth).Name("mercadopago.oauth.start")
				route.Get("/api/tenants/integrations/mercadopago/oauth/callback", mercadopago.OAuthCallback).Name("mercadopago.oauth.callback")
				route.Post("/configuracion/mercadopago/terminales", mercadopago.StoreTerminal).Name("mercadopago.terminals.store")
				route.Post("/configuracion/mercadopago/terminales/{id}/estado", mercadopago.ToggleTerminal).Name("mercadopago.terminals.toggle")
				route.Post("/configuracion/mercadopago/terminales/cobrar", mercadopago.CreatePointCharge).Name("mercadopago.terminals.charge")
				route.Post("/configuracion/mercadopago/planes/checkout", mercadopago.CreatePlanCheckout).Name("mercadopago.plans.checkout")
				route.Get("/configuracion/impresion", printing.Index).Name("printing.settings.index")
				route.Post("/configuracion/impresion/ubicaciones", printing.StoreLocation).Name("printing.locations.store")
				route.Post("/configuracion/impresion/impresoras", printing.StorePrinter).Name("printing.printers.store")
				route.Post("/configuracion/impresion/sucursales/{sucursal}/token", printing.RotateKey).Name("printing.keys.rotate")
				route.Post("/configuracion/impresion/agentes/{id}/revocar", printing.RevokeAgent).Name("printing.agents.revoke")
				route.Post("/configuracion/impresion/cola/prueba", printing.EnqueueTestJob).Name("printing.jobs.test")
				route.Post("/configuracion/impresion/cola/{id}/cancelar", printing.CancelJob).Name("printing.jobs.cancel")
				route.Post("/configuracion/impresion/cola/{id}/reintentar", printing.RetryJob).Name("printing.jobs.retry")
			})

			// Seguridad administrativa de clínica
			route.Middleware(
				security.NoStoreClinical{},
				security.RequireLicense{Module: "seguridad"},
				security.RequirePermission{Permission: "seguridad.manage"},
			).Group(func(route *routing.Router) {
				route.Get("/seguridad", securityhandler.Index).Name("security.index")
				route.Post("/seguridad/soporte", supportaccess.StoreGrant).Name("security.support.store")
				route.Post("/seguridad/soporte/revocar", supportaccess.RevokeGrant).Name("security.support.revoke")
				route.Get("/seguridad/soporte/sesiones/{session}/acciones", supportaccess.SessionActions).Name("security.support.actions")
			})

			// Agenda y Catálogos (lectura vs escritura separados)
			route.Middleware(security.RequireLicense{Module: "agenda"}).Group(func(route *routing.Router) {
				route.Middleware(security.RequirePermission{Permission: "agenda.read"}).Group(func(route *routing.Router) {
					route.Get("/agenda", agenda.Index).Name("agenda.index")
					route.Get("/agenda/pacientes", agenda.SearchPatients).Name("agenda.patients.search")
					route.Get("/agenda/google/connect", agenda.GoogleConnect).Name("agenda.google.connect")
					route.Get("/agenda/google/callback", agenda.GoogleCallback).Name("agenda.google.callback")
					route.Get("/catalogos", catalogs.Index).Name("catalogs.index")
				})
				route.Middleware(security.RequirePermission{Permission: "agenda.write"}).Group(func(route *routing.Router) {
					route.Post("/agenda", agenda.Store).Name("agenda.store")
					route.Patch("/agenda/{appointment}", agenda.Update).Name("agenda.update")
					route.Post("/agenda/{appointment}/convertir-paciente", agenda.ConvertProspect).Name("agenda.convert_prospect")
					route.Post("/agenda/google/sync", agenda.GoogleSyncNow).Name("agenda.google.sync")
					route.Post("/agenda/google/settings", agenda.GoogleSettings).Name("agenda.google.settings")
					route.Delete("/agenda/google", agenda.GoogleDisconnect).Name("agenda.google.disconnect")
					route.Post("/catalogos", catalogs.Store).Name("catalogs.store")
				})
			})

			// Expediente Clínico, Hospital y Certificación NOM-024 (Cache-Control: no-store + permisos por verbo)
			route.Middleware(
				security.NoStoreClinical{},
				security.RequireLicense{Module: "expediente"},
			).Group(func(route *routing.Router) {
				route.Middleware(security.RequirePermission{Permission: "expediente.read"}).Group(func(route *routing.Router) {
					route.Get("/expediente", clinical.Index).Name("clinical.index")
					route.Get("/consultas", clinical.Consultations).Name("consultations.index")
					route.Get("/expediente/catalogos/buscar", expediente.SearchCatalog).Name("expediente.catalogs.search")
					route.Get("/expediente/pacientes/{paciente}", expediente.ShowPatient).Name("expediente.pacientes.show")
					route.Get("/expediente/pacientes/{paciente}/vacunas", vaccinations.Index).Name("expediente.vaccinations.index")
					route.Get("/expediente/adjuntos/{adjunto}", clinicalattachments.Show).Name("expediente.attachments.show")
					route.Get("/expediente/recetas-electronicas/{folio}/imprimir", prescriptions.Print).Name("expediente.prescriptions.print")
					route.Get("/recetas/disenador", prescriptiontemplates.Index).Name("prescription_templates.index")
					route.Get("/recetas/logos/{filename}", prescriptiontemplates.ShowLogo).Name("prescription_templates.logo.show")
					route.Get("/expediente/pacientes/{paciente}/imprimir", expediente.PrintPatient).Name("expediente.pacientes.imprimir")
					route.Get("/expediente/egresos-hospitalarios/{id}/imprimir", hospitaldischarge.Print).Name("expediente.discharge.print")
					route.Get("/expediente/notas/{nota}/imprimir", expediente.PrintNote).Name("expediente.notas.imprimir")
					route.Get("/expediente/cie10", expediente.SearchCIE10).Name("expediente.cie10.buscar")
					route.Get("/expediente/firma-avanzada", expediente.FirmaIndex).Name("expediente.firma.index")
					route.Get("/certificacion", webops.CertificationIndex).Name("certification.index")
					route.Get("/hospital", webops.HospitalIndex).Name("hospital.index")
					route.Get("/hospital/admisiones/{admision}/epicrisis", hospitalops.ShowEpicrisis).Name("hospital.admissions.epicrisis")
					route.Get("/hospital/cuentas/{cuenta}", hospitalops.ShowAccount).Name("hospital.cuentas.show")
					route.Get("/hospital/cuentas/{cuenta}/imprimir", hospitalops.PrintAccount).Name("hospital.cuentas.imprimir")
					route.Get("/quirofanos", hospitalops.QuirofanosIndex).Name("quirofanos.index")
					route.Get("/laboratorio", labops.Index).Name("laboratorio.index")
					route.Get("/laboratorio/ordenes/{orden}/hoja-trabajo", labops.WorksheetJSON).Name("laboratorio.ordenes.worksheet")
				})
				route.Middleware(security.RequirePermission{Permission: "expediente.write"}).Group(func(route *routing.Router) {
					route.Post("/expediente/pacientes", clinical.StorePatient).Name("clinical.patients.store")
					route.Put("/expediente/pacientes/{paciente}/antecedentes", expediente.UpdateAntecedentes).Name("expediente.antecedentes.update")
					route.Put("/expediente/pacientes/{paciente}/demografia-nom024", expediente.UpdateDemografia).Name("expediente.demografia.update")
					route.Post("/expediente/pacientes/{paciente}/encuentros", expediente.StoreEncuentro).Name("expediente.encuentros.store")
					route.Post("/expediente/pacientes/{paciente}/consentimientos", expediente.StoreConsentimiento).Name("expediente.consentimientos.store")
					route.Post("/expediente/pacientes/{paciente}/contacto-emergencia", clinicalattachments.UpdateEmergencyContact).Name("expediente.emergency_contact.update")
					route.Post("/expediente/pacientes/{paciente}/medicamentos", clinicalattachments.StoreMedication).Name("expediente.medications.store")
					route.Post("/expediente/medicamentos/{med}/estado", clinicalattachments.ToggleMedication).Name("expediente.medications.toggle")
					route.Post("/expediente/pacientes/{paciente}/adjuntos", clinicalattachments.Store).Name("expediente.attachments.store")
					route.Post("/expediente/pacientes/{paciente}/recetas-electronicas", prescriptions.Store).Name("expediente.prescriptions.store")
					route.Post("/recetas/disenador", prescriptiontemplates.Store).Name("prescription_templates.store")
					route.Post("/recetas/disenador/logo", prescriptiontemplates.UploadLogo).Name("prescription_templates.logo")
					route.Delete("/recetas/disenador/{id}", prescriptiontemplates.Destroy).Name("prescription_templates.destroy")
					route.Post("/expediente/pacientes/{paciente}/especialidad", specialtyrecords.Store).Name("expediente.specialty.store")
					route.Post("/expediente/pacientes/{paciente}/vacunas", vaccinations.Store).Name("expediente.vaccinations.store")
					route.Delete("/expediente/pacientes/{paciente}/vacunas/{id}", vaccinations.Destroy).Name("expediente.vaccinations.destroy")
					route.Post("/expediente/pacientes/{paciente}/egresos-hospitalarios", hospitaldischarge.Store).Name("expediente.discharge.store")
					route.Post("/expediente/recetas-electronicas/{folio}/whatsapp", prescriptions.SendWhatsApp).Name("expediente.prescriptions.whatsapp")
					route.Post("/expediente/pacientes/{paciente}/signos-vitales", expediente.StoreSignosVitales).Name("expediente.signos.store")
					route.Get("/expediente/citas/{cita}/atender", expediente.AtenderCita).Name("expediente.atender")
					route.Post("/expediente/citas/{cita}/finalizar", expediente.FinalizarCita).Name("expediente.finalizar")
					route.Post("/expediente/notas", clinical.StoreNote).Name("clinical.notes.store")
					route.Patch("/expediente/notas/{note}", clinical.UpdateNote).Name("clinical.notes.update")
					route.Post("/expediente/laboratorio", clinical.StoreLabOrder).Name("clinical.lab.store")
					route.Post("/expediente/hospital", clinical.StoreAdmission).Name("clinical.hospital.store")
					route.Post("/laboratorio/estudios", labops.StoreEstudio).Name("laboratorio.estudios.store")
					route.Post("/laboratorio/catalogo/sembrar", labops.SeedCatalogMX).Name("laboratorio.catalogo.sembrar")
					route.Post("/laboratorio/ordenes/{orden}/desglosar", labops.ExpandOrder).Name("laboratorio.ordenes.desglosar")
					route.Post("/laboratorio/resultados/{id}/capturar", labops.CaptureResult).Name("laboratorio.resultados.capturar")
					route.Post("/laboratorio/proveedores", labops.StoreProveedor).Name("laboratorio.proveedores.store")
					route.Post("/laboratorio/convenios", labops.StoreConvenio).Name("laboratorio.convenios.store")
					route.Post("/laboratorio/ordenes/{orden}/partidas", labops.StorePartida).Name("laboratorio.partidas.store")
					route.Post("/laboratorio/ordenes/{orden}/muestras", labops.StoreMuestra).Name("laboratorio.muestras.store")
					route.Post("/laboratorio/ordenes/{orden}/adjuntos", clinicalattachments.StoreLabOrderAttachment).Name("laboratorio.attachments.store")
					route.Post("/laboratorio/muestras/{muestra}/{accion}", labops.TransitionMuestra).Name("laboratorio.muestras.transition")
					route.Post("/laboratorio/partidas/{partida}/conciliar", labops.ConciliarPartida).Name("laboratorio.partidas.conciliar")
				})
				route.Middleware(security.RequirePermission{Permission: "expediente.sign"}).Group(func(route *routing.Router) {
					route.Middleware(security.RateLimit{Name: "web-note-sign", MaxRequests: 6, Window: time.Minute}).
						Post("/expediente/notas/{note}/firmar", clinical.SignNote).Name("clinical.notes.sign")
					route.Middleware(security.RateLimit{Name: "web-note-amend", MaxRequests: 6, Window: time.Minute}).
						Post("/expediente/notas/{note}/enmienda", clinical.AmendNote).Name("clinical.notes.amend")
					route.Post("/expediente/pacientes/{paciente}/consentimientos/{consent}/firma-autografa", clinicalattachments.SignConsentHandwritten).Name("expediente.consentimientos.handwritten_sign")
					route.Prefix("/expediente/firma-avanzada").Middleware(security.RateLimit{Name: "web-firma-avanzada", MaxRequests: 12, Window: time.Minute}).Group(func(route *routing.Router) {
						route.Post("/certificados", expediente.EnrollCertificado).Name("expediente.firma.certificados.store")
						route.Post("/certificados/{certificado}/deshabilitar", expediente.DisableCertificado).Name("expediente.firma.certificados.disable")
						route.Post("/notas/{nota}", expediente.SignNoteAdvanced).Name("expediente.firma.notas.sign")
						route.Post("/revision-juridica", expediente.StoreLegalReview).Name("expediente.firma.legal.store")
					})
				})
				route.Middleware(security.RequirePermission{Permission: "hospital.write"}).Group(func(route *routing.Router) {
					route.Post("/hospital/habitaciones", hospitalops.StoreRoom).Name("hospital.rooms.store")
					route.Post("/hospital/equipos", hospitalops.StoreEquipment).Name("hospital.equipment.store")
					route.Post("/hospital/agenda-admisiones", hospitalops.StoreAdmissionSchedule).Name("hospital.admission_schedules.store")
					route.Post("/hospital/agenda-admisiones/{schedule}/confirmar", hospitalops.ConfirmAdmissionSchedule).Name("hospital.admission_schedules.confirm")
					route.Post("/hospital/agenda-admisiones/{schedule}/cancelar", hospitalops.CancelAdmissionSchedule).Name("hospital.admission_schedules.cancel")
					route.Post("/hospital/admisiones/{admision}/equipos", hospitalops.StoreEquipmentUsage).Name("hospital.admissions.equipment")
					route.Post("/hospital/camas", webops.HospitalStoreBed).Name("hospital.beds.store")
					route.Post("/hospital/admisiones", webops.HospitalStoreAdmission).Name("hospital.admissions.store")
					route.Post("/hospital/admisiones/{admision}/traslados", hospitalops.Transfer).Name("hospital.admissions.transfer")
					route.Post("/hospital/admisiones/{admision}/cuidados", hospitalops.StoreCare).Name("hospital.admissions.care")
					route.Post("/hospital/cuentas/cargos", hospitalops.StoreAccountCharge).Name("hospital.cuentas.cargos")
					route.Post("/hospital/cuentas/{cuenta}/pagos", hospitalops.StoreAccountPayment).Name("hospital.cuentas.pagos")
					route.Post("/hospital/interconsultas", hospitalops.StoreInterconsulta).Name("hospital.interconsultas.store")
					route.Post("/hospital/interconsultas/{interconsulta}/aceptar", hospitalops.AcceptInterconsulta).Name("hospital.interconsultas.accept")
					route.Post("/hospital/interconsultas/{interconsulta}/responder", hospitalops.RespondInterconsulta).Name("hospital.interconsultas.respond")
					route.Post("/urgencias/episodios", hospitalops.StoreUrgencias).Name("urgencias.episodios.store")
					route.Post("/urgencias/episodios/{episodio}/observacion", hospitalops.StoreUrgenciasObservacion).Name("urgencias.episodios.observacion")
					route.Post("/urgencias/episodios/{episodio}/resolver", hospitalops.ResolveUrgencias).Name("urgencias.episodios.resolve")
					route.Post("/quirofanos/casos", hospitalops.StoreQuirofanoCaso).Name("quirofanos.casos.store")
					route.Post("/quirofanos/casos/{caso}", hospitalops.UpdateQuirofanoCaso).Name("quirofanos.casos.update")
				})
				route.Middleware(security.RequirePermission{Permission: "hospital.discharge"}).
					Post("/hospital/admisiones/{admision}/alta", webops.HospitalDischarge).Name("hospital.admissions.discharge")
			})

			// Farmacia, Recetas, Inventario multi-almacén, POS y Compras
			route.Middleware(security.RequireLicense{Module: "farmacia"}).Group(func(route *routing.Router) {
				route.Middleware(security.RequirePermission{Permission: "farmacia.read"}).Group(func(route *routing.Router) {
					route.Get("/farmacia", pharmacy.Index).Name("pharmacy.index")
					route.Get("/compras", webops.ComprasIndex).Name("compras.index")
					route.Get("/inventario/existencias", inventario.ExistenciasIndex).Name("inventario.existencias")
					route.Get("/inventario/activos", hospitalassets.Index).Name("inventario.activos.index")
					route.Get("/inventario/kardex", inventario.ExistenciasIndex).Name("inventario.kardex")
					route.Get("/inventario/solicitudes", inventario.ExistenciasIndex).Name("inventario.solicitudes.index")
					route.Get("/pos/ventas/{venta}/ticket", opsclosure.PrintPosTicket).Name("pos.ventas.ticket")
				})
				route.Middleware(security.RequirePermission{Permission: "farmacia.write"}).Group(func(route *routing.Router) {
					route.Post("/inventario/activos", hospitalassets.StoreAsset).Name("inventario.activos.store")
					route.Post("/inventario/activos/{id}/estado", hospitalassets.UpdateAssetStatus).Name("inventario.activos.status")
					route.Post("/inventario/ceye", hospitalassets.StoreTray).Name("inventario.ceye.store")
					route.Post("/inventario/ceye/{id}/estado", hospitalassets.TransitionTray).Name("inventario.ceye.status")
					route.Post("/inventario/roperia", hospitalassets.StoreLinen).Name("inventario.roperia.store")
					route.Post("/inventario/roperia/{id}/movimiento", hospitalassets.MoveLinen).Name("inventario.roperia.move")
					route.Post("/farmacia/productos", pharmacy.StoreItem).Name("pharmacy.items.store")
					route.Post("/farmacia/movimientos", pharmacy.StoreMovement).Name("pharmacy.ledger.store")
					route.Post("/farmacia/pos", pharmacy.StoreSale).Name("pharmacy.pos.store")
					route.Post("/pos/ventas/{venta}/cancelar", opsclosure.CancelPosVenta).Name("pos.ventas.cancel")
					route.Post("/farmacia/personal", pharmacy.StoreEmployee).Name("pharmacy.employees.store")
					route.Post("/compras/proveedores", webops.ComprasStoreProveedor).Name("compras.proveedores.store")
					route.Post("/compras/ordenes/{orden}/autorizar", opsclosure.AuthorizeCompraOrden).Name("compras.ordenes.authorize")
					route.Post("/inventario/almacenes", inventario.StoreAlmacen).Name("inventario.almacenes.store")
					route.Put("/inventario/almacenes/{almacen}", inventario.UpdateAlmacen).Name("inventario.almacenes.update")
					route.Post("/inventario/recepciones", inventario.StoreRecepcion).Name("inventario.recepciones.store")
					route.Post("/inventario/dispensaciones", inventario.StoreDispensacion).Name("inventario.dispensaciones.store")
					route.Post("/inventario/solicitudes", inventario.StoreSolicitud).Name("inventario.solicitudes.store")
					route.Post("/inventario/solicitudes/{solicitud}/{accion}", inventario.ActionSolicitud).Name("inventario.solicitudes.action")
				})
				route.Prefix("/inventario").Middleware(
					security.NoStoreClinical{},
					security.RateLimit{Name: "web-recetas", MaxRequests: 30, Window: time.Minute},
				).Group(func(route *routing.Router) {
					route.Middleware(security.RequirePermission{Permission: "farmacia.read"}).Group(func(route *routing.Router) {
						route.Get("/recetas", inventario.RecetasIndex).Name("inventario.recetas.index")
						route.Get("/recetas/{folio}", inventario.RecetaShow).Name("inventario.recetas.show")
						route.Get("/recetas/{folio}/imprimir", inventario.RecetaPrint).Name("inventario.recetas.print")
					})
					route.Middleware(security.RequirePermission{Permission: "farmacia.write"}).Group(func(route *routing.Router) {
						route.Post("/notas/{nota}/solicitud-farmacia", inventario.SendReceta).Name("inventario.recetas.send")
						route.Post("/recetas/{folio}/entregas", inventario.RecetaFulfill).Name("inventario.recetas.entregas.store")
						route.Post("/recetas/{folio}/devoluciones", inventario.RecetaReturn).Name("inventario.recetas.devoluciones.store")
						route.Post("/recetas/{folio}/cerrar", inventario.RecetaClose).Name("inventario.recetas.close")
					})
				})
				route.Middleware(security.RequirePermission{Permission: "compras.receive"}).
					Post("/compras/ordenes/{orden}/recibir", webops.ComprasReceiveOrden).Name("compras.ordenes.receive")
			})

			// Facturación CFDI 4.0 y Finanzas/Nómina (lectura vs creación vs cancelación vs aprobación nómina)
			route.Middleware(security.RequireLicense{Module: "facturacion"}).Group(func(route *routing.Router) {
				route.Middleware(security.RequirePermission{Permission: "facturacion.read"}).Group(func(route *routing.Router) {
					route.Get("/facturacion", billinghandler.Index).Name("billing.index")
					route.Get("/facturacion/comprobantes/{comprobante}/xml", billinghandler.DownloadXML).Name("billing.cfdi.xml")
					route.Get("/facturacion/comprobantes/{comprobante}/pdf", billinghandler.DownloadPDF).Name("billing.cfdi.pdf")
					route.Get("/facturacion/cfdi/search-productos", billinghandler.SearchProductos).Name("billing.cfdi.search")
				})
				route.Middleware(security.RequirePermission{Permission: "facturacion.create"}).Group(func(route *routing.Router) {
					route.Post("/facturacion/perfil", billinghandler.SaveProfile).Name("billing.profile.save")
					route.Post("/facturacion/cfdi", billinghandler.StoreInvoice).Name("billing.cfdi.store")
				})
				route.Middleware(security.RequirePermission{Permission: "facturacion.cancel"}).
					Post("/facturacion/comprobantes/{comprobante}/cancelar", billinghandler.CancelInvoice).Name("billing.cfdi.cancel")
				route.Middleware(security.RequirePermission{Permission: "finanzas.read"}).Group(func(route *routing.Router) {
					route.Get("/finanzas", webops.FinanceIndex).Name("finance.index")
					// The printed receipt carries patient and payment data, so browsers must not cache it.
					route.Middleware(security.NoStoreClinical{}).
						Get("/finanzas/notas-venta/{id}/imprimir", financereceipts.PrintReceipt).Name("finance.receipts.print")
					route.Get("/rrhh", rrhhops.Index).Name("rrhh.index")
					route.Get("/checador", opsclosure.ChecadorIndex).Name("checador.index")
					route.Get("/checador/exportar-stps", opsclosure.ExportSTPS).Name("checador.export.stps")
					route.Get("/honorarios/liquidaciones/{liquidacion}/estado-cuenta", opsclosure.PrintLiquidacion).Name("honorarios.liquidaciones.print")
					route.Get("/cotizador/{cotizacion}/pdf", opsclosure.PrintCotizacion).Name("cotizador.pdf")
					route.Get("/finanzas/nomina/documentos/{documento}/recibo", rrhhops.PrintRecibo).Name("finance.nomina.recibo")
				})
				route.Middleware(security.RequirePermission{Permission: "finanzas.write"}).Group(func(route *routing.Router) {
					route.Post("/finanzas/cotizaciones", webops.FinanceStoreCotizacion).Name("finance.cotizaciones.store")
					route.Post("/finanzas/notas-venta", financereceipts.StoreReceipt).Name("finance.receipts.store")
					route.Post("/finanzas/redes-sociales", financereceipts.SaveSocials).Name("finance.socials.save")
					route.Post("/cotizador/{cotizacion}/aceptar", opsclosure.AcceptCotizacion).Name("cotizador.accept")
					route.Post("/cotizador/{cotizacion}/convertir", opsclosure.ConvertCotizacion).Name("cotizador.convert")
					route.Post("/honorarios/liquidaciones/{liquidacion}/aprobar", opsclosure.ApproveLiquidacion).Name("honorarios.liquidaciones.approve")
					route.Post("/honorarios/liquidaciones/{liquidacion}/pagar", opsclosure.PayLiquidacion).Name("honorarios.liquidaciones.pay")
					route.Post("/checador/marcaje", opsclosure.PunchAsistencia).Name("checador.punch")
					route.Post("/checador/asistencias/{asistencia}/corregir", opsclosure.CorrectAsistencia).Name("checador.correct")
					route.Post("/rrhh/departamentos", rrhhops.StoreDepartamento).Name("rrhh.departamentos.store")
					route.Post("/rrhh/puestos", rrhhops.StorePuesto).Name("rrhh.puestos.store")
					route.Post("/rrhh/empleados", rrhhops.StoreEmpleado).Name("rrhh.empleados.store")
					route.Post("/rrhh/contratos", rrhhops.StoreContrato).Name("rrhh.contratos.store")
					route.Post("/rrhh/cuentas-bancarias", rrhhops.StoreCuentaBancaria).Name("rrhh.cuentas.store")
					route.Post("/rrhh/permisos", rrhhops.StorePermiso).Name("rrhh.permisos.store")
					route.Post("/rrhh/permisos/{permiso}/aprobar", rrhhops.ApprovePermiso).Name("rrhh.permisos.approve")
					route.Post("/rrhh/incapacidades", rrhhops.StoreIncapacidad).Name("rrhh.incapacidades.store")
				})
				route.Middleware(security.RequirePermission{Permission: "nomina.approve"}).Group(func(route *routing.Router) {
					route.Post("/finanzas/nomina/corridas/{corrida}/aprobar", webops.FinanceApproveCorrida).Name("finance.nomina.approve")
					route.Post("/finanzas/nomina/corridas/{corrida}/cerrar", rrhhops.CloseCorrida).Name("finance.nomina.close")
					route.Post("/finanzas/nomina/corridas/{corrida}/timbrar", rrhhops.StampNomina).Name("finance.nomina.stamp")
				})
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
