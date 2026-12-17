package actions

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/integrations"
	"app/security"
)

const (
	WhatsAppConsentVersion  = "wa-optin-v1"
	DefaultTplAppointmentOK = "omnia_cita_confirmacion"
	DefaultTplReminder24h   = "omnia_cita_recordatorio_24h"
	DefaultTplPrescription  = "omnia_receta_electronica"
	DefaultTplLabResult     = "omnia_resultado_estudio"
)

var allowedOptInChannels = map[string]bool{
	"web_checkbox":               true,
	"reception_qr_inbound":       true,
	"reception_tablet_signature": true,
	"reception_staff_logged":     true,
}

type WhatsAppConsentRecord struct {
	ID                 int64      `json:"id" db:"id"`
	TenantID           int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID         *int64     `json:"paciente_id" db:"paciente_id"`
	PatientName        *string    `json:"patient_name" db:"patient_name"`
	PhoneE164          string     `json:"phone_e164" db:"phone_e164"`
	Scope              string     `json:"scope" db:"scope"`
	Channel            string     `json:"channel" db:"channel"`
	ConsentTextVersion string     `json:"consent_text_version" db:"consent_text_version"`
	AcceptedAt         time.Time  `json:"accepted_at" db:"accepted_at"`
	IPAddress          *string    `json:"ip_address" db:"ip_address"`
	CapturedByUserID   *int64     `json:"captured_by_user_id" db:"captured_by_user_id"`
	EvidenceRef        *string    `json:"evidence_ref" db:"evidence_ref"`
	RevokedAt          *time.Time `json:"revoked_at" db:"revoked_at"`
	RevokedReason      *string    `json:"revoked_reason" db:"revoked_reason"`
}

type WhatsAppMessageLog struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID   *int64    `json:"paciente_id" db:"paciente_id"`
	CitaID       *int64    `json:"cita_id" db:"cita_id"`
	Direction    string    `json:"direction" db:"direction"`
	TemplateName *string   `json:"template_name" db:"template_name"`
	PhoneE164    string    `json:"phone_e164" db:"phone_e164"`
	WAMessageID  *string   `json:"wa_message_id" db:"wa_message_id"`
	Status       string    `json:"status" db:"status"`
	ErrorMessage *string   `json:"error_message" db:"error_message"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type RecordWhatsAppOptInInput struct {
	TenantID         int64
	PacienteID       *int64
	PatientName      string
	Phone            string
	Scope            string
	Channel          string
	IPAddress        string
	CapturedByUserID *int64
	EvidenceRef      string
}

type AppointmentWhatsAppInput struct {
	TenantID    int64
	CitaID      int64
	PacienteID  *int64
	PatientName string
	Phone       string
	ClinicName  string
	DateLabel   string
	TimeLabel   string
	Location    string
}

type DocumentWhatsAppInput struct {
	TenantID         int64
	PacienteID       *int64
	Phone            string
	PatientName      string
	ClinicName       string
	TemplateName     string
	DocumentURL      string
	DocumentFilename string
	ExtraParams      []string
}

type InboundWhatsAppEvent struct {
	TenantID    int64
	FromPhone   string
	ProfileName string
	MessageID   string
	TextBody    string
}

func RecordWhatsAppOptIn(ctx context.Context, in RecordWhatsAppOptInInput) (WhatsAppConsentRecord, error) {
	if in.TenantID <= 0 {
		return WhatsAppConsentRecord{}, errors.New("tenant_id es obligatorio")
	}
	phone := integrations.NormalizePhoneE164(in.Phone, "52")
	if len(phone) < 10 {
		return WhatsAppConsentRecord{}, errors.New("número de WhatsApp inválido (mínimo 10 dígitos)")
	}
	channel := strings.ToLower(strings.TrimSpace(in.Channel))
	if !allowedOptInChannels[channel] {
		channel = "web_checkbox"
	}
	scope := strings.TrimSpace(in.Scope)
	if scope == "" {
		scope = "appointments,prescriptions,lab_results"
	}

	now := time.Now().UTC()
	rec, err := db.SelectOne[WhatsAppConsentRecord](ctx,
		`insert into public.patient_whatsapp_consents
		 (tenant_id, paciente_id, patient_name, phone_e164, scope, channel, consent_text_version,
		  accepted_at, ip_address, captured_by_user_id, evidence_ref, revoked_at, revoked_reason, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, null, null, ?, ?)
		 on conflict (tenant_id, phone_e164)
		 do update set
		   paciente_id = coalesce(excluded.paciente_id, public.patient_whatsapp_consents.paciente_id),
		   patient_name = coalesce(nullif(excluded.patient_name, ''), public.patient_whatsapp_consents.patient_name),
		   scope = excluded.scope,
		   channel = excluded.channel,
		   consent_text_version = excluded.consent_text_version,
		   accepted_at = excluded.accepted_at,
		   ip_address = coalesce(excluded.ip_address, public.patient_whatsapp_consents.ip_address),
		   captured_by_user_id = coalesce(excluded.captured_by_user_id, public.patient_whatsapp_consents.captured_by_user_id),
		   evidence_ref = coalesce(excluded.evidence_ref, public.patient_whatsapp_consents.evidence_ref),
		   revoked_at = null,
		   revoked_reason = null,
		   updated_at = excluded.updated_at
		 returning id, tenant_id, paciente_id, patient_name, phone_e164, scope, channel,
		           consent_text_version, accepted_at, ip_address, captured_by_user_id,
		           evidence_ref, revoked_at, revoked_reason`,
		in.TenantID, in.PacienteID, nullIfEmpty(in.PatientName), phone, scope, channel, WhatsAppConsentVersion,
		now, nullIfEmpty(in.IPAddress), in.CapturedByUserID, nullIfEmpty(in.EvidenceRef), now, now,
	)
	if err != nil {
		return WhatsAppConsentRecord{}, err
	}

	_ = security.RecordAudit(ctx, "whatsapp.opt_in_recorded", "public.patient_whatsapp_consents", rec.ID, map[string]any{
		"tenant_id": in.TenantID,
		"phone":     phone,
		"channel":   channel,
		"evidence":  in.EvidenceRef,
	})
	return rec, nil
}

func RevokeWhatsAppOptIn(ctx context.Context, tenantID int64, rawPhone, reason string) error {
	phone := integrations.NormalizePhoneE164(rawPhone, "52")
	if phone == "" {
		return nil
	}
	if strings.TrimSpace(reason) == "" {
		reason = "solicitud_paciente_baja"
	}
	now := time.Now().UTC()
	if tenantID > 0 {
		_, err := db.Exec(ctx,
			`update public.patient_whatsapp_consents
			 set revoked_at = ?, revoked_reason = ?, updated_at = ?
			 where tenant_id = ? and phone_e164 = ? and revoked_at is null`,
			now, reason, now, tenantID, phone,
		)
		return err
	}
	_, err := db.Exec(ctx,
		`update public.patient_whatsapp_consents
		 set revoked_at = ?, revoked_reason = ?, updated_at = ?
		 where phone_e164 = ? and revoked_at is null`,
		now, reason, now, phone,
	)
	return err
}

func HasActiveWhatsAppOptIn(ctx context.Context, tenantID int64, rawPhone string) (bool, error) {
	return HasActiveWhatsAppOptInForScope(ctx, tenantID, rawPhone, "")
}

func HasActiveWhatsAppOptInForScope(ctx context.Context, tenantID int64, rawPhone, requiredScope string) (bool, error) {
	phone := integrations.NormalizePhoneE164(rawPhone, "52")
	if tenantID <= 0 || phone == "" {
		return false, nil
	}
	type scopeRow struct {
		Scope string `db:"scope"`
	}
	r, err := db.SelectOne[scopeRow](ctx,
		`select scope
		 from public.patient_whatsapp_consents
		 where tenant_id = ? and phone_e164 = ? and revoked_at is null`,
		tenantID, phone,
	)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	req := strings.ToLower(strings.TrimSpace(requiredScope))
	if req == "" {
		return true, nil
	}
	for _, part := range strings.Split(r.Scope, ",") {
		if strings.ToLower(strings.TrimSpace(part)) == req {
			return true, nil
		}
	}
	return false, nil
}

func SendAppointmentConfirmation(ctx context.Context, client *integrations.WhatsAppClient, in AppointmentWhatsAppInput) (integrations.WhatsAppSendResult, error) {
	tpl := envOrDefault("WHATSAPP_TPL_APPOINTMENT_CONFIRM", DefaultTplAppointmentOK)
	params := []string{
		fallbackText(in.PatientName, "Paciente"),
		fallbackText(in.ClinicName, "Omnia Clinical"),
		in.DateLabel,
		in.TimeLabel,
		fallbackText(in.Location, in.ClinicName),
	}
	return sendConsentedTemplate(ctx, client, in.TenantID, in.PacienteID, &in.CitaID, in.Phone, tpl, "appointments", params, "", "")
}

func SendAppointmentReminder24h(ctx context.Context, client *integrations.WhatsAppClient, in AppointmentWhatsAppInput) (integrations.WhatsAppSendResult, error) {
	tpl := envOrDefault("WHATSAPP_TPL_APPOINTMENT_REMINDER", DefaultTplReminder24h)
	params := []string{
		fallbackText(in.PatientName, "Paciente"),
		in.DateLabel,
		in.TimeLabel,
		fallbackText(in.ClinicName, "Omnia Clinical"),
	}
	return sendConsentedTemplate(ctx, client, in.TenantID, in.PacienteID, &in.CitaID, in.Phone, tpl, "appointments", params, "", "")
}

func SendDocumentWhatsApp(ctx context.Context, client *integrations.WhatsAppClient, in DocumentWhatsAppInput) (integrations.WhatsAppSendResult, error) {
	tpl := strings.TrimSpace(in.TemplateName)
	scope := "prescriptions"
	if tpl == "" {
		tpl = envOrDefault("WHATSAPP_TPL_PRESCRIPTION", DefaultTplPrescription)
	} else if strings.Contains(strings.ToLower(tpl), "lab") || strings.Contains(strings.ToLower(tpl), "estudio") {
		scope = "lab_results"
	}
	params := append([]string{
		fallbackText(in.PatientName, "Paciente"),
		fallbackText(in.ClinicName, "Omnia Clinical"),
	}, in.ExtraParams...)
	return sendConsentedTemplate(ctx, client, in.TenantID, in.PacienteID, nil, in.Phone, tpl, scope, params, in.DocumentURL, in.DocumentFilename)
}

func sendConsentedTemplate(
	ctx context.Context,
	client *integrations.WhatsAppClient,
	tenantID int64,
	pacienteID *int64,
	citaID *int64,
	rawPhone, templateName, requiredScope string,
	bodyParams []string,
	docURL, docFilename string,
) (integrations.WhatsAppSendResult, error) {
	phone := integrations.NormalizePhoneE164(rawPhone, "52")
	ok, err := HasActiveWhatsAppOptInForScope(ctx, tenantID, phone, requiredScope)
	if err != nil {
		return integrations.WhatsAppSendResult{}, err
	}
	if !ok {
		return integrations.WhatsAppSendResult{}, integrations.ErrConsentRequired
	}
	if client == nil {
		client = integrations.NewWhatsAppClientFromEnv()
	}

	req := integrations.WhatsAppTemplateRequest{
		To:               phone,
		TemplateName:     templateName,
		LanguageCode:     envOrDefault("WHATSAPP_TEMPLATE_LANG", "es_MX"),
		BodyParams:       bodyParams,
		DocumentURL:      docURL,
		DocumentFilename: docFilename,
	}
	payloadRaw, _ := json.Marshal(req)

	res, sendErr := client.SendTemplate(ctx, req)
	status := "sent"
	var errMsg *string
	var waID *string
	if sendErr != nil {
		status = "failed"
		s := sendErr.Error()
		errMsg = &s
	} else if res.MessageID != "" {
		id := res.MessageID
		waID = &id
	}

	now := time.Now().UTC()
	_, _ = db.Exec(ctx,
		`insert into public.whatsapp_message_logs
		 (tenant_id, paciente_id, cita_id, direction, template_name, phone_e164, wa_message_id, status, payload_json, error_message, created_at, updated_at)
		 values (?, ?, ?, 'outbound', ?, ?, ?, ?, ?, ?, ?, ?)`,
		tenantID, pacienteID, citaID, templateName, phone, waID, status, string(payloadRaw), errMsg, now, now,
	)

	return res, sendErr
}

// HandleInboundWhatsAppMessage processes inbound messages from Meta webhooks:
// - Deduplicates MessageID per tenant so replays cannot undo a later BAJA.
// - "BAJA"/"STOP"/"CANCELAR MENSAJES": revokes opt-in immediately.
// - Explicit opt-in phrase (e.g. Reception QR pre-filled text): records reception_qr_inbound opt-in.
// - Explicit affirmative "CONFIRMAR"/"SI": confirms the patient's next upcoming appointment.
func HandleInboundWhatsAppMessage(ctx context.Context, ev InboundWhatsAppEvent) (string, error) {
	phone := integrations.NormalizePhoneE164(ev.FromPhone, "52")
	if phone == "" {
		return "ignored", nil
	}
	if ev.TenantID <= 0 {
		return "tenant_unresolved", errors.New("no se pudo resolver el tenant para el mensaje entrante de WhatsApp")
	}
	bodyUpper := strings.ToUpper(strings.TrimSpace(ev.TextBody))
	msgID := strings.TrimSpace(ev.MessageID)
	now := time.Now().UTC()

	if msgID != "" {
		type dupRow struct {
			C int `db:"c"`
		}
		if dup, derr := db.SelectOne[dupRow](ctx,
			`select count(*)::int as c from public.whatsapp_message_logs
			 where tenant_id = ? and direction = 'inbound' and wa_message_id = ?`,
			ev.TenantID, msgID,
		); derr == nil && dup.C > 0 {
			return "duplicate_ignored", nil
		}
	}

	raw, _ := json.Marshal(ev)
	if _, err := db.Exec(ctx,
		`insert into public.whatsapp_message_logs
		 (tenant_id, direction, phone_e164, wa_message_id, status, payload_json, created_at, updated_at)
		 values (?, 'inbound', ?, ?, 'received', ?, ?, ?)`,
		ev.TenantID, phone, nullIfEmpty(msgID), string(raw), now, now,
	); err != nil {
		return "log_failed", err
	}

	if bodyUpper == "BAJA" || bodyUpper == "STOP" || bodyUpper == "CANCELAR MENSAJES" || bodyUpper == "NO MAS MENSAJES" {
		if err := RevokeWhatsAppOptIn(ctx, ev.TenantID, phone, "paciente_respondio_baja"); err != nil {
			return "revoke_failed", err
		}
		return "revoked", nil
	}

	isExplicitOptIn := strings.Contains(bodyUpper, "RECIBIR LA CONFIRMACI") ||
		strings.Contains(bodyUpper, "CONFIRMACIÓN DE MI CITA") ||
		strings.Contains(bodyUpper, "CONFIRMACION DE MI CITA") ||
		strings.Contains(bodyUpper, "AUTORIZO") ||
		strings.Contains(bodyUpper, "ACEPTO") ||
		strings.Contains(bodyUpper, "OPT-IN")

	if isExplicitOptIn {
		if _, err := RecordWhatsAppOptIn(ctx, RecordWhatsAppOptInInput{
			TenantID:    ev.TenantID,
			PatientName: ev.ProfileName,
			Phone:       phone,
			Channel:     "reception_qr_inbound",
			Scope:       "appointments",
			EvidenceRef: msgID,
		}); err != nil {
			return "optin_failed", err
		}
	}

	isNegative := strings.HasPrefix(bodyUpper, "NO ") ||
		strings.Contains(bodyUpper, "NO CONFIRMAR") ||
		strings.Contains(bodyUpper, "CANCELAR")
	isExplicitConfirm := !isNegative && (bodyUpper == "CONFIRMAR" || bodyUpper == "CONFIRMO" || bodyUpper == "CONFIRMAR CITA" || bodyUpper == "SI" || bodyUpper == "SÍ")

	if isExplicitConfirm {
		if _, err := db.Exec(ctx,
			`update salud.agenda_citas
			 set estado = 'confirmada', patient_confirmed_at = ?, updated_at = ?
			 where id = (
			   select id from salud.agenda_citas
			   where tenant_id = ?
			     and regexp_replace(coalesce(paciente_telefono,''), '[^0-9]', '', 'g') in (?, right(?, 10))
			     and inicia_en >= now() - interval '2 hours'
			     and estado in ('programada', 'scheduled')
			   order by inicia_en asc
			   limit 1
			 )`,
			now, now, ev.TenantID, phone, phone,
		); err != nil {
			return "confirm_failed", err
		}
		return "confirmed", nil
	}

	if isExplicitOptIn {
		return "optin_recorded", nil
	}
	return "received", nil
}

func UpdateWhatsAppDeliveryStatus(ctx context.Context, waMessageID, status, errMsg string) {
	if strings.TrimSpace(waMessageID) == "" || strings.TrimSpace(status) == "" {
		return
	}
	now := time.Now().UTC()
	_, _ = db.Exec(ctx,
		`update public.whatsapp_message_logs
		 set status = ?, error_message = coalesce(?, error_message), updated_at = ?
		 where wa_message_id = ?`,
		strings.ToLower(strings.TrimSpace(status)), nullIfEmpty(errMsg), now, strings.TrimSpace(waMessageID),
	)
}

func ListWhatsAppConsents(ctx context.Context, tenantID int64, limit int) ([]WhatsAppConsentRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return db.Select[WhatsAppConsentRecord](ctx,
		`select id, tenant_id, paciente_id, patient_name, phone_e164, scope, channel,
		        consent_text_version, accepted_at, ip_address, captured_by_user_id,
		        evidence_ref, revoked_at, revoked_reason
		 from public.patient_whatsapp_consents
		 where tenant_id = ?
		 order by accepted_at desc
		 limit ?`,
		tenantID, limit,
	)
}

func ListWhatsAppMessageLogs(ctx context.Context, tenantID int64, limit int) ([]WhatsAppMessageLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return db.Select[WhatsAppMessageLog](ctx,
		`select id, tenant_id, paciente_id, cita_id, direction, template_name, phone_e164,
		        wa_message_id, status, error_message, created_at
		 from public.whatsapp_message_logs
		 where tenant_id = ?
		 order by created_at desc
		 limit ?`,
		tenantID, limit,
	)
}

func nullIfEmpty(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func fallbackText(s, def string) string {
	if t := strings.TrimSpace(s); t != "" {
		return t
	}
	return def
}

func envOrDefault(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}
