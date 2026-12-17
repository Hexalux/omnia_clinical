package actions

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/security"
)

const (
	MaxClinicalAttachmentBytes = 15 << 20 // 15 MiB
	MaxSignatureImageBytes     = 2 << 20  // 2 MiB
)

var allowedAttachmentMIMEs = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"application/pdf": ".pdf",
}

var allowedAttachmentCategories = map[string]bool{
	"clinical_photo":    true,
	"lab_own":           true,
	"lab_external":      true,
	"radiology_imaging": true,
	"consent_scan":      true,
	"other":             true,
}

type EmergencyContact struct {
	Nombre     string `json:"contacto_emergencia_nombre" db:"contacto_emergencia_nombre"`
	Telefono   string `json:"contacto_emergencia_telefono" db:"contacto_emergencia_telefono"`
	Parentesco string `json:"contacto_emergencia_parentesco" db:"contacto_emergencia_parentesco"`
}

type PatientMedication struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID  int64     `json:"paciente_id" db:"paciente_id"`
	Nombre      string    `json:"nombre" db:"nombre"`
	Dosis       *string   `json:"dosis" db:"dosis"`
	Frecuencia  *string   `json:"frecuencia" db:"frecuencia"`
	Via         *string   `json:"via" db:"via"`
	IndicadoPor *string   `json:"indicado_por" db:"indicado_por"`
	Notas       *string   `json:"notas" db:"notas"`
	Activo      bool      `json:"activo" db:"activo"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type ClinicalAttachment struct {
	ID               int64     `json:"id" db:"id"`
	TenantID         int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID       int64     `json:"paciente_id" db:"paciente_id"`
	EncuentroID      *int64    `json:"encuentro_id" db:"encuentro_id"`
	LabOrderID       *int64    `json:"lab_order_id" db:"lab_order_id"`
	ConsentimientoID *int64    `json:"consentimiento_id" db:"consentimiento_id"`
	Category         string    `json:"category" db:"category"`
	Title            string    `json:"title" db:"title"`
	OriginalFilename string    `json:"original_filename" db:"original_filename"`
	MimeType         string    `json:"mime_type" db:"mime_type"`
	SizeBytes        int64     `json:"size_bytes" db:"size_bytes"`
	StoragePath      string    `json:"-" db:"storage_path"`
	SHA256           string    `json:"sha256" db:"sha256"`
	Notes            *string   `json:"notes" db:"notes"`
	UploadedByUserID *int64    `json:"uploaded_by_user_id" db:"uploaded_by_user_id"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}

type SaveAttachmentInput struct {
	TenantID         int64
	PacienteID       int64
	EncuentroID      *int64
	LabOrderID       *int64
	ConsentimientoID *int64
	Category         string
	Title            string
	OriginalFilename string
	Content          []byte
	Notes            string
	UploadedByUserID *int64
	BaseStorageDir   string // defaults to "storage/clinical"
}

func GetEmergencyContact(ctx context.Context, tenantID, pacienteID int64) EmergencyContact {
	type row struct {
		Nombre     *string `db:"contacto_emergencia_nombre"`
		Telefono   *string `db:"contacto_emergencia_telefono"`
		Parentesco *string `db:"contacto_emergencia_parentesco"`
	}
	r, err := db.SelectOne[row](ctx,
		`select contacto_emergencia_nombre, contacto_emergencia_telefono, contacto_emergencia_parentesco
		 from salud.pacientes where tenant_id = ? and id = ? limit 1`,
		tenantID, pacienteID,
	)
	if err != nil {
		return EmergencyContact{}
	}
	out := EmergencyContact{}
	if r.Nombre != nil {
		out.Nombre = *r.Nombre
	}
	if r.Telefono != nil {
		out.Telefono = *r.Telefono
	}
	if r.Parentesco != nil {
		out.Parentesco = *r.Parentesco
	}
	return out
}

func UpdateEmergencyContact(ctx context.Context, tenantID, pacienteID int64, in EmergencyContact) error {
	res, err := db.Exec(ctx,
		`update salud.pacientes
		 set contacto_emergencia_nombre = nullif(?, ''),
		     contacto_emergencia_telefono = nullif(?, ''),
		     contacto_emergencia_parentesco = nullif(?, ''),
		     updated_at = now()
		 where tenant_id = ? and id = ?`,
		strings.TrimSpace(in.Nombre), strings.TrimSpace(in.Telefono), strings.TrimSpace(in.Parentesco),
		tenantID, pacienteID,
	)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return errors.New("paciente no encontrado en la clínica")
	}
	_ = security.RecordAudit(ctx, "expediente.emergency_contact_updated", "salud.pacientes", pacienteID, map[string]any{
		"tenant_id": tenantID,
	})
	return nil
}

func ListPatientMedications(ctx context.Context, tenantID, pacienteID int64) ([]PatientMedication, error) {
	return db.Select[PatientMedication](ctx,
		`select id, tenant_id, paciente_id, nombre, dosis, frecuencia, via, indicado_por, notas,
		        coalesce(activo,true) as activo, created_at
		 from public.patient_medications
		 where tenant_id = ? and paciente_id = ?
		 order by activo desc, created_at desc`,
		tenantID, pacienteID,
	)
}

func CreatePatientMedication(ctx context.Context, tenantID, pacienteID int64, userID *int64, nombre, dosis, frecuencia, via, indicadoPor, notas string) (PatientMedication, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return PatientMedication{}, errors.New("el nombre del medicamento es obligatorio")
	}
	now := time.Now().UTC()
	rec, err := db.SelectOne[PatientMedication](ctx,
		`insert into public.patient_medications
		 (tenant_id, paciente_id, nombre, dosis, frecuencia, via, indicado_por, notas, activo, created_by_user_id, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, true, ?, ?, ?)
		 returning id, tenant_id, paciente_id, nombre, dosis, frecuencia, via, indicado_por, notas,
		           coalesce(activo,true) as activo, created_at`,
		tenantID, pacienteID, nombre, nullIfEmpty(dosis), nullIfEmpty(frecuencia), nullIfEmpty(via),
		nullIfEmpty(indicadoPor), nullIfEmpty(notas), userID, now, now,
	)
	if err != nil {
		return PatientMedication{}, err
	}
	_ = security.RecordAudit(ctx, "expediente.medication_added", "public.patient_medications", rec.ID, map[string]any{
		"paciente_id": pacienteID,
		"nombre":      nombre,
	})
	return rec, nil
}

func TogglePatientMedication(ctx context.Context, tenantID, medID int64, active bool) error {
	res, err := db.Exec(ctx,
		`update public.patient_medications set activo = ?, updated_at = now() where tenant_id = ? and id = ?`,
		active, tenantID, medID,
	)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return errors.New("medicamento no encontrado")
	}
	return nil
}

func SaveClinicalAttachment(ctx context.Context, in SaveAttachmentInput) (ClinicalAttachment, error) {
	if in.TenantID <= 0 || in.PacienteID <= 0 {
		return ClinicalAttachment{}, errors.New("tenant_id y paciente_id son obligatorios")
	}
	if len(in.Content) == 0 {
		return ClinicalAttachment{}, errors.New("el archivo está vacío")
	}
	if len(in.Content) > MaxClinicalAttachmentBytes {
		return ClinicalAttachment{}, errors.New("el archivo excede el límite máximo de 15 MB")
	}

	// Serialize quota admission per tenant within the current transaction when possible.
	_, _ = db.Exec(ctx, `select pg_advisory_xact_lock(?)`, in.TenantID+910000)

	quota := GetTenantStorageQuota(ctx, in.TenantID)
	if !quota.Unlimited && quota.LimitBytes > 0 && quota.UsedBytes+int64(len(in.Content)) > quota.LimitBytes {
		return ClinicalAttachment{}, fmt.Errorf(
			"cuota de almacenamiento clínico alcanzada (usado: %.1f MB / límite: %.1f MB). Solicita un add-on de almacenamiento (storage_gb) o actualiza tu plan",
			float64(quota.UsedBytes)/(1024*1024),
			float64(quota.LimitBytes)/(1024*1024),
		)
	}

	detectedMIME := http.DetectContentType(in.Content)
	ext, ok := allowedAttachmentMIMEs[detectedMIME]
	if !ok {
		return ClinicalAttachment{}, fmt.Errorf("tipo de archivo no permitido (%s); usa JPG, PNG, WEBP o PDF", detectedMIME)
	}

	category := strings.ToLower(strings.TrimSpace(in.Category))
	if !allowedAttachmentCategories[category] {
		category = "clinical_photo"
	}
	origName := filepath.Base(strings.TrimSpace(in.OriginalFilename))
	if origName == "" || origName == "." || origName == string(filepath.Separator) {
		origName = "adjunto" + ext
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = origName
	}

	baseDir := strings.TrimSpace(in.BaseStorageDir)
	if baseDir == "" {
		baseDir = filepath.Join("storage", "clinical")
	}
	relDir := filepath.Join(strconv.FormatInt(in.TenantID, 10), strconv.FormatInt(in.PacienteID, 10))
	fullDir := filepath.Join(baseDir, relDir)
	if err := os.MkdirAll(fullDir, 0o750); err != nil {
		return ClinicalAttachment{}, fmt.Errorf("error preparando directorio clínico: %w", err)
	}

	fileID := uuid.NewString() + ext
	relPath := filepath.Join(relDir, fileID)
	fullPath := filepath.Join(baseDir, relPath)
	if err := os.WriteFile(fullPath, in.Content, 0o640); err != nil {
		return ClinicalAttachment{}, fmt.Errorf("error guardando archivo clínico: %w", err)
	}

	sum := sha256.Sum256(in.Content)
	hashHex := hex.EncodeToString(sum[:])
	now := time.Now().UTC()

	rec, err := db.SelectOne[ClinicalAttachment](ctx,
		`insert into public.clinical_attachments
		 (tenant_id, paciente_id, encuentro_id, lab_order_id, consentimiento_id, category, title,
		  original_filename, mime_type, size_bytes, storage_path, sha256, notes, uploaded_by_user_id, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 returning id, tenant_id, paciente_id, encuentro_id, lab_order_id, consentimiento_id, category, title,
		           original_filename, mime_type, size_bytes, storage_path, sha256, notes, uploaded_by_user_id, created_at`,
		in.TenantID, in.PacienteID, in.EncuentroID, in.LabOrderID, in.ConsentimientoID, category, title,
		origName, detectedMIME, int64(len(in.Content)), filepath.ToSlash(fullPath), hashHex,
		nullIfEmpty(in.Notes), in.UploadedByUserID, now, now,
	)
	if err != nil {
		_ = os.Remove(fullPath)
		return ClinicalAttachment{}, err
	}

	_ = security.RecordAudit(ctx, "expediente.attachment_uploaded", "public.clinical_attachments", rec.ID, map[string]any{
		"paciente_id":  in.PacienteID,
		"category":     category,
		"size_bytes":   rec.SizeBytes,
		"sha256":       hashHex,
		"lab_order_id": in.LabOrderID,
	})
	return rec, nil
}

func ListPatientAttachments(ctx context.Context, tenantID, pacienteID int64, limit int) ([]ClinicalAttachment, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return db.Select[ClinicalAttachment](ctx,
		`select id, tenant_id, paciente_id, encuentro_id, lab_order_id, consentimiento_id, category, title,
		        original_filename, mime_type, size_bytes, storage_path, sha256, notes, uploaded_by_user_id, created_at
		 from public.clinical_attachments
		 where tenant_id = ? and paciente_id = ?
		 order by created_at desc
		 limit ?`,
		tenantID, pacienteID, limit,
	)
}

func ListLabOrderAttachments(ctx context.Context, tenantID, labOrderID int64) ([]ClinicalAttachment, error) {
	return db.Select[ClinicalAttachment](ctx,
		`select id, tenant_id, paciente_id, encuentro_id, lab_order_id, consentimiento_id, category, title,
		        original_filename, mime_type, size_bytes, storage_path, sha256, notes, uploaded_by_user_id, created_at
		 from public.clinical_attachments
		 where tenant_id = ? and lab_order_id = ?
		 order by created_at desc`,
		tenantID, labOrderID,
	)
}

func FindAttachmentForTenant(ctx context.Context, tenantID, attachmentID int64) (ClinicalAttachment, error) {
	return db.SelectOne[ClinicalAttachment](ctx,
		`select id, tenant_id, paciente_id, encuentro_id, lab_order_id, consentimiento_id, category, title,
		        original_filename, mime_type, size_bytes, storage_path, sha256, notes, uploaded_by_user_id, created_at
		 from public.clinical_attachments
		 where tenant_id = ? and id = ?
		 limit 1`,
		tenantID, attachmentID,
	)
}

type TenantStorageQuota struct {
	UsedBytes  int64   `json:"used_bytes"`
	LimitBytes int64   `json:"limit_bytes"`
	Unlimited  bool    `json:"unlimited"`
	UsedPct    float64 `json:"used_pct"`
}

func GetTenantStorageUsageBytes(ctx context.Context, tenantID int64) int64 {
	type sumRow struct {
		Total int64 `db:"total"`
	}
	r, err := db.SelectOne[sumRow](ctx,
		`select coalesce(sum(size_bytes), 0)::bigint as total
		 from public.clinical_attachments
		 where tenant_id = ?`,
		tenantID,
	)
	if err != nil {
		return 0
	}
	return r.Total
}

// GetTenantStorageQuota computes effective file storage quota (Plan limite_storage_mb + active storage_gb add-ons).
func GetTenantStorageQuota(ctx context.Context, tenantID int64) TenantStorageQuota {
	used := GetTenantStorageUsageBytes(ctx, tenantID)
	out := TenantStorageQuota{
		UsedBytes: used,
		Unlimited: true,
	}

	type planRow struct {
		LimitMB *int `db:"limite_storage_mb"`
	}
	p, err := db.SelectOne[planRow](ctx,
		`select p.limite_storage_mb
		 from public.suscripciones s
		 join public.planes p on p.id = s.plan_id
		 where s.tenant_id = ? and s.estado = 'activa'
		 order by s.id desc limit 1`,
		tenantID,
	)
	if err != nil {
		p, err = db.SelectOne[planRow](ctx,
			`select p.limite_storage_mb
			 from public.tenants t
			 join public.planes p on p.id = t.plan_id
			 where t.id = ? limit 1`,
			tenantID,
		)
	}
	if err != nil || p.LimitMB == nil || *p.LimitMB <= 0 {
		return out
	}

	limitBytes := int64(*p.LimitMB) * 1024 * 1024
	type addonRow struct {
		ExtraGB int `db:"extra_gb"`
	}
	if ad, aerr := db.SelectOne[addonRow](ctx,
		`select coalesce(sum(quantity), 0)::int as extra_gb
		 from public.tenant_addons
		 where tenant_id = ? and is_active = true and lower(addon_type) = 'storage_gb'
		   and (expires_at is null or expires_at >= current_date)`,
		tenantID,
	); aerr == nil && ad.ExtraGB > 0 {
		limitBytes += int64(ad.ExtraGB) * 1024 * 1024 * 1024
	}

	out.Unlimited = false
	out.LimitBytes = limitBytes
	if limitBytes > 0 {
		out.UsedPct = round1(float64(used) * 100.0 / float64(limitBytes))
	}
	return out
}

// ValidateHandwrittenSignatureDataURL validates a canvas PNG data URL before creating/updating records.
func ValidateHandwrittenSignatureDataURL(dataURL string) ([]byte, error) {
	raw := strings.TrimSpace(dataURL)
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(raw, prefix) {
		return nil, errors.New("la firma digitalizada debe ser una imagen PNG válida")
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(raw, prefix))
	if err != nil || len(decoded) == 0 {
		return nil, errors.New("no se pudo decodificar la firma digitalizada")
	}
	if len(decoded) > MaxSignatureImageBytes {
		return nil, errors.New("la imagen de firma excede 2 MB")
	}
	if !bytes.HasPrefix(decoded, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return nil, errors.New("encabezado PNG inválido en firma digitalizada")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(decoded))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 4096 || cfg.Height > 4096 {
		return nil, errors.New("dimensiones o encabezado PNG inválidos en firma digitalizada")
	}
	// Bound the decoded size before allocating pixels: a small compressed PNG can still declare a
	// large canvas. 2 million pixels covers the signature pad on high-density screens.
	const maxSignaturePixels = 2_000_000
	if cfg.Width*cfg.Height > maxSignaturePixels {
		return nil, errors.New("la imagen de firma es demasiado grande; vuelve a firmar en el recuadro")
	}
	if _, err := png.Decode(bytes.NewReader(decoded)); err != nil {
		return nil, errors.New("la imagen PNG de la firma digitalizada está incompleta o dañada")
	}
	return decoded, nil
}

// SaveConsentHandwrittenSignature decodes a canvas PNG data URL, persists it securely,
// stamps SHA-256 integrity hash + timestamp on salud.consentimientos, and records audit.
func SaveConsentHandwrittenSignature(ctx context.Context, tenantID, consentID, pacienteID int64, signerName, dataURL, ip, baseDir string) (string, error) {
	decoded, err := ValidateHandwrittenSignatureDataURL(dataURL)
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(baseDir) == "" {
		baseDir = filepath.Join("storage", "clinical")
	}
	dir := filepath.Join(baseDir, strconv.FormatInt(tenantID, 10), strconv.FormatInt(pacienteID, 10))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	fullPath := filepath.Join(dir, "sig-"+uuid.NewString()+".png")
	if err := os.WriteFile(fullPath, decoded, 0o640); err != nil {
		return "", err
	}

	hasher := sha256.New()
	hasher.Write(decoded)
	hasher.Write([]byte(fmt.Sprintf("|tenant:%d|consent:%d|signer:%s", tenantID, consentID, strings.TrimSpace(signerName))))
	sigHash := hex.EncodeToString(hasher.Sum(nil))
	now := time.Now().UTC()

	res, err := db.Exec(ctx,
		`update salud.consentimientos
		 set signature_type = 'handwritten_canvas',
		     signed_by_patient_name = nullif(?, ''),
		     signature_image_path = ?,
		     signature_ip = nullif(?, ''),
		     firma_hash = ?,
		     firmado_en = ?,
		     estado = 'firmado',
		     updated_at = ?
		 where tenant_id = ? and id = ? and paciente_id = ?`,
		strings.TrimSpace(signerName), filepath.ToSlash(fullPath), strings.TrimSpace(ip),
		sigHash, now, now, tenantID, consentID, pacienteID,
	)
	if err != nil {
		_ = os.Remove(fullPath)
		return "", err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		_ = os.Remove(fullPath)
		return "", errors.New("no se encontró el consentimiento en borrador para este paciente")
	}

	_ = security.RecordAudit(ctx, "expediente.consent_handwritten_signed", "salud.consentimientos", consentID, map[string]any{
		"paciente_id": pacienteID,
		"signer_name": strings.TrimSpace(signerName),
		"sha256":      sigHash,
	})
	return sigHash, nil
}
