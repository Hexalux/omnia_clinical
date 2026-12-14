package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/actions"
)

type TransferOwnership struct {
	tenantID          int64
	toEmail           string
	toUserID          int64
	prevRole          string
	reason            string
	updateTenantEmail bool
}

func (*TransferOwnership) Name() string { return "omnia:transfer-ownership" }
func (*TransferOwnership) Description() string {
	return "Transfiere la titularidad administrativa (Tenant Admin) de una clínica por CLI (recuperación On-Premise)"
}

func (cmd *TransferOwnership) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&cmd.tenantID, "tenant", 0, "ID de la clínica (tenant_id)")
	flags.StringVar(&cmd.toEmail, "to", "", "Correo electrónico del usuario que recibirá la titularidad")
	flags.Int64Var(&cmd.toUserID, "to-id", 0, "ID del usuario que recibirá la titularidad (alternativa a --to)")
	flags.StringVar(&cmd.prevRole, "prev-role", "medico", "Rol destino del titular anterior: medico | admin | tenant_admin | enfermeria | recepcion | suspendido")
	flags.StringVar(&cmd.reason, "reason", "", "Motivo del traspaso de titularidad (mínimo 10 caracteres)")
	flags.BoolVar(&cmd.updateTenantEmail, "update-tenant-email", false, "Actualizar también el correo de contacto de la clínica al del nuevo titular")
}

func (cmd *TransferOwnership) Run(ctx context.Context, c *console.Console) error {
	if cmd.tenantID <= 0 {
		return fmt.Errorf("indica --tenant=<id>")
	}
	targetID := cmd.toUserID
	if targetID <= 0 {
		email := strings.ToLower(strings.TrimSpace(cmd.toEmail))
		if email == "" {
			return fmt.Errorf("indica --to=<correo> o --to-id=<id>")
		}
		type idRow struct {
			ID int64 `db:"id"`
		}
		row, err := db.SelectOne[idRow](ctx,
			`select id from public.users where tenant_id = ? and lower(email) = ? limit 1`,
			cmd.tenantID, email,
		)
		if err != nil {
			return fmt.Errorf("no se encontró un usuario con correo %q en el tenant %d", email, cmd.tenantID)
		}
		targetID = row.ID
	}

	res, err := actions.TransferOwnership(ctx, actions.TransferOwnershipInput{
		TenantID:             cmd.tenantID,
		ToUserID:             targetID,
		ActorType:            "cli_recovery",
		ActorLabel:           "Consola del servidor (omnia:transfer-ownership)",
		PreviousOwnerNewRole: cmd.prevRole,
		UpdateTenantEmail:    cmd.updateTenantEmail,
		Reason:               cmd.reason,
	})
	if err != nil {
		return err
	}

	c.Successf(
		"Titularidad transferida en %s (tenant=%d): %s -> %s <%s> (titular anterior ahora: %s, registro=%d)",
		res.TenantName, res.TenantID, res.FromUserName, res.ToUserName, res.ToUserEmail, res.PreviousOwnerNewRole, res.TransferID,
	)
	return nil
}
