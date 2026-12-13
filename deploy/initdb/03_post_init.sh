#!/usr/bin/env bash
set -euo pipefail

APP_USER="${POSTGRES_APP_USER:-omnia_app}"

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
-- 1. Columnas adicionales requeridas por Omnia Clinical (Laravel Go) sobre public.users
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS role VARCHAR(50) NOT NULL DEFAULT 'medico';
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS totp_secret TEXT;
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS totp_confirmed_at TIMESTAMPTZ;
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS password_change_required BOOLEAN NOT NULL DEFAULT FALSE;

-- 2. Tablas de soporte de Omnia Clinical Go (si no existen)
CREATE TABLE IF NOT EXISTS public.migrations (
    id BIGSERIAL PRIMARY KEY,
    migration VARCHAR(255) NOT NULL,
    batch INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS public.tenant_modules (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES public.tenants(id) ON DELETE CASCADE,
    module_key VARCHAR(64) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (tenant_id, module_key)
);

CREATE TABLE IF NOT EXISTS public.user_permissions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    permission VARCHAR(120) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (user_id, permission)
);

CREATE TABLE IF NOT EXISTS public.api_tokens (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES public.tenants(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    token_hash VARCHAR(128) NOT NULL UNIQUE,
    scopes TEXT NOT NULL DEFAULT '[]',
    last_used_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.audit_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT,
    user_id BIGINT,
    action VARCHAR(120) NOT NULL,
    resource VARCHAR(120),
    resource_id BIGINT,
    entity_type VARCHAR(120),
    entity_id VARCHAR(120),
    metadata_json TEXT,
    ip_address VARCHAR(64),
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.print_agents (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES public.tenants(id) ON DELETE CASCADE,
    agent_uuid VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    secret_hash VARCHAR(128) NOT NULL,
    last_seen_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.print_jobs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES public.tenants(id) ON DELETE CASCADE,
    agent_id BIGINT REFERENCES public.print_agents(id) ON DELETE SET NULL,
    document_type VARCHAR(60) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.attendance_punches (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES public.tenants(id) ON DELETE CASCADE,
    user_id BIGINT REFERENCES public.users(id) ON DELETE SET NULL,
    device_id VARCHAR(120),
    punch_type VARCHAR(32) NOT NULL,
    punched_at TIMESTAMPTZ NOT NULL,
    idempotency_key VARCHAR(128) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.tenant_activation_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    token_hash VARCHAR(128) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Marcar migraciones base como aplicadas para que 'migrate --force' sea idempotente
INSERT INTO public.migrations (migration, batch)
SELECT m, 1 FROM (VALUES
    ('0001_01_01_000000_create_users_table'),
    ('0001_01_01_000001_create_cache_table'),
    ('0001_01_01_000002_create_jobs_table'),
    ('2026_12_04_000001_create_tenants_and_user_tenant_columns'),
    ('2026_12_04_000002_create_security_totp_licenses_permissions'),
    ('2026_12_04_000003_create_phase2_api_edge_tables'),
    ('2026_12_04_000004_create_phase3_operations_agenda_tables'),
    ('2026_12_04_000005_create_phase4_clinical_hospital_tables'),
    ('2026_12_04_000006_create_phase5_pharmacy_pos_rrhh_tables'),
    ('2026_12_04_000007_create_phase6_cfdi_billing_tables'),
    ('2026_12_08_000008_create_phase3_auth_columns_and_activations')
) AS t(m)
WHERE NOT EXISTS (SELECT 1 FROM public.migrations pm WHERE pm.migration = t.m);

-- 3. Columnas de tiempo que Laravel Go espera como timestamptz (el esquema PHP las trae como integer)
ALTER TABLE public.sessions    ALTER COLUMN last_activity TYPE timestamptz USING to_timestamp(last_activity);
ALTER TABLE public.cache       ALTER COLUMN expiration    TYPE timestamptz USING to_timestamp(expiration);
ALTER TABLE public.cache_locks ALTER COLUMN expiration    TYPE timestamptz USING to_timestamp(expiration);
ALTER TABLE public.jobs        ALTER COLUMN reserved_at   TYPE timestamptz USING to_timestamp(reserved_at),
                               ALTER COLUMN available_at  TYPE timestamptz USING to_timestamp(available_at),
                               ALTER COLUMN created_at    TYPE timestamptz USING to_timestamp(created_at);
ALTER TABLE public.job_batches ALTER COLUMN cancelled_at  TYPE timestamptz USING to_timestamp(cancelled_at),
                               ALTER COLUMN created_at    TYPE timestamptz USING to_timestamp(created_at),
                               ALTER COLUMN finished_at   TYPE timestamptz USING to_timestamp(finished_at);
ALTER TABLE public.failed_jobs ALTER COLUMN failed_at     TYPE timestamptz;

-- 4. Permisos estrictos para el rol RLS no-superuser (${APP_USER})
GRANT USAGE ON SCHEMA public, salud, catalogos, security TO ${APP_USER};
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public, salud, catalogos, security TO ${APP_USER};
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public, salud, catalogos, security TO ${APP_USER};
ALTER DEFAULT PRIVILEGES IN SCHEMA public, salud, catalogos, security GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ${APP_USER};
ALTER DEFAULT PRIVILEGES IN SCHEMA public, salud, catalogos, security GRANT USAGE, SELECT ON SEQUENCES TO ${APP_USER};
EOSQL
