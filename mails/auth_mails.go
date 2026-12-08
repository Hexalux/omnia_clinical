package mails

import (
	"go.laravel.com/mail"
)

// ResetPasswordNotification sends a password reset link in Spanish.
type ResetPasswordNotification struct {
	Name    string
	URL     string
	Minutes int
}

func (m ResetPasswordNotification) Build() mail.Message {
	mins := m.Minutes
	if mins <= 0 {
		mins = 60
	}
	m.Minutes = mins
	return mail.Message{
		Subject: "Restablece tu contraseña — Omnia Clinical",
		View:    "mails.reset-password",
		Data:    m,
	}
}

// TenantAdminInvitation sends a 24-hour account & clinic activation link.
type TenantAdminInvitation struct {
	Name       string
	ClinicName string
	URL        string
	Hours      int
}

func (m TenantAdminInvitation) Build() mail.Message {
	hours := m.Hours
	if hours <= 0 {
		hours = 24
	}
	m.Hours = hours
	return mail.Message{
		Subject: "Activa tu cuenta de clínica — Omnia Clinical",
		View:    "mails.tenant-admin-invitation",
		Data:    m,
	}
}

// PlatformTestMail verifies outbound mail configuration from Super-Admin.
type PlatformTestMail struct {
	RequestedBy string
	Environment string
	SentAt      string
}

func (m PlatformTestMail) Build() mail.Message {
	return mail.Message{
		Subject: "Prueba de correo de plataforma — Omnia Clinical",
		View:    "mails.platform-test",
		Data:    m,
	}
}
