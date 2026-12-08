package jobs

import (
	"context"
	"errors"
	"log/slog"
	"strings"
)

var ErrMessagingChannelNotImplemented = errors.New("dispatch_clinic_message: canal de envío real (WhatsApp/SMTP) aún no implementado; no se marcará como enviado")

// DispatchClinicMessage dispatches outbound clinic messages.
// Real delivery channels are intentionally blocked until Fase 5 so messages are never
// falsely marked as `sent` in `salud.clinic_messages` (Audit C4).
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

	if j.DryRun {
		return nil
	}

	return ErrMessagingChannelNotImplemented
}
