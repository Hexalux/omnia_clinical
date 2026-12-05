package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/attendance"
	"app/handlers/api/printagents"
	"app/handlers/api/tokens"
	"app/handlers/api/webhooks"
	"app/security"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("/v1").Group(func(route *routing.Router) {
		route.Post("/auth/tokens", tokens.Issue)

		route.Middleware(security.RequireBearerToken{}).Group(func(route *routing.Router) {
			route.Delete("/auth/tokens/current", tokens.Revoke)
			route.Get("/meta", tokens.Meta)

			// Reloj Checador (Agente Windows U.are.U 4500 y App Android)
			route.Prefix("/asistencia").Group(func(route *routing.Router) {
				route.Post("/marcajes", attendance.StorePunch)
				route.Post("/sincronizar-lote", attendance.SyncBatch)
				route.Post("/dispositivos/latido", attendance.Heartbeat)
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
