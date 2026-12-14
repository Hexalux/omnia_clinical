package mails

import "go.laravel.com/mail"

type DemoRequestMail struct {
	Name        string
	ClinicName  string
	Email       string
	Phone       string
	Plan        string
	Notes       string
	SubmittedAt string
}

func (m DemoRequestMail) Build() mail.Message {
	return mail.Message{
		Subject: "Nueva solicitud de demo — " + m.ClinicName + " (Omnia Clinical)",
		View:    "mails.demo-request",
		Data:    m,
	}
}
