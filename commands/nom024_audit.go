package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"

	"go.laravel.com/console"

	"app/certification"
	"app/legacy"
)

type Nom024Audit struct {
	tenantID int64
	asJSON   bool
}

func (*Nom024Audit) Name() string { return "omnia:nom024-audit" }
func (*Nom024Audit) Description() string {
	return "Ejecuta la auditoría de cumplimiento NOM-024-SSA3-2012 (6 pilares + RLS) contra omnia_medical"
}

func (cmd *Nom024Audit) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&cmd.tenantID, "tenant", 1, "ID del tenant a evaluar")
	flags.BoolVar(&cmd.asJSON, "json", false, "Emitir resultado en formato JSON")
}

func (cmd *Nom024Audit) Run(ctx context.Context, c *console.Console) error {
	report := certification.EvaluateNom024(legacy.Conn(ctx), cmd.tenantID)
	if cmd.asJSON {
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		c.Line(string(raw))
		return nil
	}

	c.Infof("Auditoría NOM-024-SSA3-2012 (tenant=%d) | Puntaje: %d/100 (%s)", report.TenantID, report.Score, report.Status)
	for _, p := range report.Pillars {
		state := "PENDIENTE"
		if p.Passed {
			state = "OK"
		}
		c.Line(fmt.Sprintf("  - %-36s %2d/%2d  [%s] %s", p.Title, p.Earned, p.Weight, state, p.Detail))
	}
	return nil
}
