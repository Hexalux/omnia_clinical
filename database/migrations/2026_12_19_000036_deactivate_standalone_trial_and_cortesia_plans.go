package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

func deactivateStandaloneTrialAndCortesiaPlans(ctx context.Context) error {
	targetCtx := ctx
	if cfg := config.From(ctx); cfg != nil {
		if _, ok := cfg.Database.Connections["legacy_omnia"]; ok {
			targetCtx = db.Connection(ctx, "legacy_omnia")
		}
	}
	return DeactivateStandaloneTrialAndCortesiaPlans(targetCtx)
}

// DeactivateStandaloneTrialAndCortesiaPlans hides the standalone trial/courtesy
// plans now that 60-day free trial and courtesy are billing cycles on real plans.
func DeactivateStandaloneTrialAndCortesiaPlans(targetCtx context.Context) error {
	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](targetCtx, `select to_regclass('public.planes')::text as reg`)
	if err != nil {
		return fmt.Errorf("probe public.planes: %w", err)
	}
	if check.Reg == nil || *check.Reg == "" {
		return nil
	}
	_, err = db.Exec(targetCtx,
		`update public.planes
		 set is_active = false, updated_at = now()
		 where slug in ('prueba-gratuita-60', 'cortesia')`,
	)
	return err
}
