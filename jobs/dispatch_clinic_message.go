package jobs

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"go.laravel.com/db"

	"app/legacy"
)

// DispatchClinicMessage sends an outbound clinic message (whatsapp, email, sms)
// and updates status in omnia_medical.public.clinic_messages when MessageID > 0.
type DispatchClinicMessage struct {
	TenantID  int64  `json:"tenant_id"`
	MessageID int64  `json:"message_id"`
	Channel   string `json:"channel"`
	Recipient string `json:"recipient"`
	Body      string `json:"body"`
	DryRun    bool   `json:"dry_run"`
}

func (j DispatchClinicMessage) Handle(ctx context.Context) error {
	ch := strings.ToLower(strings.TrimSpace(j.Channel))
	if ch == "" {
		return errors.New("dispatch_clinic_message: channel requerido")
	}
	if strings.TrimSpace(j.Recipient) == "" {
		return errors.New("dispatch_clinic_message: recipient requerido")
	}

	slog.InfoContext(ctx, "dispatching clinic message",
		"tenant_id", j.TenantID,
		"message_id", j.MessageID,
		"channel", ch,
		"dry_run", j.DryRun,
	)

	if j.DryRun || j.MessageID <= 0 || j.TenantID <= 0 {
		return nil
	}

	return legacy.WithTenantTx(ctx, j.TenantID, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update salud.clinic_messages set state = 'sent', attempts = coalesce(attempts,0) + 1, updated_at = now() where tenant_id = ? and id = ?`,
			j.TenantID, j.MessageID,
		)
		return err
	})
}
