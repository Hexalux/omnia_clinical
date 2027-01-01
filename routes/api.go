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
	"app/handlers/api/mcp"
	"app/handlers/api/printagent"
	"app/handlers/api/printagents"
	"app/handlers/api/securityops"
	"app/handlers/api/supply"
	"app/handlers/api/syncops"
	"app/handlers/api/tokens"
	"app/handlers/api/webhooks"
	"app/handlers/mercadopago"
	"app/security"
	"app/version"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", apiVersion)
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
			route.Get("/user", tokens.CurrentUser)

			// Integraciones externas (requiere licencia integracion + scope integracion:send)
			route.Prefix("/integration").Middleware(
				security.RequireLicense{Module: "integracion"},
				security.RequireScope{Scope: "integracion:send"},
			).Group(func(route *routing.Router) {
				route.Post("/events", webhooks.StoreIntegrationEvent)
			})

			// Reloj Checador (aislado estrictamente al scope asistencia:write)
			route.Prefix("/asistencia").Middleware(
				security.RequireScope{Scope: "asistencia:write"},
			).Group(func(route *routing.Router) {
				route.Post("/marcajes", attendance.StorePunch)
				route.Post("/sincronizar-lote", attendance.SyncBatch)
				route.Post("/dispositivos/latido", attendance.Heartbeat)
			})

			// Omnia Edge Offline Sync (idempotente, aislado por tenant RLS)
			route.Prefix("/sync").Middleware(
				security.NoStoreClinical{},
				security.RateLimit{Name: "api-sync", MaxRequests: 60, Window: time.Minute},
			).Group(func(route *routing.Router) {
				route.Post("/push", syncops.Push)
				route.Get("/pull", syncops.Pull)
				route.Get("/status", syncops.Status)
			})

			// Catálogos oficiales DGIS/SAT (lectura controlada por scope catalogos:read)
			route.Prefix("/catalogos").Middleware(
				security.RequireScope{Scope: "catalogos:read"},
			).Group(func(route *routing.Router) {
				route.Get("/dgis/{catalogo}", apicert.SearchDgisCatalog)
				route.Get("/sat/{catalogo}", apicert.SearchSatCatalog)
			})

			// Certificación NOM-024 / Guías GIIS / Evaluaciones / Lotes DGIS
			route.Prefix("/certificacion").Middleware(
				security.NoStoreClinical{},
				security.RequireLicense{Module: "expediente"},
			).Group(func(route *routing.Router) {
				route.Middleware(security.RequireScope{Scope: "certificacion:read"}).Group(func(route *routing.Router) {
					route.Get("/guias", apicert.Guides)
					route.Get("/guias/permitidas", apicert.AllowedGuides)
					route.Get("/nom024/evaluar", apicert.EvaluateNom024)
					route.Get("/evaluaciones", apicert.ListEvaluations)
					route.Get("/dgis/lotes", apicert.ListBatches)
					route.Get("/dgis/lotes/{id}/descargar", apicert.DownloadBatch)
				})
				route.Middleware(security.RequireScope{Scope: "certificacion:write"}).Group(func(route *routing.Router) {
					route.Put("/especialidades/{especialidad}/guias", apicert.SyncSpecialtyGuides)
					route.Post("/guias/{guia}/validar", apicert.ValidateGuide)
					route.Post("/evaluaciones", apicert.StoreEvaluation)
					route.Post("/evaluaciones/{id}/firmar", apicert.SignEvaluation)
					route.Post("/dgis/exportar", apicert.ExportDgis)
				})
			})

			// Clínico: Expediente, Agenda, Hospital, Urgencias y Laboratorio (BD real omnia_medical + RLS omnia_app)
			route.Prefix("/clinico").Middleware(
				security.NoStoreClinical{},
				security.RequireLicense{Module: "expediente"},
			).Group(func(route *routing.Router) {
				route.Middleware(security.RequireScope{Scope: "clinico:read"}).Group(func(route *routing.Router) {
					route.Get("/pacientes", clinicalops.Patients)
					route.Get("/notas", clinicalops.Notes)
					route.Get("/agenda/citas", clinicalops.Agenda)
					route.Get("/agenda/consultorios", clinicalops.Consultorios)
					route.Get("/hospital/camas", clinicalops.HospitalBeds)
					route.Get("/hospital/admisiones", clinicalops.HospitalAdmissions)
					route.Get("/urgencias", clinicalops.Urgencias)
					route.Get("/laboratorio/ordenes", clinicalops.LabOrders)
					route.Get("/laboratorio/ordenes/{orden}/resultados", clinicalops.LabResults)
				})
				route.Middleware(security.RequireScope{Scope: "clinico:write"}).Group(func(route *routing.Router) {
					route.Post("/pacientes", clinicalops.StorePatient)
					route.Post("/notas", clinicalops.StoreNote)
					route.Post("/agenda/citas", clinicalops.StoreCita)
					route.Post("/hospital/camas", clinicalops.StoreHospitalBed)
					route.Post("/hospital/admisiones", clinicalops.StoreHospitalAdmission)
					route.Post("/hospital/admisiones/{admision}/alta", clinicalops.DischargeHospitalAdmission)
					route.Post("/urgencias", clinicalops.StoreUrgencias)
					route.Post("/laboratorio/ordenes", clinicalops.StoreLabOrder)
					route.Post("/laboratorio/ordenes/{orden}/resultados", clinicalops.StoreLabResult)
				})
				route.Middleware(security.RequireScope{Scope: "clinico:sign"}).Group(func(route *routing.Router) {
					route.Post("/notas/{note}/firmar", clinicalops.SignNote)
					route.Post("/notas/{note}/enmiendas", clinicalops.AmendNote)
				})
			})

			// Abasto: Farmacia/Inventario, POS, Caja/Turnos, Compras y Almacén General
			route.Prefix("/abasto").Middleware(
				security.RequireLicense{Module: "farmacia"},
			).Group(func(route *routing.Router) {
				route.Middleware(security.RequireScope{Scope: "abasto:read"}).Group(func(route *routing.Router) {
					route.Get("/medicamentos", supply.Medicamentos)
					route.Get("/almacenes", supply.Almacenes)
					route.Get("/movimientos", supply.Movimientos)
					route.Get("/pos/turnos", supply.PosTurnos)
					route.Get("/pos/ventas", supply.PosVentas)
					route.Get("/compras/proveedores", supply.Proveedores)
					route.Get("/compras/ordenes", supply.ComprasOrdenes)
					route.Get("/almacen-general/articulos", supply.ArticulosGenerales)
				})
				route.Middleware(security.RequireScope{Scope: "abasto:write"}).Group(func(route *routing.Router) {
					route.Post("/medicamentos", supply.StoreMedicamento)
					route.Post("/pos/turnos", supply.OpenPosTurno)
					route.Post("/pos/turnos/{turno}/cerrar", supply.ClosePosTurno)
					route.Post("/pos/ventas", supply.StorePosVenta)
					route.Post("/compras/proveedores", supply.StoreProveedor)
					route.Post("/compras/ordenes", supply.StoreCompraOrden)
				})
				route.Middleware(security.RequireScope{Scope: "compras:receive"}).Group(func(route *routing.Router) {
					route.Post("/compras/ordenes/{orden}/recibir", supply.ReceiveCompraOrden)
				})
			})

			// Finanzas: Honorarios, Comisiones Bancarias, Cotizador y Nómina/RRHH
			route.Prefix("/finanzas").Middleware(
				security.RequireLicense{Module: "facturacion"},
			).Group(func(route *routing.Router) {
				route.Middleware(security.RequireScope{Scope: "finanzas:read"}).Group(func(route *routing.Router) {
					route.Get("/honorarios/liquidaciones", financehr.Liquidaciones)
					route.Get("/honorarios/comisiones", financehr.Comisiones)
					route.Post("/honorarios/calcular", financehr.CalcularHonorario)
					route.Get("/cotizaciones", financehr.Cotizaciones)
					route.Get("/rrhh/empleados", financehr.Empleados)
					route.Get("/nomina/periodos", financehr.NominaPeriodos)
					route.Get("/nomina/corridas", financehr.NominaCorridas)
				})
				route.Middleware(security.RequireScope{Scope: "finanzas:write"}).Group(func(route *routing.Router) {
					route.Post("/honorarios/liquidaciones", financehr.StoreLiquidacion)
					route.Post("/cotizaciones", financehr.StoreCotizacion)
					route.Post("/nomina/periodos", financehr.StoreNominaPeriodo)
					route.Post("/nomina/corridas", financehr.StoreNominaCorrida)
				})
				route.Middleware(security.RequireScope{Scope: "nomina:approve"}).Group(func(route *routing.Router) {
					route.Post("/nomina/corridas/{corrida}/aprobar", financehr.ApproveNominaCorrida)
				})
			})

			// Facturación CFDI 4.0 (HexaFact/PAC + Complementos)
			route.Prefix("/facturacion").Middleware(
				security.RequireLicense{Module: "facturacion"},
			).Group(func(route *routing.Router) {
				route.Middleware(security.RequireScope{Scope: "facturacion:read"}).Group(func(route *routing.Router) {
					route.Get("/comprobantes", billingops.Comprobantes)
					route.Get("/csd", billingops.CSDs)
				})
				route.Middleware(security.RequireScope{Scope: "facturacion:stamp"}).
					Post("/timbrar", billingops.TimbrarPAC)
				route.Middleware(security.RequireScope{Scope: "facturacion:cancel"}).
					Post("/cancelar", billingops.CancelarPAC)
			})

			// Impresión PDF Clínica
			route.Middleware(
				security.NoStoreClinical{},
				security.RequireLicense{Module: "expediente"},
				security.RequireScope{Scope: "clinico:read"},
			).Post("/impresion/pdf/clinico", billingops.RenderClinicalDocument)

			// Seguridad avanzada (esquema security.* bajo RLS omnia_app)
			route.Prefix("/seguridad").Middleware(
				security.NoStoreClinical{},
				security.RequireLicense{Module: "seguridad"},
				security.RequireScope{Scope: "seguridad:manage"},
			).Group(func(route *routing.Router) {
				route.Get("/accesos", securityops.DataAccessIndex)
				route.Post("/accesos", securityops.DataAccessStore)
				route.Get("/break-glass", securityops.BreakGlassIndex)
				route.Post("/break-glass", securityops.BreakGlassStore)
				route.Get("/dispositivos", securityops.DevicesIndex)
			})

			// Panel Super-Admin (estrictamente restringido a role=superadmin)
			route.Prefix("/admin").Middleware(
				security.RequireSuperAdmin{},
			).Group(func(route *routing.Router) {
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

	// Webhooks externos por clínica y webhook global de WhatsApp Cloud API (autenticados por firma HMAC)
	route.Get("/webhooks/whatsapp", webhooks.GlobalWhatsAppVerify)
	route.Post("/webhooks/whatsapp", webhooks.GlobalWhatsAppReceive)
	route.Post("/webhooks/mercadopago", mercadopago.GlobalWebhook)
	route.Get("/clinic-webhooks/whatsapp/{id}", webhooks.WhatsAppVerify)
	route.Post("/clinic-webhooks/whatsapp/{id}", webhooks.WhatsAppReceive)
	route.Post("/clinic-webhooks/mercadopago/{id}", webhooks.MercadoPagoReceive)
	route.Post("/webhooks/google-calendar", webhooks.GoogleCalendarReceive)

	// Servidor MCP (Model Context Protocol) para Agentes de IA (autenticado por Bearer token + RLS)
	route.Prefix("/mcp").Middleware(
		security.RequireBearerToken{},
		security.NoStoreClinical{},
		security.RequireLicense{Module: "agenda"},
	).Group(func(route *routing.Router) {
		route.Get("", mcp.Discovery)
		route.Post("", mcp.Handle)
	})

	// Agentes locales de impresión (autenticados por Bearer token SHA-256 por agente)
	route.Post("/print-agents/{id}/{operation}", printagents.Handle)

	// Agente Windows Omnia Print Agent v2 (autenticado por token por sucursal con telemetría y cola durable)
	route.Prefix("/print-agent").Group(func(route *routing.Router) {
		route.Post("/heartbeat", printagent.Heartbeat)
		route.Post("/jobs/claim", printagent.ClaimJob)
		route.Post("/jobs/{id}/ack", printagent.AckJob)
	})
}

func apiVersion(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"app":      version.Version,
		"commit":   version.Commit,
		"built_at": version.BuiltAt,
		"laravel":  laravel.Version,
	})
}
