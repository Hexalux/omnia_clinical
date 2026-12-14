package mails

import "go.laravel.com/mail"

type TenantOwnershipTransferred struct {
	ClinicName           string
	RecipientName        string
	IsNewOwner           bool
	PreviousOwnerName    string
	NewOwnerName         string
	NewOwnerEmail        string
	PreviousOwnerNewRole string
	ActorLabel           string
	Reason               string
	OccurredAt           string
	PanelURL             string
}

func (m TenantOwnershipTransferred) Build() mail.Message {
	subject := "Cambio de titularidad registrado en " + m.ClinicName
	if m.IsNewOwner {
		subject = "Ahora eres el titular administrativo de " + m.ClinicName
	}
	return mail.Message{
		Subject: subject,
		View:    "mails.ownership-transferred",
		Data:    m,
	}
}
