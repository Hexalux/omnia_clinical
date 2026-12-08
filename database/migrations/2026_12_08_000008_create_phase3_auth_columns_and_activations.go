package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhase3AuthColumnsAndActivations(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("password_change_required").Default(false)
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "tenant_activation_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("email")
		table.String("token_hash").Unique()
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.Timestamps()
		table.Index("email")
	})
}
