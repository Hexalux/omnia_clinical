# Bloque 6 — Panel Super-Admin (`Admin/`) y Comandos Programados (`Console/`)

## Alcance implementado
1. **API de Plataforma Super-Admin (`handlers/api/admin/admin.go`, `legacy/admin.go`)**:
   - Restringida estrictamente a usuarios con rol `superadmin` / `super_admin` (cualquier usuario regular o administrador de clínica recibe `403 Forbidden`).
   - Conectada directamente a las tablas reales de gobierno multi-tenant en `omnia_medical`:
     - `GET /api/v1/admin/overview` (KPIs globales: clínicas totales/activas, planes activos, suscripciones activas, licencias activas/vencidas, respaldos verificados)
     - `GET /api/v1/admin/tenants` (`public.tenants`)
     - `GET /api/v1/admin/planes` (`public.planes`)
     - `GET /api/v1/admin/suscripciones` (`public.suscripciones`)
     - `GET /api/v1/admin/licencias` (`public.licencias`)
     - `GET /api/v1/admin/backups` (`public.platform_backups`)
2. **Comandos de Consola y Scheduler (`commands/`)**:
   - `omnia:reconcile-licenses` (`commands/reconcile_licenses.go`) — modo auditoría por defecto y `--apply` para desactivar licencias vencidas; programado diariamente (`Daily()`).
   - `omnia:backup-status` (`commands/backup_health.go`) — verifica estado de respaldos en `public.platform_backups` y KPIs de salud de plataforma; programado cada hora (`Hourly()`).
   - `dgis:importar-catalogos` (`commands/import_dgis.go`) — importador nativo de los 12 catálogos DGIS/INEGI/SEPOMEX/CIE-10 (`.xlsx` + `.xls` BIFF8).

## Archivos clave
- `legacy/admin.go`
- `handlers/api/admin/admin.go`
- `commands/reconcile_licenses.go`
- `commands/backup_health.go`
- `commands/commands.go` & `commands/schedule.go`
- `tests/feature/block6_admin_commands_test.go`
