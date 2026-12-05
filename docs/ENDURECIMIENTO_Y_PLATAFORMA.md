# Endurecimiento y Plataforma — RLS Estricto, Caché LRU, Observabilidad y Paridad Total de Consola/Jobs

## 1. RLS estricto sobre `omnia_medical` (`omnia_app` + `WithTenantTx`)
- Se separaron dos conexiones nombradas en [bootstrap/app.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/bootstrap/app.go):
  - `legacy_omnia` (rol propietario `omnia`): exclusivamente para Super-Admin cross-tenant, respaldos e importación de catálogos oficiales.
  - `legacy_omnia_rls` (rol restringido `omnia_app`, `NOSUPERUSER NOBYPASSRLS`): usada por **todas** las consultas clínicas, de farmacia/POS, finanzas/RRHH y facturación en [legacy/db.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/legacy/db.go).
- `legacy.WithTenantTx` y `legacy.SelectInTenant` abren transacción en `omnia_app`, fijan `SET LOCAL app.tenant_bypass = 'off'` y `SET LOCAL app.current_tenant_id = '<id>'`, logrando aislamiento multi-tenant garantizado por el motor de PostgreSQL 17.

## 2. Caché LRU/TTL en memoria para catálogos oficiales
- Implementado en [cache/memcache.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/cache/memcache.go) (`CatalogCache`, 2,048 entradas, TTL 15 min, contadores atómicos `hits`/`misses`).
- Integrado en `GET /api/v1/catalogos/dgis/{catalogo}` y `GET /api/v1/catalogos/sat/{catalogo}` con cabecera `X-Cache: HIT|MISS`.

## 3. Observabilidad nativa ligera
- Middleware global [observability/metrics.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/observability/metrics.go) que inyecta `X-Request-Id` y mide solicitudes, errores 5xx y latencia acumulada.
- Endpoints en [handlers/api/health/health.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/handlers/api/health/health.go):
  - `GET /api/healthz` (liveness)
  - `GET /api/readyz` (readiness verificando `default`, `legacy_omnia` y rol `omnia_app` en `legacy_omnia_rls`)
  - `GET /api/metrics` (formato Prometheus: HTTP, caché de catálogos, goroutines y heap Go)

## 4. Paridad 100% de Jobs y Comandos CLI (`Console/`)
- **Jobs** ([jobs/jobs.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/jobs/jobs.go)): `DispatchClinicMessage` y `RunPlatformBackup`.
- **Comandos** ([commands/commands.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/commands/commands.go) y [commands/schedule.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/commands/schedule.go)):
  - `dgis:importar-catalogos`
  - `omnia:nom024-audit` (`--json`)
  - `omnia:create-super-admin`
  - `omnia:backup` (`--execute`, dry-run por defecto)
  - `omnia:backup-status`
  - `omnia:reconcile-licenses` (`--apply`)
  - `omnia:recalculate-subscriptions` (`--apply`)
  - `omnia:purge-expired-tenants` (`--apply`)
  - `omnia:reconcile-payment` (`--payment-id`)
  - `omnia:dispatch-messages` (`--dry-run`)
  - `omnia:version`
