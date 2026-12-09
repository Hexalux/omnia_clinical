package jobs

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"go.laravel.com/mail"

	"app/integrations"
)

var ErrMessagingChannelNotImplemented = errors.New("dispatch_clinic_message: canal de envío no soportado o no configurado")

// DispatchClinicMessage dispatches outbound clinic messages via real WhatsApp Cloud API or Laravel Mail.
// It fails closed when consent is missing or transport credentials are unconfigured.
type DispatchClinicMessage struct {
	TenantID        int64                        `json:"tenant_id"`
	MessageID       int64                        `json:"message_id"`
	Channel         string                       `json:"channel"` // whatsapp | email
	Recipient       string                       `json:"recipient"`
	Subject         string                       `json:"subject,omitempty"`
	Body            string                       `json:"body"`
	ConsentVerified bool                         `json:"consent_verified"`
	DryRun          bool                         `json:"dry_run"`
	WhatsAppClient  *integrations.WhatsAppClient `json:"-"`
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

	switch ch {
	case "whatsapp":
		wa := j.WhatsAppClient
		if wa == nil {
			wa = integrations.NewWhatsAppClientFromEnv()
		}
		if !wa.Configured() {
			return ErrMessagingChannelNotImplemented
		}
		if !j.ConsentVerified {
			return integrations.ErrConsentRequired
		}
		_, err := wa.SendText(ctx, j.Recipient, j.Body)
		return err
	case "email":
		if !j.ConsentVerified {
			return integrations.ErrConsentRequired
		}
		subject := strings.TrimSpace(j.Subject)
		if subject == "" {
			subject = "Notificación de tu clínica — Omnia Clinical"
		}
		return mail.To(mail.Addr(strings.TrimSpace(j.Recipient))).Queue(ctx, mail.Message{
			Subject: subject,
			Text:    j.Body,
		})
	default:
		return ErrMessagingChannelNotImplemented
	}
}
