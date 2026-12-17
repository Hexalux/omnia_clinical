package mails

import (
	"context"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/mail"
	"go.laravel.com/mail/resend"
	"go.laravel.com/mail/ses"
)

// PanelSMTPActive reports whether the Super-Admin SMTP panel has an active server saved in the
// database. When it does, every mailer sends through it, whatever MAIL_MAILER says in .env.
func PanelSMTPActive(cfg SMTPConfig) bool {
	return cfg.Source == "database" && cfg.IsActive && strings.TrimSpace(cfg.Host) != ""
}

// PanelFirstTransport replaces a built-in mailer (resend, ses) so the SMTP server saved in the
// Super-Admin panel takes priority when it is active. Without an active panel server, it sends
// through the built-in provider exactly as before.
type PanelFirstTransport struct {
	// Provider names the built-in mailer this transport stands in for: "resend" or "ses".
	Provider string
}

func (t PanelFirstTransport) Send(ctx context.Context, email *mail.Email) error {
	if PanelSMTPActive(LoadSMTPConfig(ctx)) {
		return DynamicSMTPTransport{}.Send(ctx, email)
	}
	cfg := config.From(ctx).Mail
	switch t.Provider {
	case "ses":
		return ses.New(cfg.SES).Send(ctx, email)
	default:
		return (&resend.Transport{Key: cfg.Resend.Key}).Send(ctx, email)
	}
}

// EffectiveMailer describes where outgoing mail actually goes, for the Super-Admin diagnostics.
func EffectiveMailer(ctx context.Context) string {
	mailer := config.From(ctx).Mail.Mailer
	smtpCfg := LoadSMTPConfig(ctx)
	switch mailer {
	case "smtp":
		if strings.TrimSpace(smtpCfg.Host) == "" {
			return "SMTP sin servidor configurado"
		}
		if smtpCfg.Source == "database" {
			return "Panel SMTP (" + smtpCfg.Host + ")"
		}
		return "SMTP de .env (" + smtpCfg.Host + ")"
	case "resend", "ses":
		if PanelSMTPActive(smtpCfg) {
			return "Panel SMTP (" + smtpCfg.Host + ")"
		}
		if mailer == "resend" {
			return "Resend"
		}
		return "Amazon SES"
	case "log":
		return "Solo registro (log): no se envían correos"
	}
	return mailer
}
