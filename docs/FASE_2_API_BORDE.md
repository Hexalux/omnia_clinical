# Fase 2 — API v1 de Borde (Tokens, Reloj Checador, Webhooks y PrintAgents)

## Resumen
Migra los endpoints de API pura y alta concurrencia manteniendo **compatibilidad 1:1 con `/api/v1/*`** para no romper agentes Windows (U.are.U 4500), apps Android, agentes de impresión ni webhooks ya configurados en clínicas.

## Endpoints implementados

| Método | Ruta | Autenticación | Descripción |
|---|---|---|---|
| `POST` | `/api/v1/auth/tokens` | Email + Password (+ TOTP si activo) | Emite token Bearer SHA-256 con alcances validados por permisos |
| `DELETE` | `/api/v1/auth/tokens/current` | Bearer Token | Revoca el token actual |
| `GET` | `/api/v1/meta` | Bearer Token + RLS | Metadatos de app, tenant activo y alcances |
| `POST` | `/api/v1/asistencia/marcajes` | Bearer Token + RLS | Registro idempotente de marcaje (`tenant_id + operacion_id`) con hash SHA-256 |
| `POST` | `/api/v1/asistencia/sincronizar-lote` | Bearer Token + RLS | Sincronización offline de hasta 200 marcajes |
| `POST` | `/api/v1/asistencia/dispositivos/latido` | Bearer Token + RLS | Heartbeat de terminales U.are.U / kioscos / Android |
| `GET` | `/api/clinic-webhooks/whatsapp/{id}` | `hub_verify_token` (tiempo constante) | Verificación de suscripción Meta/WhatsApp |
| `POST` | `/api/clinic-webhooks/whatsapp/{id}` | HMAC-SHA256 (`X-Hub-Signature-256`) | Recepción de eventos WhatsApp dentro de transacción RLS |
| `POST` | `/api/clinic-webhooks/mercadopago/{id}` | HMAC-SHA256 (`X-Signature`) | Recepción de notificaciones MercadoPago dentro de transacción RLS |
| `POST` | `/api/print-agents/{id}/{operation}` | Bearer 64-char SHA-256 + licencia `integracion` | Operaciones `heartbeat`, `claim` (con lease) y `transition` |

## Tablas nuevas (`2026_12_04_000003_create_phase2_api_edge_tables.go`)
- `personal_access_tokens`, `attendance_devices`, `attendance_punches`, `clinic_connections`, `webhook_events`, `print_agents`, `print_jobs`.

## Verificación
- `go vet ./...`
- `go test -v -count=1 ./...` (`TestPhase2ApiTokensAttendanceWebhooksAndPrintAgents`)
