package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/clinicalpdf"
	"app/integrations"
	"app/security"
)

type PrescriptionItem struct {
	Nombre             string `json:"nombre"`
	Dosis              string `json:"dosis,omitempty"`
	Frecuencia         string `json:"frecuencia,omitempty"`
	Duracion           string `json:"duracion,omitempty"`
	Via                string `json:"via,omitempty"`
	Indicaciones       string `json:"indicaciones,omitempty"`
	FraccionControlada string `json:"fraccion_controlada,omitempty"`
}

type ElectronicPrescription struct {
	ID                    int64      `json:"id" db:"id"`
	TenantID              int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID            int64      `json:"paciente_id" db:"paciente_id"`
	EncuentroID           *int64     `json:"encuentro_id" db:"encuentro_id"`
	DoctorUserID          int64      `json:"doctor_user_id" db:"doctor_user_id"`
	Folio                 string     `json:"folio" db:"folio"`
	VerificationCode      string     `json:"verification_code" db:"verification_code"`
	ClinicName            string     `json:"clinic_name" db:"clinic_name"`
	PatientName           string     `json:"patient_name" db:"patient_name"`
	PatientPhone          *string    `json:"patient_phone" db:"patient_phone"`
	DoctorName            string     `json:"doctor_name" db:"doctor_name"`
	DoctorCedula          *string    `json:"doctor_cedula" db:"doctor_cedula"`
	DoctorInstitution     *string    `json:"doctor_institution" db:"doctor_institution"`
	DiagnosticoCIE10      *string    `json:"diagnostico_cie10" db:"diagnostico_cie10"`
	MedicamentosJSON      string     `json:"medicamentos_json" db:"medicamentos_json"`
	IndicacionesGenerales *string    `json:"indicaciones_generales" db:"indicaciones_generales"`
	Status                string     `json:"status" db:"status"`
	SignatureHash         string     `json:"signature_hash" db:"signature_hash"`
	ExpiresAt             time.Time  `json:"expires_at" db:"expires_at"`
	WhatsAppSentAt        *time.Time `json:"whatsapp_sent_at" db:"whatsapp_sent_at"`
	WhatsAppMessageID     *string    `json:"whatsapp_message_id" db:"whatsapp_message_id"`
	CreatedAt             time.Time  `json:"created_at" db:"created_at"`
}

type CreatePrescriptionInput struct {
	TenantID              int64
	PacienteID            int64
	EncuentroID           *int64
	DoctorUserID          int64
	ClinicName            string
	PatientName           string
	PatientPhone          string
	DoctorName            string
	DoctorCedula          string
	DoctorInstitution     string
	DiagnosticoCIE10      string
	Items                 []PrescriptionItem
	IndicacionesGenerales string
	ValidDays             int
}

type PublicPrescriptionVerification struct {
	Valid             bool   `json:"valid"`
	Status            string `json:"status"` // vigente | expirada | cancelada | invalida
	Folio             string `json:"folio"`
	ClinicName        string `json:"clinic_name"`
	DoctorName        string `json:"doctor_name"`
	DoctorCedula      string `json:"doctor_cedula"`
	DoctorInstitution string `json:"doctor_institution"`
	PatientInitials   string `json:"patient_initials"`
	IssuedAt          string `json:"issued_at"`
	ExpiresAt         string `json:"expires_at"`
	SignaturePrefix   string `json:"signature_prefix"`
	ItemCount         int    `json:"item_count"`
}

func CreateElectronicPrescription(ctx context.Context, in CreatePrescriptionInput) (ElectronicPrescription, error) {
	if in.TenantID <= 0 || in.PacienteID <= 0 || in.DoctorUserID <= 0 {
		return ElectronicPrescription{}, errors.New("tenant_id, paciente_id y doctor_user_id son obligatorios")
	}
	cleanItems := make([]PrescriptionItem, 0, len(in.Items))
	for _, it := range in.Items {
		if strings.TrimSpace(it.Nombre) != "" {
			cleanItems = append(cleanItems, it)
		}
	}
	if len(cleanItems) == 0 {
		return ElectronicPrescription{}, errors.New("agrega al menos un medicamento a la receta electrónica")
	}

	validDays := in.ValidDays
	if validDays <= 0 || validDays > 180 {
		validDays = 30
	}

	randBuf := make([]byte, 16)
	_, _ = rand.Read(randBuf)
	suffix := strings.ToUpper(hex.EncodeToString(randBuf[:3]))
	verifyCode := hex.EncodeToString(randBuf[3:])
	now := time.Now().UTC()
	folio := fmt.Sprintf("RX-%s-%s", now.Format("20060102"), suffix)
	expiresAt := now.AddDate(0, 0, validDays)

	medsRaw, err := json.Marshal(cleanItems)
	if err != nil {
		return ElectronicPrescription{}, err
	}

	hasher := sha256.New()
	hasher.Write([]byte(fmt.Sprintf("%s|%d|%d|%d|%s|%s|%s", folio, in.TenantID, in.PacienteID, in.DoctorUserID, string(medsRaw), strings.TrimSpace(in.DoctorCedula), now.Format(time.RFC3339))))
	sigHash := hex.EncodeToString(hasher.Sum(nil))

	rec, err := db.SelectOne[ElectronicPrescription](ctx,
		`insert into public.electronic_prescriptions
		 (tenant_id, paciente_id, encuentro_id, doctor_user_id, folio, verification_code, clinic_name,
		  patient_name, patient_phone, doctor_name, doctor_cedula, doctor_institution, diagnostico_cie10,
		  medicamentos_json, indicaciones_generales, status, signature_hash, expires_at, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'vigente', ?, ?, ?, ?)
		 returning id, tenant_id, paciente_id, encuentro_id, doctor_user_id, folio, verification_code, clinic_name,
		           patient_name, patient_phone, doctor_name, doctor_cedula, doctor_institution, diagnostico_cie10,
		           medicamentos_json, indicaciones_generales, status, signature_hash, expires_at,
		           whatsapp_sent_at, whatsapp_message_id, created_at`,
		in.TenantID, in.PacienteID, in.EncuentroID, in.DoctorUserID, folio, verifyCode,
		fallbackText(in.ClinicName, "Omnia Clinical"),
		fallbackText(in.PatientName, "Paciente"), nullIfEmpty(in.PatientPhone),
		fallbackText(in.DoctorName, "Médico"), nullIfEmpty(in.DoctorCedula), nullIfEmpty(in.DoctorInstitution),
		nullIfEmpty(in.DiagnosticoCIE10), string(medsRaw), nullIfEmpty(in.IndicacionesGenerales),
		sigHash, expiresAt, now, now,
	)
	if err != nil {
		return ElectronicPrescription{}, err
	}

	_ = security.RecordAudit(ctx, "expediente.prescription_created", "public.electronic_prescriptions", rec.ID, map[string]any{
		"paciente_id": in.PacienteID,
		"folio":       rec.Folio,
		"sha256":      sigHash,
	})
	return rec, nil
}

func PrescriptionVerificationURL(ctx context.Context, folio, code string) string {
	base := strings.TrimRight(config.From(ctx).App.URL, "/")
	if base == "" {
		base = "http://localhost"
	}
	return fmt.Sprintf("%s/verificar-receta/%s?v=%s", base, url.PathEscape(folio), url.QueryEscape(code))
}

func EffectivePrescriptionStatus(status string, expiresAt time.Time) string {
	s := strings.ToLower(strings.TrimSpace(status))
	if s == "vigente" && !expiresAt.IsZero() && time.Now().UTC().After(expiresAt) {
		return "expirada"
	}
	return s
}

func ListPatientPrescriptions(ctx context.Context, tenantID, pacienteID int64, limit int) ([]ElectronicPrescription, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	rows, err := db.Select[ElectronicPrescription](ctx,
		`select id, tenant_id, paciente_id, encuentro_id, doctor_user_id, folio, verification_code, clinic_name,
		        patient_name, patient_phone, doctor_name, doctor_cedula, doctor_institution, diagnostico_cie10,
		        medicamentos_json, indicaciones_generales, status, signature_hash, expires_at,
		        whatsapp_sent_at, whatsapp_message_id, created_at
		 from public.electronic_prescriptions
		 where tenant_id = ? and paciente_id = ?
		 order by created_at desc
		 limit ?`,
		tenantID, pacienteID, limit,
	)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Status = EffectivePrescriptionStatus(rows[i].Status, rows[i].ExpiresAt)
	}
	return rows, nil
}

func FindPrescriptionForTenant(ctx context.Context, tenantID int64, folio string) (ElectronicPrescription, error) {
	return db.SelectOne[ElectronicPrescription](ctx,
		`select id, tenant_id, paciente_id, encuentro_id, doctor_user_id, folio, verification_code, clinic_name,
		        patient_name, patient_phone, doctor_name, doctor_cedula, doctor_institution, diagnostico_cie10,
		        medicamentos_json, indicaciones_generales, status, signature_hash, expires_at,
		        whatsapp_sent_at, whatsapp_message_id, created_at
		 from public.electronic_prescriptions
		 where tenant_id = ? and folio = ?
		 limit 1`,
		tenantID, strings.TrimSpace(folio),
	)
}

// VerifyPublicPrescription validates a prescription folio + QR code without exposing full PII (LFPDPPP).
func VerifyPublicPrescription(ctx context.Context, folio, code string) PublicPrescriptionVerification {
	folio = strings.TrimSpace(folio)
	code = strings.TrimSpace(code)
	if folio == "" || code == "" {
		return PublicPrescriptionVerification{Valid: false, Status: "invalida", Folio: folio}
	}

	rec, err := db.SelectOne[ElectronicPrescription](ctx,
		`select id, tenant_id, paciente_id, encuentro_id, doctor_user_id, folio, verification_code, clinic_name,
		        patient_name, patient_phone, doctor_name, doctor_cedula, doctor_institution, diagnostico_cie10,
		        medicamentos_json, indicaciones_generales, status, signature_hash, expires_at,
		        whatsapp_sent_at, whatsapp_message_id, created_at
		 from public.electronic_prescriptions
		 where folio = ?
		 limit 1`,
		folio,
	)
	if err != nil || subtle.ConstantTimeCompare([]byte(rec.VerificationCode), []byte(code)) != 1 {
		return PublicPrescriptionVerification{Valid: false, Status: "invalida", Folio: folio}
	}

	var items []PrescriptionItem
	_ = json.Unmarshal([]byte(rec.MedicamentosJSON), &items)

	status := EffectivePrescriptionStatus(rec.Status, rec.ExpiresAt)
	valid := status == "vigente"

	cedula := ""
	if rec.DoctorCedula != nil {
		cedula = *rec.DoctorCedula
	}
	inst := ""
	if rec.DoctorInstitution != nil {
		inst = *rec.DoctorInstitution
	}
	sigPrefix := rec.SignatureHash
	if len(sigPrefix) > 16 {
		sigPrefix = sigPrefix[:16]
	}

	return PublicPrescriptionVerification{
		Valid:             valid,
		Status:            status,
		Folio:             rec.Folio,
		ClinicName:        rec.ClinicName,
		DoctorName:        rec.DoctorName,
		DoctorCedula:      cedula,
		DoctorInstitution: inst,
		PatientInitials:   maskPatientInitials(rec.PatientName),
		IssuedAt:          rec.CreatedAt.Format("02/01/2006 15:04 UTC"),
		ExpiresAt:         rec.ExpiresAt.Format("02/01/2006"),
		SignaturePrefix:   sigPrefix,
		ItemCount:         len(items),
	}
}

func RenderPrescriptionPDF(ctx context.Context, rec ElectronicPrescription) ([]byte, string, error) {
	var items []PrescriptionItem
	_ = json.Unmarshal([]byte(rec.MedicamentosJSON), &items)

	indicaciones := make([]string, 0, len(items))
	for _, it := range items {
		parts := []string{it.Nombre}
		if it.Dosis != "" {
			parts = append(parts, it.Dosis)
		}
		if it.Frecuencia != "" {
			parts = append(parts, it.Frecuencia)
		}
		if it.Duracion != "" {
			parts = append(parts, "por "+it.Duracion)
		}
		if it.Via != "" {
			parts = append(parts, "vía "+it.Via)
		}
		if it.Indicaciones != "" {
			parts = append(parts, "— "+it.Indicaciones)
		}
		if it.FraccionControlada != "" {
			parts = append(parts, "[Fracción "+it.FraccionControlada+"]")
		}
		indicaciones = append(indicaciones, strings.Join(parts, " · "))
	}

	verifyURL := PrescriptionVerificationURL(ctx, rec.Folio, rec.VerificationCode)
	qrDataURL, _ := clinicalpdf.GenerateQRDataURL(verifyURL, 180)

	cedula := ""
	if rec.DoctorCedula != nil {
		cedula = *rec.DoctorCedula
	}
	inst := ""
	if rec.DoctorInstitution != nil {
		inst = *rec.DoctorInstitution
	}
	diag := ""
	if rec.DiagnosticoCIE10 != nil {
		diag = *rec.DiagnosticoCIE10
	}
	contenido := "Prescripción médica emitida electrónicamente conforme a NOM-004, NOM-024 y Ley General de Salud (Arts. 226 y 240)."
	if rec.IndicacionesGenerales != nil && strings.TrimSpace(*rec.IndicacionesGenerales) != "" {
		contenido = *rec.IndicacionesGenerales
	}

	out, mimeType, _, err := clinicalpdf.RenderOutput(ctx, clinicalpdf.ClinicalDocument{
		Tipo:              "Receta Médica Electrónica",
		ClinicaNombre:     rec.ClinicName,
		Folio:             rec.Folio,
		Fecha:             rec.CreatedAt.Format("02/01/2006 15:04"),
		Paciente:          rec.PatientName,
		Medico:            rec.DoctorName,
		Cedula:            cedula,
		DoctorInstitution: inst,
		Diagnostico:       diag,
		Contenido:         contenido,
		Indicaciones:      indicaciones,
		FirmaHash:         rec.SignatureHash,
		ValidUntil:        rec.ExpiresAt.Format("02/01/2006"),
		VerificationURL:   verifyURL,
		QRCodeDataURL:     template.URL(qrDataURL),
	})
	return out, mimeType, err
}

func SendPrescriptionByWhatsApp(ctx context.Context, client *integrations.WhatsAppClient, tenantID int64, folio, phoneOverride string) (integrations.WhatsAppSendResult, error) {
	rec, err := FindPrescriptionForTenant(ctx, tenantID, folio)
	if err != nil {
		return integrations.WhatsAppSendResult{}, errors.New("no se encontró la receta electrónica")
	}
	phone := ""
	if rec.PatientPhone != nil {
		phone = strings.TrimSpace(*rec.PatientPhone)
	}
	if override := strings.TrimSpace(phoneOverride); override != "" {
		if phone != "" && integrations.NormalizePhoneE164(override, "52") != integrations.NormalizePhoneE164(phone, "52") {
			return integrations.WhatsAppSendResult{}, errors.New("el teléfono destino no coincide con el teléfono registrado del paciente de esta receta")
		}
		phone = override
	}
	if phone == "" {
		return integrations.WhatsAppSendResult{}, errors.New("el paciente no tiene teléfono de WhatsApp registrado")
	}

	verifyURL := PrescriptionVerificationURL(ctx, rec.Folio, rec.VerificationCode)
	pid := rec.PacienteID
	res, err := SendDocumentWhatsApp(ctx, client, DocumentWhatsAppInput{
		TenantID:     tenantID,
		PacienteID:   &pid,
		Phone:        phone,
		PatientName:  rec.PatientName,
		ClinicName:   rec.ClinicName,
		TemplateName: envOrDefault("WHATSAPP_TPL_PRESCRIPTION", DefaultTplPrescription),
		ExtraParams:  []string{rec.Folio, rec.DoctorName, verifyURL},
	})
	if err != nil {
		return res, err
	}

	now := time.Now().UTC()
	_, _ = db.Exec(ctx,
		`update public.electronic_prescriptions
		 set whatsapp_sent_at = ?, whatsapp_message_id = ?, updated_at = ?
		 where id = ?`,
		now, nullIfEmpty(res.MessageID), now, rec.ID,
	)
	return res, nil
}

func maskPatientInitials(name string) string {
	parts := strings.Fields(strings.TrimSpace(name))
	if len(parts) == 0 {
		return "P***"
	}
	masked := make([]string, 0, len(parts))
	for _, p := range parts {
		runes := []rune(p)
		if len(runes) > 0 {
			masked = append(masked, string(runes[0])+"***")
		}
	}
	return strings.Join(masked, " ")
}
