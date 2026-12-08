# Auditoría 360 — Omnia Clinical (Go) vs Omnia Medical (PHP)

Fecha: 2026-12-08 · Base original: `main` @ `259cc7a` · Revisión actualizada: `main` @ `90ef515`

## Resumen ejecutivo

`docs/MIGRACION.md` marca todas las fases como ✅, pero la verificación contra el código fuente de Omnia Medical muestra que la migración está **aproximadamente al 30–35 %** en superficie funcional, y que hay **4 problemas críticos** que impiden un corte a producción.

| Dimensión | Omnia Medical (PHP) | Omnia Clinical (Go) | Cobertura |
|---|---|---|---|
| Rutas HTTP (web + API) | ~430 | ~145 | ~34 % |
| Vistas / páginas UI | 247 Blade | 14 páginas React | ~6 % |
| Tablas de BD usadas | 182 | ~51 de las tablas legadas + tablas propias de Go | ~28 % |
| Comandos de consola | 10 | 9 (+ `inspire`) | ~90 % |
| Tareas programadas | 7 | 6 (distintas) | parcial |
| Tests | 112 archivos | 22 archivos (26 tests, todos en verde) | — |
| Middleware de seguridad | 13 | 4 (Authenticate, RequireTenant, RequireLicense/Permission, Bearer) | ~30 % |

Estado del build: `go build`, `go vet`, `go test ./...` y `npm run types:check` pasan.

---

## 🔴 Críticos (bloquean el corte)

### C1. Dos modelos de datos paralelos (split-brain) — ❌ Pendiente (Fase 2)
Las páginas web (`handlers/clinical`, `pharmacy`, `agenda`, `billing`, `catalogs`) leen y escriben en **tablas nuevas creadas por Go** (`patients`, `clinical_notes`, `appointments`, `pharmacy_items`, `pos_sales`, `cfdi_invoices`…, migraciones `2026_12_04_00000[4-7]`). La API `/api/v1` (`legacy/*`) lee y escribe en las **tablas reales** de `omnia_medical` (`salud.pacientes`, `salud.citas`, etc.).
→ Un paciente creado en `/expediente` no existe para la API ni para Omnia Medical, y al revés. La UI de Expediente, Farmacia, Agenda y Facturación **no opera sobre la BD real**.
**Acción:** reescribir esos handlers sobre `legacy.WithTenantTx` y retirar las tablas de las fases 3–6 (o convertirlas en vistas).

### C2. API v1 sin autorización por licencia/permiso/alcance — ✅ Resuelto (Fase 1)
Todos los grupos de `routes/api.go` exigen ahora `security.RequireLicense` + `security.RequireScope` por grupo y por verbo (`clinico:read/write/sign`, `abasto:read/write`, `compras:receive`, `finanzas:read/write`, `nomina:approve`, `facturacion:read/stamp/cancel`, `seguridad:manage`, `asistencia:write`, `catalogos:read`, `certificacion:read/write`), y `/admin` usa `security.RequireSuperAdmin`. Verificado por `TestAuditPhase1C2C3C4ScopesPermissionsNoStoreAndVersion`.

### C3. Rutas web sin licencia ni permiso — ✅ Resuelto (Fase 1)
Todas las rutas web en `routes/web.go` aplican `security.RequireLicense` + permisos separados de lectura y escritura/acción (`expediente.read/write/sign`, `hospital.write/discharge`, `farmacia.read/write`, `compras.receive`, `facturacion.read/create`, `finanzas.read/write`, `nomina.approve`), y `/admin` usa middleware centralizado `security.RequireSuperAdmin`.

### C4. Mensajería simulada que marca mensajes como enviados — ✅ Resuelto (Fase 1)
Se retiró `omnia:dispatch-messages` (y `inspire`) de `commands/schedule.go`, se programó `omnia:backup` diario y `jobs/dispatch_clinic_message.go` devuelve ahora `ErrMessagingChannelNotImplemented` cuando `DryRun=false` para impedir falsos `sent` hasta portar WhatsApp/SMTP real en Fase 5.

---

## 🟠 Altos — módulos sin migrar o migrados parcialmente

| Módulo PHP (rutas) | En Go | Qué falta |
|---|---|---|
| **Auth** (23) | login, 2FA y logout | registro, recuperar/restablecer contraseña, activación de cuenta (invitación), cambio obligatorio de contraseña, verificación de correo, confirmar contraseña, perfil (`/profile`) |
| **Expediente** (31 + 11 en el módulo Salud) | pacientes y notas básicas (sobre tablas nuevas, ver C1) | antecedentes, demografía NOM-024, encuentros, consentimientos, signos vitales, diagnósticos CIE-10, impresión de nota/expediente, atender cita, certificados profesionales, firma avanzada CMS, sello de tiempo, revisión jurídica, documentos externos, exportación FHIR |
| **Inventario / Recetas** (36) | lista de medicamentos y movimientos | recetas (entregas, devoluciones, cierre), solicitudes de farmacia (aprobar, surtir, escalar), dispensación, existencias, kárdex, lotes y caducidades, almacenes CRUD, recepciones, trazabilidad, consumos por área |
| **Hospital** (26) | camas, admisiones y alta | traslados, cuidados de enfermería, epicrisis, cuentas del paciente (cargos, pagos, timbrado, REP), interconsultas, observación de urgencias, quirófano |
| **Laboratorio** (12) | órdenes y resultados | muestras (transiciones), catálogo de estudios, proveedores, convenios, adjuntos, conciliación |
| **Administración / RRHH** (39) | lista de empleados y nómina (periodos, corridas, aprobar) | departamentos, puestos, contratos, cuentas bancarias, documentos, bajas/reingresos, turnos, asistencias, vacaciones, permisos, incapacidades, riesgos de trabajo, cerrar corrida, **timbrar CFDI de nómina**, recibos, gobierno/CAPA |
| **Checador** (10) | API del reloj (marcajes, lote, latido) | mi jornada, kiosco, correcciones, horas extra, dispositivos, exportación STPS |
| **POS** (15) | turnos (abrir/cerrar) y ventas | completar/cancelar venta, ticket, devoluciones, reabasto, reportes, autorizaciones |
| **Cotizador** (16) | listar y crear | PDF, aceptar, respetar precio, recotizar, convertir, cobrar pagos, catálogo de servicios y paquetes, configuración, vencimientos (cron `omnia:cotizador:vencimientos`) |
| **Honorarios / Caja** (16) | liquidaciones, comisiones y cálculo | cobros (crear/cancelar), aprobar/pagar/eliminar liquidación, estado de cuenta PDF, corte |
| **Compras / Almacén general** (17) | proveedores y órdenes (crear/recibir) | editar/activar proveedor, autorizar orden, asignar almacenes, kárdex del almacén general, entradas, validar IVA |
| **Facturación** (8 + módulo Salud) | CSD, comprobantes, timbrar y cancelar | descarga de XML, búsqueda de productos, factura desde paciente, PAC **FormasDigitales** (solo existe HexaFact, y por defecto en `simulation`) |
| **Seguridad** (18) | TOTP, bitácora de accesos, break-glass y dispositivos (solo lectura) | políticas de acceso por tenant, aprobar/revocar dispositivos, excepciones de acceso, rate-limit de consultas de pacientes, exportación de datos |
| **Super-admin** (≈50 en `web.php`) | tenants, planes, suscripciones, licencias y backups (listar) | módulos, reenviar activación, reactivar, sincronizar HexaFact, renovar/suspender/cancelar/cambiar plan/pago de suscripción, configuración por tenant, ajustes de correo, exportar/verificar auditoría, observabilidad de jobs fallidos, crear/verificar/descargar/borrar backups |
| **Sin equivalente** | — | Perfiles y recursos (8), Operación: usuarios, médicos y consultorios (16), Sucursales, Clientes, Documentos, Solicitudes internas (12), Mensajería (7), Impresión (5), Conexiones/MercadoPago checkout (3), Edge (6), Respaldo por tenant (7) |

Tablas legadas que Go no toca (muestra): `salud.recetas*`, `salud.signos_vitales`, `salud.diagnosticos`, `salud.consentimientos`, `salud.interconsultas`, `salud.lab_muestras`, `salud.pos_devoluciones`, `salud.farmacia_solicitudes`, `salud.firmas_avanzadas`, `salud.sellos_tiempo_clinicos`, `salud.checador_*`, `salud.edge_*`, `salud.clinic_print_jobs`, `public.rrhh_*` (14 tablas), `public.cuentas_paciente`, `public.quirofano_casos`, `public.gobierno_*` y `security.tenant_access_policies` / `access_exceptions` / `data_exports` / `query_policies`.

---

## 🟡 Medios

- **Middleware no portado:**
  - ✅ `SecurityHeaders` (CSP, HSTS, `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`), `NoStoreClinical` (`Cache-Control: no-store` en rutas clínicas Web y API) y `RateLimit` en Auth implementados (`security/headers.go`, `security/ratelimit.go`).
  - ❌ Pendientes: `AssignCorrelationId`, `RequirePasswordChange`, `EnforceTenantAccessPolicy`, `EnforceClinicalRuntime`, `RequireClinicSchema`.
- **Policies:** las 8 de PHP (Paciente, ClinicalNote, Encounter, Cobro, Liquidación, Comisión, PrescriptionRequest, QueryPolicy) no tienen equivalente `auth.Ability`; la autorización por registro (autor de la nota, médico tratante) no existe.
- **Programador:**
  - ✅ `omnia:version` y `omnia:backup` ya existen en `commands/platform_ops.go` (desde `d4281b7`).
  - ❌ Pendientes en `commands/schedule.go`: programar `omnia:backup` diario, agregar `omnia:permisos:expirar`, `omnia:solicitudes:autocerrar`, `omnia:cotizador:vencimientos`, heartbeat del scheduler y retirar `inspire` y `omnia:dispatch-messages`.
- **Notificaciones y correo:** no existen `TenantAdminInvitation`, `ResetPasswordNotification`, `ClinicNotice` ni `PlatformTestMail`.
- **Sin paginación:** los índices hacen `Get()` de toda la tabla (p. ej. `handlers/clinical/clinical.go:92`), lo que no escala con expedientes reales.
- **Endpoint API PHP faltante:** `GET /api/user` y `POST /api/integration/events`.
- **Tamaño de la UI:** cada módulo es una sola página `Index.tsx`; no hay vistas de detalle, formularios de edición ni impresión.

## 🟢 Bajos / infraestructura

- 🔶 Infraestructura: en `90ef515` se agregaron CI/CD (`.github/workflows/ci.yml`, `deploy.yml`), `.env.production.example`, unidades `systemd` (`deploy/`) y `docs/DESPLIEGUE_BETA_PRODUCCION.md`. Siguen pendientes `Dockerfile` multi-stage, `docker-compose.yml`, `ops/RELEASE-RUNBOOK.md` y scripts de backup/restore.
- No hay i18n (`lang/` en PHP).
- Faltan las pruebas de RLS con usuario `omnia_app` del lado PHP (`phpunit.docker.rls.xml`); en Go hay `rls_test.go`, pero solo 26 tests frente a 112 archivos de prueba en PHP. No hay cobertura de los handlers web de escritura.
- `docs/MIGRACION.md` declara "paridad 100 %" y "12 módulos completos", lo cual es inexacto y debe corregirse.

---

## Plan de remediación sugerido

> Prompt listo para ejecutar fase por fase: [PROMPT_REMEDIACION_AUDITORIA.md](PROMPT_REMEDIACION_AUDITORIA.md)

1. **Semana 1 — seguridad (C2, C3, C4):** permisos por grupo y verbo en web y API, `RequireScope` en tokens, separar permisos de lectura y escritura, desactivar la mensajería simulada y agregar `SecurityHeaders` + `no-store`.
2. **Semanas 2–3 — unificación de datos (C1):** mover Expediente, Agenda, Farmacia y Facturación web a `legacy` sobre las tablas reales; eliminar las tablas paralelas; agregar paginación.
3. **Auth completo:** reset de contraseña, invitación/activación, cambio forzado y perfil.
4. **Por módulo, en orden de riesgo clínico y fiscal:** Expediente (consentimientos, signos, CIE-10, firma) → Recetas/Inventario → Hospital (cuentas y cargos) → Facturación (XML, FormasDigitales) → Nómina CFDI → POS → Lab → RRHH/Checador → Cotizador → Super-admin → módulos sin equivalente.
5. **Plataforma:** scheduler completo, notificaciones, Docker y CI, y subir la cobertura de pruebas al 80 %.
