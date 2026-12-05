# Fase 3 — Administración, Catálogos, Auditoría y Agenda/Citas

## Resumen
Migra la operación diaria de consultorio y clínica: sucursales, catálogo de servicios con precios exactos en centavos, agenda médica con transiciones de estado y bitácora de auditoría transversal.

## Componentes implementados
- **Migración**: `database/migrations/2026_12_04_000004_create_phase3_operations_agenda_tables.go` (`branches`, `catalog_items`, `appointments`, `audit_logs`).
- **Modelos**: `models/operations.go` (`Branch`, `CatalogItem`, `Appointment`, `AuditLog`).
- **Auditoría transversal**: `security/audit.go` (`security.RecordAudit`) registra actor, tenant, entidad, IP y metadatos JSON dentro de la misma transacción RLS.
- **Handlers**:
  - `handlers/agenda/agenda.go` (`GET /agenda`, `POST /agenda`, `PATCH /agenda/{appointment}`).
  - `handlers/catalogs/catalogs.go` (`GET /catalogos`, `POST /catalogos`).
  - Protegidos en backend por `RequireTenant`, `RequireLicense{"agenda"}` y `RequirePermission{"agenda.read"}`.
- **Frontend React + TypeScript + Inertia v3**:
  - `resources/js/pages/Agenda/Index.tsx`
  - `resources/js/pages/Catalogs/Index.tsx`

## Verificación
- `npm.cmd run types:check` & `npm.cmd run build`
- `go vet ./...` & `go test -v -count=1 ./...` (`TestPhase3AgendaCatalogsAndAuditLogs`)
