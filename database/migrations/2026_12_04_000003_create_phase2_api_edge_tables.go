package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhase2ApiEdgeTables(ctx context.Context) error {
	if err := schema.Create(ctx, "personal_access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token_hash").Unique()
		table.Text("scopes_json")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "attendance_devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("uuid")
		table.String("name")
		table.String("channel")
		table.String("firmware_version").Nullable()
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "uuid")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "attendance_punches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("employee_id")
		table.String("channel")
		table.String("event_type")
		table.String("operation_id")
		table.Timestamp("occurred_at")
		table.String("device_uuid").Nullable()
		table.String("punch_hash")
		table.Text("metadata_json").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "operation_id")
		table.Index("tenant_id", "employee_id", "occurred_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "clinic_connections", func(table *schema.Blueprint) {
		table.ID()
		table.String("uuid").Unique()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("provider")
		table.Text("credentials_encrypted")
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("tenant_id", "provider")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "webhook_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("connection_uuid")
		table.String("provider")
		table.Text("payload_json")
		table.Timestamp("received_at")
		table.Timestamps()

		table.Index("tenant_id", "provider", "received_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "print_agents", func(table *schema.Blueprint) {
		table.ID()
		table.String("uuid").Unique()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token_hash")
		table.Text("capabilities_json").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamps()

		table.Index("tenant_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "print_jobs", func(table *schema.Blueprint) {
		table.ID()
		table.String("uuid").Unique()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("agent_uuid").Nullable()
		table.String("state").Default("pending")
		table.String("lease_token").Nullable()
		table.Text("payload_json")
		table.Integer("remote_id").Nullable()
		table.String("confirmation").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "state")
	})
}
