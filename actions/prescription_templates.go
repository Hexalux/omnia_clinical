package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/db"
)

var (
	ErrPrescriptionLogoTooLarge = errors.New("el logotipo no debe superar 2 MB")
	ErrPrescriptionLogoType     = errors.New("formato de logotipo no válido (usa PNG, JPG o WebP)")
)

type PrescriptionVariable struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Category string `json:"category"`
	Required bool   `json:"required"`
	Sample   string `json:"sample"`
}

type PrescriptionLayout struct {
	Header       []string          `json:"header"`
	Patient      []string          `json:"patient"`
	Body         []string          `json:"body"`
	Footer       []string          `json:"footer"`
	Align        map[string]string `json:"align,omitempty"`
	LogoPosition string            `json:"logo_position,omitempty"`
}

type PrescriptionTemplateRecord struct {
	ID          int64              `json:"id"`
	TenantID    int64              `json:"tenant_id"`
	Name        string             `json:"name"`
	PaperSize   string             `json:"paper_size"`
	PresetKey   string             `json:"preset_key"`
	LogoURL     *string            `json:"logo_url"`
	AccentColor string             `json:"accent_color"`
	Layout      PrescriptionLayout `json:"layout"`
	IsDefault   bool               `json:"is_default"`
	MissingKeys []string           `json:"missing_keys"`
	UpdatedAt   *time.Time         `json:"updated_at"`
}

type SavePrescriptionTemplateInput struct {
	ID          int64
	Name        string
	PaperSize   string
	PresetKey   string
	LogoURL     string
	AccentColor string
	Layout      PrescriptionLayout
	IsDefault   bool
}

func MandatoryPrescriptionKeys() []string {
	return []string{
		"medico_nombre",
		"medico_cedula",
		"clinica_direccion",
		"fecha_expedicion",
		"espacio_firma",
		"medicamentos_lista",
	}
}

func PrescriptionVariables() []PrescriptionVariable {
	return []PrescriptionVariable{
		{Key: "clinica_logo", Label: "Logotipo", Category: "Establecimiento", Required: false, Sample: "[LOGO]"},
		{Key: "clinica_nombre", Label: "Nombre de clínica", Category: "Establecimiento", Required: false, Sample: "Clínica Omnia Salud"},
		{Key: "clinica_direccion", Label: "Dirección completa", Category: "Establecimiento", Required: true, Sample: "Calle 140 #1394, Mérida, Yuc."},
		{Key: "clinica_telefono", Label: "Teléfono", Category: "Establecimiento", Required: false, Sample: "999 123 4567"},
		{Key: "clinica_clues", Label: "Clave CLUES", Category: "Establecimiento", Required: false, Sample: "YCSSA001234"},

		{Key: "medico_nombre", Label: "Nombre del médico", Category: "Prescriptor", Required: true, Sample: "Dr. Manuel Antonio Tut Solorzano"},
		{Key: "medico_especialidad", Label: "Especialidad", Category: "Prescriptor", Required: false, Sample: "Medicina Familiar"},
		{Key: "medico_cedula", Label: "Cédula profesional", Category: "Prescriptor", Required: true, Sample: "Céd. Prof. 9876543"},
		{Key: "medico_cedula_especialidad", Label: "Cédula especialidad", Category: "Prescriptor", Required: false, Sample: "Céd. Esp. 6543210"},
		{Key: "medico_universidad", Label: "Universidad / Institución", Category: "Prescriptor", Required: false, Sample: "UADY · Facultad de Medicina"},

		{Key: "fecha_expedicion", Label: "Fecha de expedición", Category: "Validación", Required: true, Sample: "30/12/2026"},
		{Key: "receta_folio", Label: "Folio de receta", Category: "Validación", Required: false, Sample: "RX-2026-000142"},
		{Key: "espacio_firma", Label: "Firma autógrafa", Category: "Validación", Required: true, Sample: "__________________________"},
		{Key: "qr_verificacion", Label: "Código QR verificable", Category: "Validación", Required: false, Sample: "[QR]"},

		{Key: "paciente_nombre", Label: "Nombre del paciente", Category: "Paciente", Required: false, Sample: "Ana Sofía López Pérez"},
		{Key: "paciente_edad", Label: "Edad / Sexo", Category: "Paciente", Required: false, Sample: "34 años · Femenino"},
		{Key: "paciente_alergias", Label: "Alergias", Category: "Paciente", Required: false, Sample: "Ninguna conocida"},
		{Key: "paciente_diagnostico_cie10", Label: "Diagnóstico CIE-10", Category: "Paciente", Required: false, Sample: "J02.9 · Faringitis aguda"},
		{Key: "signos_vitales", Label: "Signos vitales", Category: "Paciente", Required: false, Sample: "PA 120/80 · Peso 64 kg · Temp 36.6 °C"},

		{Key: "medicamentos_lista", Label: "Medicamentos y posología", Category: "Prescripción", Required: true, Sample: "1. Paracetamol 500 mg (Tabletas) — 1 tab vía oral c/8 h por 5 días."},
		{Key: "indicaciones_generales", Label: "Indicaciones generales", Category: "Prescripción", Required: false, Sample: "Hidratación abundante y reposo relativo. Revaloración en 5 días."},
	}
}

func ValidatePrescriptionLayout(layout PrescriptionLayout) []string {
	present := make(map[string]bool)
	for _, list := range [][]string{layout.Header, layout.Patient, layout.Body, layout.Footer} {
		for _, k := range list {
			present[strings.TrimSpace(k)] = true
		}
	}
	var missing []string
	for _, req := range MandatoryPrescriptionKeys() {
		if !present[req] {
			missing = append(missing, req)
		}
	}
	return missing
}

func PresetPrescriptionTemplates() []PrescriptionTemplateRecord {
	presets := []PrescriptionTemplateRecord{
		{
			ID:          -1,
			Name:        "Clásica Media Carta",
			PaperSize:   "media_carta",
			PresetKey:   "clasica",
			AccentColor: "#0f766e",
			Layout: PrescriptionLayout{
				Header:  []string{"clinica_logo", "medico_nombre", "medico_especialidad", "medico_cedula", "medico_universidad", "clinica_direccion", "clinica_telefono"},
				Patient: []string{"fecha_expedicion", "receta_folio", "paciente_nombre", "paciente_edad", "paciente_alergias"},
				Body:    []string{"medicamentos_lista", "indicaciones_generales"},
				Footer:  []string{"espacio_firma", "qr_verificacion"},
			},
		},
		{
			ID:          -2,
			Name:        "Moderna Carta",
			PaperSize:   "carta",
			PresetKey:   "moderna",
			AccentColor: "#0369a1",
			Layout: PrescriptionLayout{
				Header:  []string{"clinica_logo", "clinica_nombre", "clinica_clues", "medico_nombre", "medico_especialidad", "medico_cedula", "medico_cedula_especialidad", "medico_universidad", "clinica_direccion", "clinica_telefono"},
				Patient: []string{"fecha_expedicion", "receta_folio", "paciente_nombre", "paciente_edad", "signos_vitales", "paciente_diagnostico_cie10", "paciente_alergias"},
				Body:    []string{"medicamentos_lista", "indicaciones_generales"},
				Footer:  []string{"espacio_firma", "qr_verificacion"},
			},
		},
		{
			ID:          -3,
			Name:        "Compacta Consultorio",
			PaperSize:   "media_carta",
			PresetKey:   "compacta",
			AccentColor: "#0f172a",
			Layout: PrescriptionLayout{
				Header:  []string{"medico_nombre", "medico_cedula", "clinica_direccion", "clinica_telefono"},
				Patient: []string{"fecha_expedicion", "paciente_nombre", "paciente_edad"},
				Body:    []string{"medicamentos_lista"},
				Footer:  []string{"espacio_firma", "qr_verificacion"},
			},
		},
	}
	for i := range presets {
		presets[i].MissingKeys = ValidatePrescriptionLayout(presets[i].Layout)
	}
	return presets
}

func ListPrescriptionTemplates(ctx context.Context, tenantID int64) ([]PrescriptionTemplateRecord, error) {
	type row struct {
		ID          int64      `db:"id"`
		TenantID    int64      `db:"tenant_id"`
		Name        string     `db:"name"`
		PaperSize   string     `db:"paper_size"`
		PresetKey   string     `db:"preset_key"`
		LogoURL     *string    `db:"logo_url"`
		AccentColor string     `db:"accent_color"`
		LayoutJSON  string     `db:"layout_json"`
		IsDefault   bool       `db:"is_default"`
		UpdatedAt   *time.Time `db:"updated_at"`
	}

	rows, err := db.Select[row](ctx,
		`select id, tenant_id, name, paper_size, preset_key, logo_url, accent_color, layout_json::text, is_default, updated_at
		 from public.prescription_templates
		 where tenant_id = ?
		 order by is_default desc, id desc`,
		tenantID,
	)
	if err != nil {
		return nil, err
	}

	out := make([]PrescriptionTemplateRecord, 0, len(rows))
	for _, r := range rows {
		var layout PrescriptionLayout
		_ = json.Unmarshal([]byte(r.LayoutJSON), &layout)
		out = append(out, PrescriptionTemplateRecord{
			ID:          r.ID,
			TenantID:    r.TenantID,
			Name:        r.Name,
			PaperSize:   r.PaperSize,
			PresetKey:   r.PresetKey,
			LogoURL:     r.LogoURL,
			AccentColor: r.AccentColor,
			Layout:      layout,
			IsDefault:   r.IsDefault,
			MissingKeys: ValidatePrescriptionLayout(layout),
			UpdatedAt:   r.UpdatedAt,
		})
	}
	return out, nil
}

func SavePrescriptionTemplate(ctx context.Context, tenantID, userID int64, in SavePrescriptionTemplateInput) (PrescriptionTemplateRecord, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "Mi plantilla de receta"
	}
	paperSize := strings.TrimSpace(in.PaperSize)
	if paperSize != "carta" && paperSize != "media_carta" {
		paperSize = "media_carta"
	}
	accent := strings.TrimSpace(in.AccentColor)
	if accent == "" {
		accent = "#0f766e"
	}
	presetKey := strings.TrimSpace(in.PresetKey)
	if presetKey == "" {
		presetKey = "custom"
	}
	rawLayout, err := json.Marshal(in.Layout)
	if err != nil {
		return PrescriptionTemplateRecord{}, err
	}
	var logoPtr *string
	if strings.TrimSpace(in.LogoURL) != "" {
		v := strings.TrimSpace(in.LogoURL)
		logoPtr = &v
	}

	if in.IsDefault {
		_, _ = db.Exec(ctx, `update public.prescription_templates set is_default = false where tenant_id = ?`, tenantID)
	}

	type idRow struct {
		ID int64 `db:"id"`
	}
	var savedID int64
	if in.ID > 0 {
		row, qerr := db.SelectOne[idRow](ctx,
			`update public.prescription_templates
			 set name = ?, paper_size = ?, preset_key = ?, logo_url = ?, accent_color = ?, layout_json = ?::jsonb, is_default = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id`,
			name, paperSize, presetKey, logoPtr, accent, string(rawLayout), in.IsDefault, tenantID, in.ID,
		)
		if qerr != nil {
			return PrescriptionTemplateRecord{}, qerr
		}
		savedID = row.ID
	} else {
		row, qerr := db.SelectOne[idRow](ctx,
			`insert into public.prescription_templates
			 (tenant_id, name, paper_size, preset_key, logo_url, accent_color, layout_json, is_default, created_by)
			 values (?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?)
			 returning id`,
			tenantID, name, paperSize, presetKey, logoPtr, accent, string(rawLayout), in.IsDefault, userID,
		)
		if qerr != nil {
			return PrescriptionTemplateRecord{}, qerr
		}
		savedID = row.ID
	}

	return PrescriptionTemplateRecord{
		ID:          savedID,
		TenantID:    tenantID,
		Name:        name,
		PaperSize:   paperSize,
		PresetKey:   presetKey,
		LogoURL:     logoPtr,
		AccentColor: accent,
		Layout:      in.Layout,
		IsDefault:   in.IsDefault,
		MissingKeys: ValidatePrescriptionLayout(in.Layout),
	}, nil
}

func DeletePrescriptionTemplate(ctx context.Context, tenantID, id int64) error {
	_, err := db.Exec(ctx, `delete from public.prescription_templates where tenant_id = ? and id = ?`, tenantID, id)
	return err
}

func SavePrescriptionLogo(tenantID int64, origName string, data []byte) (string, error) {
	if len(data) == 0 || len(data) > 2*1024*1024 {
		return "", ErrPrescriptionLogoTooLarge
	}
	detected := http.DetectContentType(data)
	var ext string
	switch detected {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
		ext = ".jpg"
	case "image/webp":
		ext = ".webp"
	default:
		return "", ErrPrescriptionLogoType
	}
	dir := filepath.Join("storage", "prescription_logos")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	var rnd [12]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("tenant_%d_%s%s", tenantID, hex.EncodeToString(rnd[:]), ext)
	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, data, 0o640); err != nil {
		return "", err
	}
	return "/recetas/logos/" + filename, nil
}

func ResolvePrescriptionLogoPath(filename string) (string, string, error) {
	clean := filepath.Base(strings.TrimSpace(filename))
	if clean == "" || clean == "." || strings.Contains(clean, "..") {
		return "", "", errors.New("archivo inválido")
	}
	fullPath := filepath.Join("storage", "prescription_logos", clean)
	if _, err := os.Stat(fullPath); err != nil {
		return "", "", err
	}
	mime := "image/png"
	switch strings.ToLower(filepath.Ext(clean)) {
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".webp":
		mime = "image/webp"
	}
	return fullPath, mime, nil
}
