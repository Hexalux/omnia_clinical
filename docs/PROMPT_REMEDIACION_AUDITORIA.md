# Prompt de remediación — Auditoría 360 de Omnia Clinical

> Copia todo lo que está debajo de la línea y pégalo en una sesión nueva de Claude Code abierta en `Omnia_Clinical`.
> Está pensado para ejecutarse **una fase a la vez**: cambia la línea `FASE A EJECUTAR` en cada sesión.
> Referencia completa de los hallazgos: [AUDITORIA_360.md](AUDITORIA_360.md).

---

## Contexto

Trabajas en **Omnia Clinical**, la migración de **Omnia Medical**, que está en Laravel 12 PHP en `C:\Users\Choripapa\Documents\Proyectos\Omnia_Medical`, hacia Laravel for Go (`go.laravel.com`). La pila es Go + React 19 + TypeScript + Inertia v3 + Tailwind v4, sobre PostgreSQL 17 con RLS.

En la auditoría del 2026-12-08 (`docs/AUDITORIA_360.md`) la migración quedó aproximadamente al 30–35 % y se encontraron 4 problemas críticos. Tu trabajo es corregirlos y cerrar brechas siguiendo el orden de abajo.

**FASE A EJECUTAR:** `<1 | 2 | 3 | 4 | 5 | 6>`

## Reglas obligatorias

1. Lee `AGENTS.md` y carga el skill de `.agents/skills/` que corresponda antes de escribir código: `writing-laravel-go-apps`, `auth-and-authorization`, `database-and-models`, `validation-and-input`, `testing-laravel-go-apps`, `inertia-frontend` o `queues-and-workflows`. **Nunca supongas APIs a partir de Laravel PHP.**
2. **El PHP es la fuente de verdad del comportamiento.** Antes de portar cualquier cosa, lee en Omnia Medical la ruta (`routes/tenant/*.php`), el controlador, el FormRequest, el Service y la Policy correspondientes, y reproduce las mismas reglas de negocio, validaciones y permisos.
3. **Solo existe una base de datos real:** `omnia_medical` (esquemas `salud.*`, `public.*`, `security.*`, `catalogos.*`). Todo acceso a datos de una clínica pasa por `legacy.WithTenantTx` con el rol `omnia_app`. **Prohibido** crear tablas paralelas nuevas.
4. Las notas firmadas y los movimientos de farmacia solo se anexan; nunca se editan ni se borran.
5. **TDD:** primero un test de feature en `tests/feature/` que falle, después la implementación. En cada endpoint prueba el caso permitido, el 403 sin permiso y el aislamiento entre clínicas.
6. Handlers delgados con acciones CRUD estándar. Si una operación no encaja (firmar, aprobar, timbrar), crea un subrecurso: por ejemplo, el paquete `handlers/clinical/notesignatures` con `Store`.
7. No toques el contrato `/api/v1/*` que ya usan los clientes instalados (reloj checador, PrintAgents, webhooks), salvo para añadir autorización.
8. Al terminar cada fase, ejecuta y deja en verde: `gofmt -w .`, `go vet ./...`, `go test ./...`, `npm run types:check`, `npm run check`.
9. Al cerrar la fase, actualiza `docs/AUDITORIA_360.md` (marca lo resuelto) y `docs/MIGRACION.md` (quita las afirmaciones de "paridad 100 %" que no sean ciertas). Haz commits con formato convencional (`fix:`, `feat:`), uno por bloque lógico.

---

## Fase 1 — Seguridad crítica (C2, C3, C4)

**Objetivo:** que ningún endpoint, web o API, sea accesible sin licencia del módulo y sin un permiso específico del verbo.

1. **Catálogo de permisos.** Lee el seeder y las policies de PHP (`app/Policies`, la tabla de permisos y `routes/tenant/*.php` con sus `->middleware('can:...')`). Define en Go permisos separados de lectura y escritura por módulo, por ejemplo `expediente.read`, `expediente.write`, `expediente.sign`, `nomina.approve`, `facturacion.stamp`, `facturacion.cancel`, `compras.receive` y `hospital.discharge`. Agrégalos al seeder.
2. **Rutas web (`routes/web.go`):**
   - Envuelve `/certificacion`, `/hospital`, `/finanzas` y `/compras` con `security.RequireLicense` + `security.RequirePermission`.
   - Dentro de cada grupo, los `Post`/`Patch`/`Delete` deben exigir el permiso de escritura o de acción, no `*.read`.
   - Mueve las comprobaciones `isSuperAdmin` de `handlers/webops/admin.go` a un middleware `security.RequireSuperAdmin` aplicado al grupo `/admin`.
3. **API v1 (`routes/api.go`):**
   - En cada grupo (`/clinico`, `/abasto`, `/finanzas`, `/facturacion`, `/seguridad`, `/certificacion`, `/catalogos`) aplica `RequireLicense` y `security.RequireScope` (ya existe en `security/bearer.go`, pero hoy ninguna ruta lo usa).
   - Define los scopes por grupo y verbo (`clinico:read`, `clinico:write`, `facturacion:stamp`…).
   - Verifica que `tokens.Issue` solo conceda scopes que el usuario tenga como permisos (`handlers/api/tokens/tokens.go:91`).
   - El token del reloj checador solo debe tener `asistencia:*`.
4. **Mensajería (C4):**
   - Quita `omnia:dispatch-messages` del `commands/schedule.go`.
   - Haz que `jobs/dispatch_clinic_message.go` devuelva un error explícito ("canal no implementado") en lugar de marcar `sent`, hasta que se haga la Fase 5.
   - Quita también `inspire` del scheduler.
5. **Cabeceras HTTP:**
   - Crea el middleware `security.SecurityHeaders`, portado de `app/Http/Middleware/SecurityHeaders.php` (CSP, HSTS, `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`).
   - Crea `security.NoStoreClinical`, portado de `ProtectClinicalCache.php` (`Cache-Control: no-store` en respuestas clínicas).
   - Regístralos de forma global en `bootstrap/app.go`.

**Hecho cuando:**
- Hay un test por grupo de rutas: 403 sin licencia, 403 sin permiso o scope, 200 con ambos.
- El token del checador recibe 403 en `/api/v1/clinico/notas`.
- Las cabeceras están presentes en todas las respuestas.

---

## Fase 2 — Unificar el modelo de datos (C1)

**Objetivo:** que la UI web y la API operen sobre las mismas tablas reales de `omnia_medical`.

1. Inventaria los handlers que usan `models.*` sobre tablas propias de Go: `handlers/clinical`, `pharmacy`, `agenda`, `billing` y `catalogs`. Las tablas vienen de las migraciones `2026_12_04_00000[3-7]`.
2. Reescribe esos handlers para que usen las funciones de `legacy/*` que ya usa la API (`legacy/clinical.go`, `clinical_write.go`, `supply*.go`, `billing.go`). Si falta alguna función, agrégala en `legacy/`, nunca en el handler.
3. Mapea los props de Inertia a la forma de las tablas reales y actualiza las páginas `resources/js/pages/*/Index.tsx` y los tipos en `resources/js/types`.
4. Agrega **paginación** a todos los índices (web y API) con un límite por defecto de 25 y máximo de 100.
5. Crea una migración que elimine las tablas paralelas de las fases 3–6 que queden sin uso. Antes, confirma con `grep` que nada las referencia. No borres `users`, `tenants` ni las tablas de seguridad o licencias que sí se usan.
6. Elimina los modelos huérfanos de `models/`.

**Hecho cuando:**
- Un paciente creado en `/expediente` aparece en `GET /api/v1/clinico/pacientes` y en `salud.pacientes`.
- Ningún handler web consulta tablas que no existan en Omnia Medical.
- Los tests de RLS siguen en verde.

---

## Fase 3 — Autenticación completa

Porta desde `routes/auth.php` y `app/Http/Controllers/Auth`:

- Recuperar y restablecer contraseña, con la notificación `ResetPasswordNotification`.
- Activación de cuenta por invitación (`activar-cuenta/{token}`), con `TenantAdminInvitation`.
- Cambio obligatorio de contraseña: middleware `RequirePasswordChange` y `password/cambiar`.
- Verificación de correo y confirmación de contraseña para acciones sensibles.
- Perfil (`/profile`: ver, editar, eliminar).
- Configuración de MFA (`mfa/setup`) con el flujo de PHP, si difiere del actual.
- Registro, solo si `RegistrationGate` lo permite.
- Configura el correo de Laravel for Go y crea `PlatformTestMail`.

**Hecho cuando:** hay un test de feature por flujo, con throttling en reset y en la verificación.

---

## Fase 4 — Módulos clínicos y fiscales (por riesgo)

Por cada módulo: lee las rutas PHP de la tabla de abajo, porta las rutas faltantes (web y, si aplica, API), crea las páginas Inertia (listado, detalle y formularios) y añade tests.

| Orden | Módulo | Rutas PHP | Prioridad dentro del módulo |
|---|---|---|---|
| 4.1 | Expediente | `routes/tenant/expediente.php`, `app/Modules/Salud/Routes/web.php` | antecedentes, demografía NOM-024, encuentros, consentimientos, signos vitales, CIE-10, atender cita, impresión de nota y expediente, certificados y firma avanzada (`AdvancedClinicalSigning`, `CmsSignature`), sello de tiempo, revisión jurídica |
| 4.2 | Recetas e inventario | `routes/tenant/inventario.php` | recetas (entregas, devoluciones, cierre), dispensación, solicitudes de farmacia (aprobar, surtir, escalar), existencias, kárdex, lotes y caducidades, almacenes, recepciones, trazabilidad |
| 4.3 | Hospital y urgencias | `routes/tenant/hospital.php` | cuentas del paciente (cargos, pagos, timbrado, REP), traslados, cuidados, epicrisis, interconsultas, observación de urgencias, quirófano |
| 4.4 | Facturación | `routes/tenant/facturacion.php` | descarga de XML, búsqueda de productos, factura desde paciente, adaptador **FormasDigitales** (`app/Services/Facturacion/Pac`) junto al de HexaFact, con `PAC_MODE` obligatorio en producción |
| 4.5 | Nómina y RRHH | `routes/tenant/administracion.php` | cerrar corrida, timbrar CFDI de nómina, recibos, departamentos, puestos, contratos, cuentas bancarias (cifradas), incidencias (vacaciones, permisos, incapacidades, riesgos) |
| 4.6 | Laboratorio | `routes/tenant/laboratorio.php` | muestras y sus transiciones, catálogo, proveedores, convenios, adjuntos, conciliación |
| 4.7 | POS y caja | `pos.php`, `honorarios.php` | completar o cancelar venta, ticket, devoluciones, reabasto, reportes, autorizaciones, cobros, aprobar y pagar liquidaciones, estado de cuenta en PDF |
| 4.8 | Checador | `checador.php` | mi jornada, kiosco, correcciones, horas extra, dispositivos, exportación STPS |
| 4.9 | Cotizador y compras | `cotizador.php`, `compras.php`, `almacen_general.php` | aceptar, recotizar, convertir, PDF, catálogo de servicios y paquetes; autorizar orden, proveedores, almacén general, validar IVA |

Para cada acción con reglas por registro (autor de la nota, médico tratante, dueño del cobro), porta la Policy PHP como `auth.Ability` en el paquete del modelo.

---

## Fase 5 — Plataforma, integraciones y super-admin

1. **Mensajería real:** porta `App\Services\Integrations\WhatsApp`, el canal de correo y `message_consents`. Reactiva `omnia:dispatch-messages` solo cuando el envío real esté probado con un fake HTTP.
2. **Impresión, Edge y conexiones:** `printing.php`, `edge.php` y `connections.php` (checkout de MercadoPago).
3. **Scheduler:** iguala `routes/console.php`:
   - `omnia:backup` diario, que crea el backup y no solo consulta su estado.
   - `omnia:permisos:expirar` cada 5 minutos.
   - `omnia:solicitudes:autocerrar` cada hora.
   - `omnia:cotizador:vencimientos` diario a las 06:00.
   - El heartbeat del scheduler.
   - La limpieza de mensajes e integraciones.
   - Agrega también `omnia:version`.
4. **Super-admin:** módulos, reenviar activación, reactivar, sincronizar HexaFact, ciclo de vida de suscripciones (renovar, cambiar plan, suspender, reactivar, cancelar, registrar pago), configuración por clínica, ajustes de correo, exportar y verificar auditoría, trabajos fallidos, backups (crear, verificar, descargar, borrar).
5. **Módulos sin equivalente:** perfiles, operación (usuarios, médicos, consultorios), sucursales, clientes y documentos, solicitudes internas, respaldo por clínica.
6. **Seguridad avanzada:** políticas de acceso por clínica (`EnforceTenantAccessPolicy`), aprobar y revocar dispositivos, excepciones de acceso, límite de consultas de pacientes (`PatientQueryRateLimiterService`), exportación de datos con aprobación.
7. **API faltante:** `GET /api/v1/user` y `POST /api/v1/integration/events`.

---

## Fase 6 — Calidad y entrega

- Lleva la cobertura de pruebas al 80 % o más (`go test -cover ./...`). Prioriza los handlers de escritura y `legacy/`.
- Agrega un Dockerfile multi-stage (Go + assets de Vite), un docker-compose con PostgreSQL 17 y Gotenberg, y CI en `.github/workflows` (gofmt, vet, test, types:check, check, build).
- Porta `ops/RELEASE-RUNBOOK.md` y los scripts de backup y restauración.
- Haz una revisión final con los agentes `ecc:security-reviewer`, `ecc:healthcare-reviewer` y `ecc:go-reviewer`, y corrige todo lo CRITICAL y HIGH.
- Actualiza `docs/MIGRACION.md` con el porcentaje real de paridad por módulo.

---

## Formato de entrega por fase

Al terminar, responde con:
1. Qué se resolvió, con los IDs de la auditoría (C1–C4 o el módulo).
2. Archivos principales tocados.
3. La salida resumida de tests, vet y types.
4. Qué quedó pendiente y por qué.
