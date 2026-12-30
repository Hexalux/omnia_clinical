package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/gcal"
	"app/integrations"
	"app/legacy"
	"app/security"
)

const DirectoryConsentVersion = "dir-consent-v1"

const DirectoryLegalConsentText = "Autorizo de forma voluntaria y expresa a Omnia Clinical (Hexalux) a publicar mi nombre profesional, especialidad, cédula, ciudad, dirección de consultorio y horarios de agenda en el Directorio Médico público con fines de promoción y agendamiento de citas por pacientes, conforme a la LFPDPPP. Entiendo que este servicio aplica exclusivamente para los planes Consultorio Esencial y Consultorio Integral, y que puedo revocar mi consentimiento y retirar mi perfil del directorio de manera inmediata en cualquier momento desde mi panel."

var directoryEligiblePlanSlugs = map[string]bool{
	"consultorio-esencial":            true,
	"consultorio-integral":            true,
	"consultorio-esencial-on-premise": true,
	"consultorio-integral-on-premise": true,
}

type DirectoryProfile struct {
	ID                int64      `json:"id" db:"id"`
	TenantID          int64      `json:"tenant_id" db:"tenant_id"`
	UserID            int64      `json:"user_id" db:"user_id"`
	ClinicName        string     `json:"clinic_name,omitempty" db:"clinic_name"`
	PublicCode        string     `json:"public_code" db:"public_code"`
	DisplayName       string     `json:"display_name" db:"display_name"`
	Specialty         string     `json:"specialty" db:"specialty"`
	Subspecialty      *string    `json:"subspecialty" db:"subspecialty"`
	Cedula            *string    `json:"cedula" db:"cedula"`
	City              *string    `json:"city" db:"city"`
	Address           *string    `json:"address" db:"address"`
	ConsultationPrice *string    `json:"consultation_price" db:"consultation_price"`
	Bio               *string    `json:"bio" db:"bio"`
	PhotoURL          *string    `json:"photo_url" db:"photo_url"`
	IsPublished       bool       `json:"is_published" db:"is_published"`
	ConsentVersion    string     `json:"consent_version" db:"consent_version"`
	ConsentAcceptedAt *time.Time `json:"consent_accepted_at" db:"consent_accepted_at"`
	ConsentRevokedAt  *time.Time `json:"consent_revoked_at" db:"consent_revoked_at"`
}

type PublishDirectoryInput struct {
	TenantID           int64
	UserID             int64
	DisplayName        string
	Specialty          string
	Subspecialty       string
	Cedula             string
	City               string
	Address            string
	ConsultationPrice  string
	Bio                string
	PhotoURL           string
	AcceptLegalConsent bool
	IPAddress          string
}

const maxDirectoryPhotoBytes = 2 * 1024 * 1024

var safeDirectoryPhotoName = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.(jpg|png|webp)$`)

func directoryPhotoDir() string {
	if custom := strings.TrimSpace(os.Getenv("OMNIA_DIRECTORY_PHOTO_DIR")); custom != "" {
		return custom
	}
	return filepath.Join("storage", "app", "public", "directory_photos")
}

// SaveDirectoryPhoto validates an uploaded doctor photo (JPEG/PNG/WebP, <= 2 MB)
// and stores it locally, returning its public URL path.
func SaveDirectoryPhoto(tenantID, userID int64, data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("el archivo de fotografía está vacío")
	}
	if len(data) > maxDirectoryPhotoBytes {
		return "", errors.New("la fotografía excede el tamaño máximo permitido (2 MB)")
	}
	mime := http.DetectContentType(data)
	var ext string
	switch mime {
	case "image/jpeg":
		ext = "jpg"
	case "image/png":
		ext = "png"
	case "image/webp":
		ext = "webp"
	default:
		return "", errors.New("formato de imagen no permitido; usa JPG, PNG o WebP")
	}

	dir := directoryPhotoDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	filename := fmt.Sprintf("doc_%d_%d_%s.%s", tenantID, userID, hex.EncodeToString(buf), ext)
	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return "", err
	}
	return "/directorio/fotos/" + filename, nil
}

// ResolveDirectoryPhotoPath validates a public photo filename and returns its disk path and MIME type.
func ResolveDirectoryPhotoPath(filename string) (string, string, error) {
	clean := strings.TrimSpace(filename)
	if !safeDirectoryPhotoName.MatchString(clean) {
		return "", "", errors.New("nombre de archivo inválido")
	}
	fullPath := filepath.Join(directoryPhotoDir(), clean)
	if _, err := os.Stat(fullPath); err != nil {
		return "", "", err
	}
	mime := "image/jpeg"
	if strings.HasSuffix(clean, ".png") {
		mime = "image/png"
	} else if strings.HasSuffix(clean, ".webp") {
		mime = "image/webp"
	}
	return fullPath, mime, nil
}

type BookDirectoryAppointmentInput struct {
	PublicCode    string
	PatientName   string
	PatientPhone  string
	PatientEmail  string
	StartsAt      time.Time
	Reason        string
	WhatsAppOptIn bool
	IPAddress     string
}

// IsTenantEligibleForDirectory checks that the tenant's active plan is one of the first 2 plans
// (consultorio-esencial or consultorio-integral).
func IsTenantEligibleForDirectory(ctx context.Context, tenantID int64) (bool, string) {
	type planRow struct {
		Slug   string `db:"slug"`
		Nombre string `db:"nombre"`
	}
	p, err := db.SelectOne[planRow](ctx,
		`select p.slug, p.nombre
		 from public.suscripciones s
		 join public.planes p on p.id = s.plan_id
		 where s.tenant_id = ? and s.estado = 'activa'
		 order by s.id desc limit 1`,
		tenantID,
	)
	if err != nil {
		p, err = db.SelectOne[planRow](ctx,
			`select p.slug, p.nombre
			 from public.tenants t
			 join public.planes p on p.id = t.plan_id
			 where t.id = ? limit 1`,
			tenantID,
		)
	}
	if err != nil {
		return false, "Sin plan asignado"
	}
	slug := strings.ToLower(strings.TrimSpace(p.Slug))
	return directoryEligiblePlanSlugs[slug], p.Nombre
}

func GetDoctorDirectoryProfile(ctx context.Context, tenantID, userID int64) *DirectoryProfile {
	rec, err := db.SelectOne[DirectoryProfile](ctx,
		`select id, tenant_id, user_id, public_code, display_name, specialty, subspecialty, cedula, city, address,
		        consultation_price, bio, photo_url, is_published, consent_version, consent_accepted_at, consent_revoked_at
		 from public.medical_directory_profiles
		 where tenant_id = ? and user_id = ?
		 limit 1`,
		tenantID, userID,
	)
	if err != nil {
		return nil
	}
	return &rec
}

func PublishDoctorDirectoryProfile(ctx context.Context, in PublishDirectoryInput) (DirectoryProfile, error) {
	eligible, planName := IsTenantEligibleForDirectory(ctx, in.TenantID)
	if !eligible {
		return DirectoryProfile{}, fmt.Errorf("el Directorio Médico está disponible únicamente para los 2 primeros planes (Consultorio Esencial y Consultorio Integral); plan actual: %s", planName)
	}
	if !in.AcceptLegalConsent {
		return DirectoryProfile{}, errors.New("debes aceptar expresamente el documento legal de consentimiento publicitario para aparecer en el Directorio Médico")
	}
	if strings.TrimSpace(in.DisplayName) == "" || strings.TrimSpace(in.Specialty) == "" {
		return DirectoryProfile{}, errors.New("nombre profesional y especialidad son obligatorios")
	}

	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	newCode := "DOC-" + strings.ToUpper(hex.EncodeToString(buf))
	now := time.Now().UTC()

	rec, err := db.SelectOne[DirectoryProfile](ctx,
		`insert into public.medical_directory_profiles
		 (tenant_id, user_id, public_code, display_name, specialty, subspecialty, cedula, city, address, consultation_price,
		  bio, photo_url, is_published, consent_version, consent_accepted_at, consent_ip, consent_revoked_at, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, true, ?, ?, ?, null, ?, ?)
		 on conflict (tenant_id, user_id)
		 do update set
		   display_name = excluded.display_name,
		   specialty = excluded.specialty,
		   subspecialty = excluded.subspecialty,
		   cedula = excluded.cedula,
		   city = excluded.city,
		   address = excluded.address,
		   consultation_price = excluded.consultation_price,
		   bio = excluded.bio,
		   photo_url = coalesce(excluded.photo_url, medical_directory_profiles.photo_url),
		   is_published = true,
		   consent_version = excluded.consent_version,
		   consent_accepted_at = excluded.consent_accepted_at,
		   consent_ip = excluded.consent_ip,
		   consent_revoked_at = null,
		   updated_at = excluded.updated_at
		 returning id, tenant_id, user_id, public_code, display_name, specialty, subspecialty, cedula, city, address,
		           consultation_price, bio, photo_url, is_published, consent_version, consent_accepted_at, consent_revoked_at`,
		in.TenantID, in.UserID, newCode, strings.TrimSpace(in.DisplayName), strings.TrimSpace(in.Specialty),
		nullIfEmpty(in.Subspecialty), nullIfEmpty(in.Cedula), nullIfEmpty(in.City), nullIfEmpty(in.Address), nullIfEmpty(in.ConsultationPrice),
		nullIfEmpty(in.Bio), nullIfEmpty(in.PhotoURL), DirectoryConsentVersion, now, nullIfEmpty(in.IPAddress), now, now,
	)
	if err != nil {
		return DirectoryProfile{}, err
	}

	_ = security.RecordAudit(ctx, "directory.consent_accepted_and_published", "public.medical_directory_profiles", rec.ID, map[string]any{
		"tenant_id":       in.TenantID,
		"public_code":     rec.PublicCode,
		"consent_version": DirectoryConsentVersion,
	})
	return rec, nil
}

func RevokeDoctorDirectoryConsent(ctx context.Context, tenantID, userID int64) error {
	now := time.Now().UTC()
	_, err := db.Exec(ctx,
		`update public.medical_directory_profiles
		 set is_published = false, consent_revoked_at = ?, updated_at = ?
		 where tenant_id = ? and user_id = ?`,
		now, now, tenantID, userID,
	)
	if err == nil {
		_ = security.RecordAudit(ctx, "directory.consent_revoked", "public.medical_directory_profiles", userID, map[string]any{
			"tenant_id": tenantID,
		})
	}
	return err
}

func ListPublicDirectoryProfiles(ctx context.Context, q, specialty, city string) ([]DirectoryProfile, error) {
	qLike := "%" + strings.TrimSpace(q) + "%"
	specLike := "%" + strings.TrimSpace(specialty) + "%"
	cityLike := "%" + strings.TrimSpace(city) + "%"

	rows, err := db.Select[DirectoryProfile](ctx,
		`select p.id, p.tenant_id, p.user_id, t.name as clinic_name, p.public_code, p.display_name,
		        p.specialty, p.subspecialty, p.cedula, p.city, p.address, p.consultation_price, p.bio, p.photo_url,
		        p.is_published, p.consent_version, p.consent_accepted_at, p.consent_revoked_at
		 from public.medical_directory_profiles p
		 join public.tenants t on t.id = p.tenant_id and t.is_active = true
		 where p.is_published = true
		   and p.consent_revoked_at is null
		   and (? = '%%' or p.display_name ilike ? or p.specialty ilike ? or coalesce(p.subspecialty,'') ilike ? or t.name ilike ?)
		   and (? = '%%' or p.specialty ilike ? or coalesce(p.subspecialty,'') ilike ?)
		   and (? = '%%' or coalesce(p.city,'') ilike ?)
		 order by p.display_name asc
		 limit 60`,
		qLike, qLike, qLike, qLike, qLike, specLike, specLike, specLike, cityLike, cityLike,
	)
	if err != nil {
		return nil, err
	}
	eligibilityCache := map[int64]bool{}
	filtered := make([]DirectoryProfile, 0, len(rows))
	for _, r := range rows {
		eligible, seen := eligibilityCache[r.TenantID]
		if !seen {
			eligible, _ = IsTenantEligibleForDirectory(ctx, r.TenantID)
			eligibilityCache[r.TenantID] = eligible
		}
		if eligible {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

func FindPublicDirectoryProfileByCode(ctx context.Context, code string) (DirectoryProfile, error) {
	prof, err := db.SelectOne[DirectoryProfile](ctx,
		`select p.id, p.tenant_id, p.user_id, t.name as clinic_name, p.public_code, p.display_name,
		        p.specialty, p.subspecialty, p.cedula, p.city, p.address, p.consultation_price, p.bio, p.photo_url,
		        p.is_published, p.consent_version, p.consent_accepted_at, p.consent_revoked_at
		 from public.medical_directory_profiles p
		 join public.tenants t on t.id = p.tenant_id and t.is_active = true
		 where p.public_code = ?
		   and p.is_published = true
		   and p.consent_revoked_at is null
		 limit 1`,
		strings.ToUpper(strings.TrimSpace(code)),
	)
	if err != nil {
		return DirectoryProfile{}, err
	}
	if eligible, _ := IsTenantEligibleForDirectory(ctx, prof.TenantID); !eligible {
		return DirectoryProfile{}, errors.New("perfil no elegible para publicación en directorio")
	}
	return prof, nil
}

func BookPublicDirectoryAppointment(ctx context.Context, in BookDirectoryAppointmentInput) (int64, error) {
	prof, err := FindPublicDirectoryProfileByCode(ctx, in.PublicCode)
	if err != nil {
		return 0, errors.New("el médico no se encuentra disponible en el directorio público")
	}
	patientName := strings.TrimSpace(in.PatientName)
	patientPhone := strings.TrimSpace(in.PatientPhone)
	patientEmail := strings.ToLower(strings.TrimSpace(in.PatientEmail))
	if patientName == "" || patientPhone == "" {
		return 0, errors.New("nombre y teléfono son obligatorios para agendar tu cita")
	}
	if len(patientPhone) > 32 {
		return 0, errors.New("el teléfono no puede exceder 32 caracteres")
	}
	if len(patientEmail) > 180 {
		return 0, errors.New("el correo electrónico no puede exceder 180 caracteres")
	}
	if in.StartsAt.IsZero() {
		return 0, errors.New("selecciona fecha y hora válidas")
	}

	startsUTC := in.StartsAt.UTC()
	endsAt := startsUTC.Add(30 * time.Minute)
	if busy, berr := gcal.HasExternalBusyOverlap(ctx, prof.TenantID, prof.UserID, startsUTC, endsAt); berr == nil && busy {
		return 0, errors.New("el horario seleccionado ya se encuentra ocupado en la agenda del médico")
	}

	cita, err := legacy.CreateAgendaCita(ctx, prof.TenantID, prof.UserID, legacy.CreateCitaInput{
		ProfesionalID:   prof.UserID,
		Tipo:            "consulta",
		IniciaEn:        startsUTC.Format(time.RFC3339),
		TerminaEn:       endsAt.Format(time.RFC3339),
		Motivo:          fallbackText(in.Reason, "Cita agendada desde Directorio Médico Omnia"),
		ProspectoNombre: patientName,
	})
	if err != nil {
		return 0, err
	}

	_ = legacy.WithTenantTx(ctx, prof.TenantID, func(txCtx context.Context) error {
		_, uerr := db.Exec(txCtx,
			`update salud.agenda_citas
			 set paciente_telefono = nullif(?, ''), paciente_email = nullif(?, ''), whatsapp_optin = ?, updated_at = now()
			 where tenant_id = ? and id = ?`,
			patientPhone, patientEmail, in.WhatsAppOptIn, prof.TenantID, cita.ID,
		)
		return uerr
	})

	if in.WhatsAppOptIn {
		_, _ = RecordWhatsAppOptIn(ctx, RecordWhatsAppOptInInput{
			TenantID:    prof.TenantID,
			PatientName: patientName,
			Phone:       patientPhone,
			Channel:     "web_checkbox",
			Scope:       "appointments",
			IPAddress:   in.IPAddress,
			EvidenceRef: fmt.Sprintf("directory:%s:cita:%d", prof.PublicCode, cita.ID),
		})
		if waClient := integrations.NewWhatsAppClientFromEnv(); waClient.Configured() {
			if _, werr := SendAppointmentConfirmation(ctx, waClient, AppointmentWhatsAppInput{
				TenantID:    prof.TenantID,
				CitaID:      cita.ID,
				PatientName: patientName,
				Phone:       patientPhone,
				ClinicName:  prof.ClinicName,
				DateLabel:   cita.IniciaEn.Format("02/01/2006"),
				TimeLabel:   cita.IniciaEn.Format("15:04"),
				Location:    prof.ClinicName,
			}); werr == nil {
				_ = legacy.WithTenantTx(ctx, prof.TenantID, func(txCtx context.Context) error {
					_, uerr := db.Exec(txCtx, `update salud.agenda_citas set confirmation_sent_at = now(), updated_at = now() where tenant_id = ? and id = ?`, prof.TenantID, cita.ID)
					return uerr
				})
			}
		}
	}

	return cita.ID, nil
}
