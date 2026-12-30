package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addTipoSedeAndPlanLimiteSedes(ctx context.Context) error {
	if err := schema.Alter(ctx, "sucursales", func(table *schema.Blueprint) {
		table.String("tipo_sede").Default("clinica")
	}); err != nil {
		// In case the column already exists in an upgraded database.
		_, _ = db.Exec(ctx, `alter table public.sucursales add column if not exists tipo_sede varchar(24) not null default 'clinica'`)
	}

	if err := schema.Alter(ctx, "planes", func(table *schema.Blueprint) {
		table.Integer("limite_sedes").Nullable()
	}); err != nil {
		_, _ = db.Exec(ctx, `alter table public.planes add column if not exists limite_sedes integer`)
	}

	// Seed Option A commercial limits: separate Sedes/Sucursales vs Consultorios/Salas.
	planLimits := []struct {
		slug         string
		sedes        any
		consultorios any
	}{
		{"consultorio-esencial", 1, 1},
		{"consultorio-integral", 1, 2},
		{"clinica-integral", 2, 6},
		{"hospital-omnia", 5, 15},
		{"corporativo-on-premise", nil, nil},
	}
	for _, p := range planLimits {
		_, _ = db.Exec(ctx,
			`update planes set limite_sedes = ?, limite_consultorios = ? where lower(slug) = ?`,
			p.sedes, p.consultorios, p.slug,
		)
	}
	return nil
}
