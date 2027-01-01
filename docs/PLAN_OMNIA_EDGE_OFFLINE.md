# Plan Técnico: Omnia Edge (Operación Offline-First)

> **Estado:** Propuesta técnica para aprobación  
> **Versión base:** Omnia Clinical `v1.12.3`  
> **Ámbito:** Consultorios particulares, Farmacia POS, Clínicas y Hospitales sin conectividad estable  
> **Cumplimiento:** `NOM-004-SSA3-2012`, `NOM-024-SSA3-2012`, `NOM-007-SSA3-2011`, `LFPDPPP` (PostgreSQL 17 RLS)

---

## 1. Objetivo y Principio Rector

Permitir que un tenant siga operando **cuando se cae el internet** sin pérdida de datos, sin duplicar registros clínicos ni fiscales, y manteniendo trazabilidad normativa al reconectar.

**Principio rector:** *Append-only* para datos clínicos/normativos y *outbox idempotente* con `client_mutation_id` (UUID v4). Las operaciones que requieren servicios externos (timbrado SAT CFDI 4.0, WhatsApp Business, Mercado Pago en línea, Google Calendar) se **encolan o bloquean con mensaje explícito** mientras no haya conexión.

---

## 2. Arquitectura General (Cloud ↔ Edge)

```text
[Navegador / Tablet Clínica — PWA + IndexedDB cifrado]
                     │
                     ▼ (LAN local si existe Edge Node, o directo a Cloud)
[Omnia Edge Node — opcional para Clínicas y Hospitales]
   • Mismo binario Go + SQLite (WAL) o PostgreSQL local
   • omnia-print-agent integrado (TCP 9100 / Windows Spooler)
                     │
                     │ HTTPS + TLS + Firma HMAC + Token por sede
                     │ POST /api/sync/push (lotes idempotentes)
                     │ GET  /api/sync/pull?since=<cursor>
                     ▼ (cuando regresa internet)
[Omnia Cloud — PostgreSQL 17 RLS (fuente global de verdad)]
```

---

## 3. Fases de Implementación

### Fase 1 — Resiliencia en Navegador (Consultorio Básico y POS)
*Riesgo bajo · Sin hardware adicional*

1. **PWA + Service Worker (`vite-plugin-pwa` o SW nativo en `public/`):**
   - Precargar shell de la aplicación (`app.tsx`, CSS, iconos `UiIcons.tsx`, catálogos frecuentes).
   - Estrategia *Network-First* para rutas Inertia y *Cache-First* para assets con hash.
2. **Almacén local cifrado (IndexedDB + Web Crypto AES-GCM):**
   - Cachear únicamente el **día operativo** del médico/caja: citas de hoy, lista básica de pacientes citados, signos vitales previos, catálogo de productos POS y catálogo resumido CIE-10.
   - Clave de sesión derivada por usuario y expiración automática al cerrar sesión (**LFPDPPP**).
   - **Prohibido** persistir llaves privadas, CSD SAT, tokens OAuth o adjuntos completos en el navegador.
3. **Cola de mutaciones *Outbox* local:**
   - Campos: `client_mutation_id` (UUID v4), `entity_type`, `action`, `payload`, `created_at_client`, `device_id`, `status` (`pending` | `syncing` | `synced` | `conflict` | `failed`).
   - Operaciones permitidas offline:
     - Borradores de **nota clínica** y **signos vitales**.
     - **Ventas de mostrador POS** (con folio temporal `OFF-<sede>-<seq>` conciliado al subir).
     - Actualización de estado de cita (*llegó*, *en consulta*, *atendida*).
4. **Indicador global en `ClinicalLayout.tsx`:**
   - `En línea` (neutro) · `Sin conexión · X cambios pendientes` (ámbar) · `Sincronizando...` (cyan) · `Requiere revisión` (rojo, abre detalle de conflicto).
5. **Reintento automático:**
   - Listeners `window.addEventListener('online', ...)` + *exponential backoff* (5 s → 15 s → 45 s → máx. 5 min) + botón manual *Sincronizar ahora*.

### Fase 2 — API de Sincronización Idempotente (Backend Go)
*Compatible con PostgreSQL 17 RLS*

1. **Migración forward-only (`sync_outbox_log` + `sync_cursors`):**
   ```sql
   CREATE TABLE IF NOT EXISTS public.sync_outbox_log (
       id                 BIGSERIAL PRIMARY KEY,
       tenant_id          BIGINT NOT NULL,
       sede_id            BIGINT,
       device_id          TEXT NOT NULL,
       user_id            BIGINT NOT NULL,
       client_mutation_id UUID NOT NULL,
       entity_type        TEXT NOT NULL,   -- nota_clinica | signos_vitales | venta_pos | cita_estado
       action             TEXT NOT NULL,   -- create | update
       payload_json       JSONB NOT NULL,
       created_at_client  TIMESTAMPTZ NOT NULL,
       received_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
       status             TEXT NOT NULL DEFAULT 'applied', -- applied | duplicate | conflict | rejected
       server_entity_id   BIGINT,
       error_message      TEXT,
       UNIQUE (tenant_id, client_mutation_id)
   );
   ```
   - Habilitar **Row-Level Security (`tenant_id = current_setting('app.current_tenant_id')::bigint`)** igual que el resto de las tablas de Omnia Clinical.
2. **Endpoints protegidos (Bearer token / sesión autenticada + rate limit):**
   - `POST /api/sync/push` — recibe lotes de hasta `50` mutaciones; procesa cada una en transacción; duplicados por `(tenant_id, client_mutation_id)` responden `status: "duplicate"` sin volver a insertar.
   - `GET /api/sync/pull?since=<cursor>&limit=100` — devuelve deltas ordenados por cursor (`updated_at`, `id`) únicamente del `tenant_id` activo.
   - `GET /api/sync/status` — resumen de pendientes/conflictos por sede y dispositivo.
3. **Resolución de conflictos por dominio:**

| Dominio | Estrategia | Justificación |
|---|---|---|
| Notas clínicas (`NOM-004`) | **Append-only** (nunca sobrescribir) | Integridad médico-legal y auditoría |
| Signos vitales | **Append-only** con timestamp cliente + servidor | Serie temporal real del paciente |
| Movimientos de farmacia / Kárdex | **Append-only** (libro inmutable) | Conciliación FEFO y prevención de mermas |
| Ventas POS de mostrador | Folio temporal `OFF-*` → folio oficial al sincronizar | Cero colisión de consecutivos |
| Citas (estado/horario) | **Last-Write-Wins** por campo + alerta si dos equipos editaron el mismo campo | Operación ágil en recepción |
| Datos demográficos | Merge por campo + cola de revisión manual ante conflicto | Evita borrar correcciones de CURP/teléfono |

4. **Dead-letter / poison pills:**
   - Si una mutación falla por validación de negocio (ej. paciente fusionado o producto inactivo), se marca `rejected` con motivo legible para que **no bloquee** el resto de la cola.

### Fase 3 — Omnia Edge Node (Android SQLite3 y Clínicas/Hospitales LAN)
*Operación ligera sin instalar PostgreSQL en el dispositivo*

1. **Android / Tablets (mínimo peso con SQLite3):**
   - **No requiere PostgreSQL en el dispositivo.** Usa **SQLite3 en modo WAL** embebido (binario Go puro o app móvil ligera/Capacitor) con almacenamiento mínimo (~15–25 MB total incluyendo datos del día).
   - Mismo contrato de sincronización idempotente (`POST /api/v1/sync/push`, `GET /api/v1/sync/pull`, `GET /api/v1/sync/status`).
2. **Empaquetado LAN (Clínicas/Hospitales):** Docker Compose o mini-PC Windows/Linux en la clínica con:
   - Binario Go de Omnia Clinical en modo `EDGE_MODE=true`.
   - Base local **SQLite3 (WAL)** por defecto (ligera, cero mantenimiento); **PostgreSQL local** solo opcional para hospitales con >10 usuarios concurrentes.
   - Agente `omnia-print-agent` (`v1.5.1+`) integrado para tickets y recetas locales.
2. **Emparejamiento seguro con Omnia Cloud:**
   - Token único por sede (`EDGE_NODE_TOKEN`) almacenable con rotación desde `/administracion`.
   - Firma HMAC-SHA256 en cada lote de `push`/`pull` con ventana anti-replay (`X-Sync-Timestamp`).
3. **Alcance en Edge:**
   - Consultas, agenda interna, enfermería/camas, recetas locales QR (verificables en Cloud al sincronizar), farmacia FEFO/POS y laboratorio interno.
   - Cola persistente de PDFs/adjuntos para subida en segundo plano cuando el ancho de banda regrese.

---

## 4. Seguridad y Privacidad (`LFPDPPP` / `NOM-024`)

- **Cifrado en reposo:** AES-256-GCM en Edge Node (`security/envelope.go`) y Web Crypto en IndexedDB.
- **Aislamiento multi-tenant:** RLS obligatorio en `sync_outbox_log`; un Edge Node solo sincroniza su propio `tenant_id` y `sede_id`.
- **Auditoría:** cada evento aplicado guarda `device_id`, `user_id`, `created_at_client` y `received_at` para distinguir captura offline de captura en línea.
- **Borrado remoto:** si se revoca un dispositivo/tablet, el servidor devuelve `401` y el cliente limpia el almacenamiento local cifrado.

---

## 5. Criterios de Aceptación (MVP Fase 1 + Fase 2)

- [ ] Con navegador en modo *Offline* (DevTools), el médico puede ver la agenda del día y guardar un borrador de nota + signos vitales.
- [ ] El cajero puede registrar una venta POS de mostrador con folio temporal `OFF-*`.
- [ ] Al restaurar la conexión, el worker envía el lote a `POST /api/sync/push` y la UI actualiza el indicador a `En línea`.
- [ ] Reenviar el mismo `client_mutation_id` **no duplica** registros (`status: "duplicate"`).
- [ ] Pruebas automatizadas en `tests/feature/sync_offline_test.go` cubren idempotencia, aislamiento RLS entre tenants y rechazo controlado (*dead-letter*).

---

## 6. Orden Recomendado de Entrega (PRs pequeños)

1. **PR A — Backend base:** migración `sync_outbox_log` (con RLS) + `POST /api/sync/push` + `GET /api/sync/pull` + pruebas Go.
2. **PR B — Frontend cola offline:** módulo IndexedDB cifrado + indicador de estado en `ClinicalLayout.tsx` + banner de pendientes/conflictos.
3. **PR C — Flujos piloto:** conectar **Agenda del día (lectura)**, **borradores de nota/signos** y **POS mostrador**.
4. **PR D — Omnia Edge Node (Docker/mini-PC):** empaquetado para Clínicas y Hospitales.
