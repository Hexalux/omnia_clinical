package commands

import (
	"context"

	"go.laravel.com/console"

	"app/legacy"
)

type BackupStatus struct{}

func (*BackupStatus) Name() string { return "omnia:backup-status" }
func (*BackupStatus) Description() string {
	return "Reporta el estado de respaldos verificados y salud multi-tenant en omnia_medical"
}

func (*BackupStatus) Run(ctx context.Context, c *console.Console) error {
	ov, err := legacy.GetPlatformOverview(ctx)
	if err != nil {
		return err
	}
	backups, err := legacy.ListPlatformBackups(ctx, 5)
	if err != nil {
		return err
	}
	c.Infof("Plataforma Omnia: %d/%d clínicas activas | %d suscripciones activas | %d respaldos verificados",
		ov.TenantsActivos, ov.TenantsTotal, ov.SuscripcionesActivas, ov.BackupsVerificados)
	if len(backups) > 0 {
		b := backups[0]
		c.Infof("Último respaldo registrado: %s (estado=%s)", b.Filename, b.Status)
	} else {
		c.Infof("Sin registros en public.platform_backups")
	}
	return nil
}
