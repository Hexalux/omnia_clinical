package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSecurityTotpLicensesPermissions(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("totp_secret").Nullable()
		table.Timestamp("totp_confirmed_at").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "tenant_modules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("module_key")
		table.Boolean("enabled").Default(true)
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "module_key")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "user_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("permission")
		table.Timestamps()

		table.Unique("user_id", "permission")
	})
}
