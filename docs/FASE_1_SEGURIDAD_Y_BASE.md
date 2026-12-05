# Fase 0 y Fase 1 — Cimientos, Seguridad, RLS, TOTP y Shell React/Inertia

## Resumen
Establece la base productiva de `Omnia_Clinical` sobre **Laravel Go (`go.laravel.com v0.2.0`)**, **PostgreSQL 17 con Row Level Security (RLS)** y **React 19 + TypeScript + Inertia v3 + Tailwind CSS v4**.

## Componentes implementados

### 1. Multi-Tenancy y PostgreSQL RLS
- `tenancy/rls.go`: `RunInTenant(ctx, tenantID, userID, fn)` abre una transacción `db.Transaction` y fija `set_config('app.current_tenant_id', ..., true)` y `set_config('app.current_user_id', ..., true)` (`SET LOCAL`), evitando fugas entre peticiones en el pool `pgx/v5`. Rechaza `tenantID <= 0` con `tenancy.ErrInvalidTenant`.
- `tenancy/middleware.go`: `tenancy.RequireTenant{}` valida tenant activo y no deshabilitado (`403` fail-closed), adjunta `tenant_id` a logs estructurados y envuelve el handler en `RunInTenant`.

### 2. Modelos y Migraciones
- `models/tenant.go`: `Tenant` (`id`, `name`, `rfc`, `email`, `phone`, `is_active`, `estado`).
- `models/user.go`: `User` (`tenant_id`, `role`, `totp_secret` con `json:"-"`, `totp_confirmed_at`).
- `models/security.go`: `TenantModule` (licencias por módulo con expiración) y `UserPermission` (permisos granulares).
- Migraciones:
  - `database/migrations/2026_12_04_000001_create_tenants_and_user_tenant_columns.go`
  - `database/migrations/2026_12_04_000002_create_security_totp_licenses_permissions.go`
- Seeder demo: `database/seeders/seeders.go` (`Clínica Omnia Demo`, `admin@omnia.clinical` / `Omnia2026!`).

### 3. Autenticación, TOTP (2FA) y Control de Acceso
- `security/totp.go`: RFC 6238 en biblioteca estándar Go (`crypto/hmac`, `crypto/sha1`, `crypto/subtle`), tolerancia `±30s`, secreto cifrado en BD mediante `go.laravel.com/crypt`.
- `security/access.go`: `HasLicense`, `ActiveLicenses`, `HasPermission`, `UserPermissions`, `RequireLicense{Module}` y `RequirePermission{Permission}`.
- `handlers/sessions/sessions.go`: Login con rate-limiting (`5/min` por correo+IP), redirección automática a `/two-factor-challenge` si TOTP está confirmado, y logout con limpieza de historial Inertia.
- `handlers/twofactor/twofactor.go`: Reto TOTP con rate-limiting.
- `handlers/security/security.go`: Activación, confirmación y desactivación de TOTP bajo `/seguridad`.

### 4. Frontend Shell (React 19 + TypeScript + Inertia v3)
- `resources/js/layouts/ClinicalLayout.tsx`: Sidebar responsivo, contexto de clínica activa + badge RLS, navegación filtrada por licencias/permisos y badge 2FA.
- `resources/js/pages/Auth/Login.tsx` y `resources/js/pages/Auth/TwoFactorChallenge.tsx`.
- `resources/js/pages/Dashboard.tsx` y `resources/js/pages/Security/Index.tsx`.

## Verificación
- `npm.cmd run types:check`
- `npm.cmd run build`
- `go vet ./...`
- `go test -v -count=1 ./...` (9/9 pruebas en verde, incluyendo estrés concurrente de 100 transacciones RLS con rol `omnia_app` `NOBYPASSRLS`).
