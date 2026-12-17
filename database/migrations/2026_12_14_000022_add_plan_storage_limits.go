package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addPlanStorageLimits(ctx context.Context) error {
	if _, err := db.Exec(ctx, `alter table public.planes add column if not exists limite_storage_mb integer`); err != nil {
		return err
	}

	updates := []string{
		`update public.planes set limite_storage_mb = 2048, updated_at = now() where slug = 'consultorio-esencial' and limite_storage_mb is null`,
		`update public.planes set limite_storage_mb = 5120, updated_at = now() where slug = 'consultorio-integral' and limite_storage_mb is null`,
		`update public.planes set limite_storage_mb = 20480, updated_at = now() where slug = 'clinica' and limite_storage_mb is null`,
		`update public.planes set limite_storage_mb = 102400, updated_at = now() where slug = 'hospital-completo' and limite_storage_mb is null`,
		`update public.planes set limite_storage_mb = null, updated_at = now() where slug = 'corporativo-on-premise'`,
	}
	for _, q := range updates {
		_, _ = db.Exec(ctx, q)
	}
	return nil
}
