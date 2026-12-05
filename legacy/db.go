package legacy

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

// Conn returns a context routed to the named `legacy_omnia` PostgreSQL connection
// (omnia_medical with schemas public, salud, catalogos, security) when configured.
func Conn(ctx context.Context) context.Context {
	cfg := config.From(ctx)
	if _, ok := cfg.Database.Connections["legacy_omnia"]; ok {
		return db.Connection(ctx, "legacy_omnia")
	}
	return ctx
}
