package mails

import "go.laravel.com/mail"

type AppointmentReminder24h struct {
	PatientName string
	ClinicName  string
	DateLabel   string
	TimeLabel   string
}

func (m AppointmentReminder24h) Build() mail.Message {
	return mail.Message{
		Subject: "Recordatorio de tu cita el " + m.DateLabel + " en " + m.ClinicName,
		View:    "mails.appointment-reminder-24h",
		Data:    m,
	}
}
