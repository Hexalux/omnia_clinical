package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addDoctorProfessionalFieldsToUsers(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("specialty").Nullable()
		table.String("subspecialty").Nullable()
		table.String("cedula_profesional").Nullable()
		table.String("cedula_especialidad").Nullable()
		table.String("universidad").Nullable()
		table.String("photo_url").Nullable()
	}); err != nil {
		_, _ = db.Exec(ctx, `alter table public.users add column if not exists specialty varchar(150)`)
		_, _ = db.Exec(ctx, `alter table public.users add column if not exists subspecialty varchar(150)`)
		_, _ = db.Exec(ctx, `alter table public.users add column if not exists cedula_profesional varchar(64)`)
		_, _ = db.Exec(ctx, `alter table public.users add column if not exists cedula_especialidad varchar(64)`)
		_, _ = db.Exec(ctx, `alter table public.users add column if not exists universidad varchar(180)`)
		_, _ = db.Exec(ctx, `alter table public.users add column if not exists photo_url varchar(255)`)
	}

	if err := schema.Alter(ctx, "medical_directory_profiles", func(table *schema.Blueprint) {
		table.String("subspecialty").Nullable()
	}); err != nil {
		_, _ = db.Exec(ctx, `alter table public.medical_directory_profiles add column if not exists subspecialty varchar(150)`)
	}

	return nil
}
