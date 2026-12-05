package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTenantsAndUserTenantColumns(ctx context.Context) error {
	if err := schema.Create(ctx, "tenants", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("rfc").Nullable()
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.Boolean("is_active").Default(true)
		table.String("estado").Default("activo")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("tenant_id").Nullable().Constrained().NullOnDelete()
		table.String("role").Default("medico")
		table.Index("tenant_id")
	})
}
