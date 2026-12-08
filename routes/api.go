package routes

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/admin"
	"app/handlers/api/attendance"
	"app/handlers/api/billingops"
	apicert "app/handlers/api/certification"
	"app/handlers/api/clinicalops"
	"app/handlers/api/financehr"
	"app/handlers/api/health"
	"app/handlers/api/printagents"
	"app/handlers/api/securityops"
	"app/handlers/api/supply"
	"app/handlers/api/tokens"
	"app/handlers/api/webhooks"
	"app/security"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/healthz", health.Healthz)
	route.Get("/readyz", health.Readyz)
	route.Get("/metrics", health.Metrics)
	route.Get("/openapi.yaml", health.OpenAPI)

	route.Prefix("/v1").Group(func(route *routing.Router) {
		route.Middleware(security.RateLimit{Name: "api-tokens", MaxRequests: 30, Window: time.Minute}).
			Post("/auth/tokens", tokens.Issue)

		route.Middleware(security.RequireBearerToken{}).Group(func(route *routing.Router) {
			route.Delete("/auth/tokens/current", tokens.Revoke)
			route.Get("/meta", tokens.Meta)

			// Reloj Checador (Agente Windows U.are.U 4500 y App Android)
			route.Prefix("/asistencia").Group(func(route *routing.Router) {
				route.Post("/marcajes", attendance.StorePunch)
				route.Post("/sincronizar-lote", attendance.SyncBatch)
				route.Post("/dispositivos/latido", attendance.Heartbeat)
			})

			// Fase 8: Certificación NOM-024 / Guías GIIS / Evaluaciones / Lotes DGIS y Catálogos DGIS/SAT
			route.Prefix("/certificacion").Group(func(route *routing.Router) {
				route.Get("/guias", apicert.Guides)
				route.Get("/guias/permitidas", apicert.AllowedGuides)
				route.Put("/especialidades/{especialidad}/guias", apicert.SyncSpecialtyGuides)
				route.Get("/nom024/evaluar", apicert.EvaluateNom024)
				route.Post("/guias/{guia}/validar", apicert.ValidateGuide)
				route.Get("/evaluaciones", apicert.ListEvaluations)
				route.Post("/evaluaciones", apicert.StoreEvaluation)
				route.Post("/evaluaciones/{id}/firmar", apicert.SignEvaluation)
				route.Post("/dgis/exportar", apicert.ExportDgis)
				route.Get("/dgis/lotes", apicert.ListBatches)
				route.Get("/dgis/lotes/{id}/descargar", apicert.DownloadBatch)
			})

			route.Prefix("/catalogos").Group(func(route *routing.Router) {
				route.Get("/dgis/{catalogo}", apicert.SearchDgisCatalog)
				route.Get("/sat/{catalogo}", apicert.SearchSatCatalog)
			})

			// Bloque 2 + Escrituras transaccionales: Expediente, Agenda, Hospital, Urgencias y Laboratorio (BD real omnia_medical + RLS omnia_app)
			route.Prefix("/clinico").Group(func(route *routing.Router) {
				route.Get("/pacientes", clinicalops.Patients)
				route.Post("/pacientes", clinicalops.StorePatient)
				route.Get("/notas", clinicalops.Notes)
				route.Post("/notas", clinicalops.StoreNote)
				route.Post("/notas/{note}/firmar", clinicalops.SignNote)
				route.Post("/notas/{note}/enmiendas", clinicalops.AmendNote)
				route.Get("/agenda/citas", clinicalops.Agenda)
				route.Post("/agenda/citas", clinicalops.StoreCita)
				route.Get("/agenda/consultorios", clinicalops.Consultorios)
				route.Get("/hospital/camas", clinicalops.HospitalBeds)
				route.Post("/hospital/camas", clinicalops.StoreHospitalBed)
				route.Get("/hospital/admisiones", clinicalops.HospitalAdmissions)
				route.Post("/hospital/admisiones", clinicalops.StoreHospitalAdmission)
				route.Post("/hospital/admisiones/{admision}/alta", clinicalops.DischargeHospitalAdmission)
				route.Get("/urgencias", clinicalops.Urgencias)
				route.Post("/urgencias", clinicalops.StoreUrgencias)
				route.Get("/laboratorio/ordenes", clinicalops.LabOrders)
				route.Post("/laboratorio/ordenes", clinicalops.StoreLabOrder)
				route.Get("/laboratorio/ordenes/{orden}/resultados", clinicalops.LabResults)
				route.Post("/laboratorio/ordenes/{orden}/resultados", clinicalops.StoreLabResult)
			})

			// Bloque 3 + Escrituras transaccionales: Farmacia/Inventario, POS, Caja/Turnos, Compras y Almacén General
			route.Prefix("/abasto").Group(func(route *routing.Router) {
				route.Get("/medicamentos", supply.Medicamentos)
				route.Post("/medicamentos", supply.StoreMedicamento)
				route.Get("/almacenes", supply.Almacenes)
				route.Get("/movimientos", supply.Movimientos)
				route.Get("/pos/turnos", supply.PosTurnos)
				route.Post("/pos/turnos", supply.OpenPosTurno)
				route.Post("/pos/turnos/{turno}/cerrar", supply.ClosePosTurno)
				route.Get("/pos/ventas", supply.PosVentas)
				route.Post("/pos/ventas", supply.StorePosVenta)
				route.Get("/compras/proveedores", supply.Proveedores)
				route.Post("/compras/proveedores", supply.StoreProveedor)
				route.Get("/compras/ordenes", supply.ComprasOrdenes)
				route.Post("/compras/ordenes", supply.StoreCompraOrden)
				route.Post("/compras/ordenes/{orden}/recibir", supply.ReceiveCompraOrden)
				route.Get("/almacen-general/articulos", supply.ArticulosGenerales)
			})

			// Bloque 4 + Escrituras transaccionales: Honorarios, Comisiones Bancarias, Cotizador y Nómina/RRHH
			route.Prefix("/finanzas").Group(func(route *routing.Router) {
				route.Get("/honorarios/liquidaciones", financehr.Liquidaciones)
				route.Post("/honorarios/liquidaciones", financehr.StoreLiquidacion)
				route.Get("/honorarios/comisiones", financehr.Comisiones)
				route.Post("/honorarios/calcular", financehr.CalcularHonorario)
				route.Get("/cotizaciones", financehr.Cotizaciones)
				route.Post("/cotizaciones", financehr.StoreCotizacion)
				route.Get("/rrhh/empleados", financehr.Empleados)
				route.Get("/nomina/periodos", financehr.NominaPeriodos)
				route.Post("/nomina/periodos", financehr.StoreNominaPeriodo)
				route.Get("/nomina/corridas", financehr.NominaCorridas)
				route.Post("/nomina/corridas", financehr.StoreNominaCorrida)
				route.Post("/nomina/corridas/{corrida}/aprobar", financehr.ApproveNominaCorrida)
			})

			// Bloque 5: Facturación CFDI 4.0 (HexaFact/PAC + Complementos) e Impresión PDF Clínica
			route.Prefix("/facturacion").Group(func(route *routing.Router) {
				route.Get("/comprobantes", billingops.Comprobantes)
				route.Get("/csd", billingops.CSDs)
				route.Post("/timbrar", billingops.TimbrarPAC)
				route.Post("/cancelar", billingops.CancelarPAC)
			})
			route.Post("/impresion/pdf/clinico", billingops.RenderClinicalDocument)

			// Seguridad avanzada (esquema security.* bajo RLS omnia_app)
			route.Prefix("/seguridad").Group(func(route *routing.Router) {
				route.Get("/accesos", securityops.DataAccessIndex)
				route.Post("/accesos", securityops.DataAccessStore)
				route.Get("/break-glass", securityops.BreakGlassIndex)
				route.Post("/break-glass", securityops.BreakGlassStore)
				route.Get("/dispositivos", securityops.DevicesIndex)
			})

			// Bloque 6: Panel Super-Admin (estrictamente restringido a role=superadmin)
			route.Prefix("/admin").Group(func(route *routing.Router) {
				route.Get("/overview", admin.Overview)
				route.Get("/tenants", admin.Tenants)
				route.Post("/tenants", admin.StoreTenant)
				route.Patch("/tenants/{id}/estado", admin.UpdateTenantStatus)
				route.Get("/planes", admin.Planes)
				route.Post("/planes", admin.StorePlan)
				route.Get("/suscripciones", admin.Suscripciones)
				route.Post("/suscripciones", admin.StoreSuscripcion)
				route.Get("/licencias", admin.Licencias)
				route.Post("/licencias", admin.StoreLicencia)
				route.Get("/backups", admin.Backups)
			})
		})
	})

	// Webhooks externos por clínica (autenticados por firma HMAC)
	route.Get("/clinic-webhooks/whatsapp/{id}", webhooks.WhatsAppVerify)
	route.Post("/clinic-webhooks/whatsapp/{id}", webhooks.WhatsAppReceive)
	route.Post("/clinic-webhooks/mercadopago/{id}", webhooks.MercadoPagoReceive)

	// Agentes locales de impresión (autenticados por Bearer token SHA-256 por agente)
	route.Post("/print-agents/{id}/{operation}", printagents.Handle)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
