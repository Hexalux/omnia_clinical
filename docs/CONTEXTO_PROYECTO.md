# Contexto del proyecto — Omnia Clinical

Resumen breve para que un agente (o una persona nueva) entienda el proyecto antes de tocar código. Fecha: 2026-12-13.

## Qué es

Plataforma clínica/hospitalaria **multi-tenant** para México (expediente clínico, agenda, hospital, urgencias, laboratorio, farmacia, POS, compras/almacén, RRHH/nómina, honorarios, facturación CFDI 4.0). Es una migración de un sistema Laravel PHP (`Omnia_Medical`) a Go, que sigue leyendo y escribiendo sobre la base de datos real `omnia_medical`.

Versión actual: `v1.0.0-beta.1-dev` (`version/`). Cumplimiento normativo relevante: **NOM-004, NOM-024 (DGIS/GIIS), LFPDPPP y SAT CFDI 4.0**.

## Stack

| Capa | Tecnología |
|---|---|
| Backend | Go 1.27 + **Laravel for Go** (`go.laravel.com v0.2.0`), módulo `app` |
| Frontend | React 19 + TypeScript + **Inertia v3** + Tailwind v4, compilado con Vite Plus (`vp`) |
| BD | PostgreSQL 17 (imagen `pgvector/pgvector:pg17`) con **Row-Level Security** |
| PDFs | Gotenberg (`GOTENBERG_URL`) |
| Integraciones | Google Calendar (OAuth y sincronización bidireccional), MercadoPago, WhatsApp, PAC HexaFact, SMTP configurable desde el panel |
| Despliegue | `Dockerfile` + `docker-compose.yml` (app, postgres, gotenberg); healthcheck en `/api/readyz` |

No hay que inventar APIs de Laravel PHP: hay que consultar la documentación de `go.laravel.com` con la skill `writing-laravel-go-apps` (ver `AGENTS.md`).

## Estructura (lo importante)

- `bootstrap/app.go`: punto central de opciones, rutas, middleware, conexiones de BD, migraciones, comandos y schedule.
- `routes/web.go` (unas 190 rutas) y `routes/api.go` (unas 120): web con Inertia y API v1 de borde (tokens, reloj checador, webhooks, print agents, servidor MCP en `/api/mcp`).
- `handlers/<recurso>/`: handlers por dominio (`agenda`, `clinical`, `expediente`, `hospitalops`, `labops`, `pharmacy`, `billing`, `rrhhops`, `tenantadmin`, `webops`, `security`, `supportaccess`, etc.).
- `legacy/`: **capa de acceso a la BD real `omnia_medical`** (consultas y escrituras por dominio). Aquí vive la mayor parte de la lógica de datos.
- `tenancy/`: middleware `RequireTenant` y `RunInTenant` (transacción con `set_config(..., true)` para las variables RLS).
- `security/`: acceso y permisos, auditoría, bearer, TOTP, rate limit, cabeceras, política de contraseñas, `flex.go` (FlexInt/FlexBool para payloads de Inertia).
- `support/`: modo de soporte (grants y sesiones de soporte con tiempo límite).
- `billing/`: CFDI 4.0, HexaFact, CSD y PDF. `certification/`: importación y evaluación NOM-024/GIIS/DGIS. `clinicalpdf/`: render de PDFs clínicos. `gcal/`: Google Calendar. `legal/`: aceptación de términos y aviso de privacidad.
- `commands/`: comandos de consola y programados (backup, auditoría NOM-024, conciliación de licencias, sincronización gcal, `create_super_admin`).
- `models/`, `policies/`, `jobs/`, `mails/`, `listeners/`, `observability/`.
- `database/migrations/`: migraciones *forward-only* (la última es `2026_12_13_000015_create_support_access_tables.go`).
- `resources/js/pages/`: páginas Inertia por módulo; layout único `layouts/ClinicalLayout.tsx`; permisos del front en `lib/permissions.ts`.
- `docs/`: documentación por fase y bloque (índice en `docs/MIGRACION.md`), `openapi.yaml` y `ops/RELEASE-RUNBOOK.md`.

## Conceptos clave que hay que respetar

1. **Aislamiento por tenant en el motor de BD.** Hay dos conexiones:
   - `legacy_omnia` (rol owner): solo para vistas cross-tenant del Super-Admin, backups e importación de catálogos.
   - `legacy_omnia_rls` (rol `omnia_app`, sin superusuario): todo lo que sea de un tenant pasa por `legacy.WithTenantTx` o `tenancy.RunInTenant`, que fijan `app.current_tenant_id` (y las variables de usuario y soporte) con `SET LOCAL`.
   - Las variables de entorno son `DATABASE_URL`, `DATABASE_RLS_URL` y `LEGACY_OMNIA_*`. Si no hay una URL legacy separada, el sistema funciona en "modo BD unificada".
   - **Nunca** se debe consultar datos de un tenant por la conexión owner.
2. **El expediente clínico y el libro de farmacia son inmutables** (NOM-004): se agregan notas o adendas, no se editan.
3. **Licenciamiento y capacidad:** el plan y los add-ons limitan usuarios, médicos, consultorios, camas y quirófanos de forma uniforme.
4. **Modo soporte (v1.3.0, la última feature, ya mergeada en el PR #1):**
   - La clínica otorga un *grant* (`support_read` o `support_write`) de 4 h, 24 h, 72 h o 7 días, nunca sin fecha de fin.
   - El agente de soporte entra con MFA y un motivo. La sesión expira tras 90 min de inactividad.
   - Hay una lista de acciones prohibidas (*hard deny list*), un banner fijo y un correo de aviso a la clínica.
   - Los datos PHI se enmascaran y hay una compuerta de acceso por paciente (`SupportPatientGate`, tabla `patient_accesses`).
5. **Auditoría:** `security.RecordAudit` se aísla en un savepoint para que un fallo de auditoría no aborte la transacción principal.
6. **La UI y los mensajes están en español**, y las etiquetas de permisos usan lenguaje simple.

## Comandos

```powershell
laravel migrate --seed        # o: go run . migrate --seed
npm.cmd run dev               # server (air) + queue + vite
go test ./...                 # filtrar: go test ./tests/feature -run Support
go vet ./...
npm.cmd run types:check
npm.cmd run check
npm.cmd run build
```

El usuario demo y las credenciales de arranque están en `README.md`.

## Tests

Hay más de 30 archivos de tests de feature en `tests/feature/` (por fase y bloque: RLS, auth/tenancy, expediente inmutable, farmacia, CFDI, NOM-024, Inertia pages, MCP de Google Calendar, beta readiness), más tests unitarios en `security/`, `support/`, `gcal/`, `legal/`, `mails/` y `billing/`. Se usa `tests.New(t)` con fakes de subsistemas (`queuetest`, `mailtest`).

## Estado del repo al crear la rama

- Rama base: `main` (`a931d54`, merge del PR #1 `feat/support-access-v1.3.0`).
- Hay 28 archivos marcados como modificados, pero **solo por finales de línea (LF→CRLF)**: `git diff --ignore-all-space` sale vacío. No son cambios reales. Conviene no mezclarlos en commits de features (o normalizarlos con un `.gitattributes`).
- Archivos grandes que merecen cuidado: `legacy/expediente_advanced.go`, `handlers/webops/admin.go`, `legacy/inventario_recetas.go`, `handlers/expediente/expediente.go` (todos de entre 530 y 670 líneas).
- Hay un `app.exe` en la raíz (binario compilado). Conviene revisar que esté en `.gitignore`.

## Convenciones (de `AGENTS.md`)

- Handlers delgados con verbos CRUD (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). Si una acción no encaja, se crea un sub-recurso.
- Go idiomático y directo, sin repositorios ni wrappers especulativos. Comentarios solo para explicar un *porqué*.
- Se valida con tests HTTP reales, no con scripts sueltos.
- Commits con formato convencional (`feat(scope): ...`) y trabajo organizado por fases.


## Reglas de Desarrollo Permanentes (Preferencias del Usuario)
- **Pruebas y conexión end-to-end obligatoria**: Toda funcionalidad implementada debe incluir pruebas reales (unitarias y/o de integración) y quedar completamente conectada de principio a fin (migración -> acciones de dominio -> handler -> rutas -> UI Inertia -> navegación/enlaces), verificada con `go vet ./...`, `npm.cmd run types:check` y `npm.cmd run build`.
- **Verificación normativa DOF antes de programar**: Confirmar siempre las claves oficiales vigentes (ej. `NOM-007-SSA2-2016` Obstetricia vs `NOM-007-SSA3-2011` Laboratorios Clínicos; `NOM-005-SSA-2026` Planificación Familiar vigente desde 9 dic 2026).
