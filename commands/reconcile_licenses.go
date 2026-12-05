package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/legacy"
)

type ReconcileLicenses struct {
	apply bool
}

func (*ReconcileLicenses) Name() string { return "omnia:reconcile-licenses" }
func (*ReconcileLicenses) Description() string {
	return "Audita y opcionalmente desactiva licencias vencidas en omnia_medical.public.licencias"
}

func (cmd *ReconcileLicenses) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.apply, "apply", false, "Aplicar desactivación de licencias vencidas (por defecto modo auditoría solo lectura)")
}

func (cmd *ReconcileLicenses) Run(ctx context.Context, c *console.Console) error {
	ov, err := legacy.GetPlatformOverview(ctx)
	if err != nil {
		return err
	}
	c.Infof("Licencias activas: %d | Licencias vencidas aún activas: %d", ov.LicenciasActivas, ov.LicenciasVencidas)
	if !cmd.apply || ov.LicenciasVencidas == 0 {
		return nil
	}
	res, err := db.Exec(legacy.Conn(ctx),
		`update public.licencias set is_active = false, updated_at = now() where is_active = true and fecha_fin is not null and fecha_fin < current_date`,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	c.Infof("Licencias vencidas desactivadas: %d", affected)
	return nil
}
