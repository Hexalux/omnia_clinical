package mails

import "go.laravel.com/mail"

type SupportSessionStarted struct {
	ClinicName   string
	SupportAgent string
	ModeLabel    string
	Reason       string
	ExpiresAt    string
	SecurityURL  string
}

func (m SupportSessionStarted) Build() mail.Message {
	return mail.Message{
		Subject: "Aviso de seguridad: el equipo de soporte inició sesión en " + m.ClinicName,
		View:    "mails.support-session-started",
		Data:    m,
	}
}
