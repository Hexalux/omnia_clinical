package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createWhatsAppConnectionsAndInbox(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.tenant_whatsapp_connections (
			id bigserial primary key,
			tenant_id bigint not null unique references public.tenants(id) on delete cascade,
			waba_id varchar(64),
			phone_number_id varchar(64),
			display_phone_number varchar(40),
			display_name varchar(150),
			access_token_enc text,
			connection_mode varchar(24) not null default 'cloud_api',
			automation_mode varchar(24) not null default 'manual',
			status varchar(24) not null default 'not_configured',
			last_webhook_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index if not exists idx_twc_phone_number_id on public.tenant_whatsapp_connections (phone_number_id)`,
		`create index if not exists idx_twc_waba_id on public.tenant_whatsapp_connections (waba_id)`,

		`create table if not exists public.whatsapp_conversations (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			contact_phone varchar(40) not null,
			contact_name varchar(150),
			status varchar(20) not null default 'open',
			last_message_preview text,
			last_message_at timestamptz,
			last_inbound_at timestamptz,
			unread_count integer not null default 0,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (tenant_id, contact_phone)
		)`,
		`create index if not exists idx_wa_conv_tenant_last on public.whatsapp_conversations (tenant_id, last_message_at desc)`,

		`create table if not exists public.whatsapp_messages (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			conversation_id bigint not null references public.whatsapp_conversations(id) on delete cascade,
			direction varchar(12) not null,
			body text not null,
			meta_message_id varchar(120),
			delivery_status varchar(24),
			sender_type varchar(20) not null default 'staff',
			created_at timestamptz not null default now()
		)`,
		`create index if not exists idx_wa_msg_conv_created on public.whatsapp_messages (conversation_id, created_at asc)`,
		`create index if not exists idx_wa_msg_meta_id on public.whatsapp_messages (meta_message_id)`,

		`do $$
		declare t text; r record;
		begin
			foreach t in array array['tenant_whatsapp_connections', 'whatsapp_conversations', 'whatsapp_messages'] loop
				execute format('alter table public.%I enable row level security', t);
				execute format('drop policy if exists %I on public.%I', t || '_tenant_isolation', t);
				execute format(
					'create policy %I on public.%I for all using (coalesce(current_setting(''app.tenant_bypass'', true), '''') = ''on'' or tenant_id = nullif(current_setting(''app.current_tenant_id'', true), '''')::bigint) with check (coalesce(current_setting(''app.tenant_bypass'', true), '''') = ''on'' or tenant_id = nullif(current_setting(''app.current_tenant_id'', true), '''')::bigint)',
					t || '_tenant_isolation', t
				);
				for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
					execute format('grant select, insert, update, delete on table public.%I to %I', t, r.rolname);
					execute format('grant usage, select on sequence public.%I_id_seq to %I', t, r.rolname);
				end loop;
			end loop;
		end $$;`,
	}

	for _, q := range stmts {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
