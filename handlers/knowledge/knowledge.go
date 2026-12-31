package knowledge

import (
	"net/http"
	"os"
	"path/filepath"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type ManualItem struct {
	Slug        string `json:"slug"`
	Tomo        string `json:"tomo"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Available   bool   `json:"available"`
	FileSize    string `json:"file_size,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
	FilePath    string `json:"-"`
}

type VideoTutorialItem struct {
	ID          string `json:"id"`
	Number      string `json:"number"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    string `json:"duration"`
	Module      string `json:"module"`
	YouTubeURL  string `json:"youtube_url,omitempty"`
}

var manuals = []ManualItem{
	{
		Slug:        "consultorio",
		Tomo:        "Tomo I",
		Title:       "Manual de Usuario — Consultorio",
		Description: "Configuración de usuarios y permisos, sucursales y CLUES, perfil profesional y directorio médico, catálogos/LOINC, agenda, alta de pacientes, expediente clínico, plantillas NOM, consentimientos NOM-004 e integraciones.",
		Version:     "v1.8.0",
		Available:   true,
		FileSize:    "1.52 MB · 14 páginas",
		DownloadURL: "/base-conocimiento/manuales/consultorio",
		FilePath:    "docs/MANUAL_USUARIO_CONSULTORIO.pdf",
	},
	{
		Slug:        "consultorio-farmacia",
		Tomo:        "Tomo II",
		Title:       "Manual de Usuario — Consultorio Integral (Farmacia / POS)",
		Description: "2 médicos, 2 consultorios, asistente de farmacia, punto de venta (POS), inventario FEFO/Kárdex, surtido de recetas electrónicas y compras.",
		Version:     "v1.11.0",
		Available:   true,
		FileSize:    "694 KB · Edición editorial",
		DownloadURL: "/base-conocimiento/manuales/consultorio-farmacia",
		FilePath:    "docs/MANUAL_USUARIO_CONSULTORIO_INTEGRAL.pdf",
	},
	{
		Slug:        "clinica",
		Tomo:        "Tomo III",
		Title:       "Manual de Usuario — Clínica Integral",
		Description: "1 administrador, 3 consultorios, 2 salas de spa, 2 recepcionistas (citas + POS), caja/finanzas, CFDI 4.0, RRHH/checador STPS y laboratorio LOINC.",
		Version:     "v1.11.0",
		Available:   true,
		FileSize:    "944 KB · Edición editorial",
		DownloadURL: "/base-conocimiento/manuales/clinica",
		FilePath:    "docs/MANUAL_USUARIO_CLINICA.pdf",
	},
	{
		Slug:        "hospital",
		Tomo:        "Tomo IV",
		Title:       "Manual de Usuario — Hospital Omnia",
		Description: "CEDIS sin consultorios, sede hospitalaria, habitaciones y camas, expediente clínico por cama, urgencias, quirófanos, CEyE, ropería y epicrisis NOM-004.",
		Version:     "v1.11.0",
		Available:   true,
		FileSize:    "665 KB · Edición editorial",
		DownloadURL: "/base-conocimiento/manuales/hospital",
		FilePath:    "docs/MANUAL_USUARIO_HOSPITAL.pdf",
	},
}

var videoTutorials = []VideoTutorialItem{
	{
		ID:          "01",
		Number:      "01",
		Title:       "Llenar Mi Perfil y autorizar Directorio Médico Público",
		Description: "Foto profesional, especialidad, subespecialidad, cédulas y consentimiento para aparecer en /directorio.",
		Duration:    "0:44 min",
		Module:      "Consultorio",
		YouTubeURL:  "https://youtu.be/CJtT9Su-PGU",
	},
	{
		ID:          "02",
		Number:      "02",
		Title:       "Usuarios, Permisos, Sucursales y Consultorios (CLUES)",
		Description: "Alta de personal con permisos en lenguaje claro, separación de sedes/CEDIS y consultorios vinculados a plantilla NOM.",
		Duration:    "0:41 min",
		Module:      "Consultorio",
		YouTubeURL:  "https://youtu.be/oqP4yvanDDg",
	},
	{
		ID:          "03",
		Number:      "03",
		Title:       "Agendar una consulta y Google Calendar",
		Description: "Vistas Mes/Semana/Día/Lista, búsqueda de paciente en tiempo real, prospectos e ícono dinámico de Google Calendar.",
		Duration:    "0:34 min",
		Module:      "Consultorio",
		YouTubeURL:  "https://youtu.be/sd6uWBqc9O4",
	},
	{
		ID:          "04",
		Number:      "04",
		Title:       "Alta de paciente y Demografía NOM-024 / Contacto de emergencia",
		Description: "CURP cifrada, entidad federativa DGIS, derechohabiencia, alergias críticas y contacto de emergencia.",
		Duration:    "0:33 min",
		Module:      "Consultorio",
		YouTubeURL:  "https://youtu.be/b8mirt08cg4",
	},
	{
		ID:          "05",
		Number:      "05",
		Title:       "Abrir la consulta y manejar el expediente clínico",
		Description: "Cola diaria, accesos rápidos junto al nombre del paciente, barras laterales auto-ocultables, signos vitales e IMC.",
		Duration:    "0:34 min",
		Module:      "Consultorio",
		YouTubeURL:  "https://youtu.be/OTgeElJyuGU",
	},
	{
		ID:          "06",
		Number:      "06",
		Title:       "Plantillas NOM (CIE-10 / Vacunación) y Consentimientos NOM-004",
		Description: "Autocompletado CIE-10 DGIS, Cartilla Digital NOM-031 y cartas de consentimiento en lista desplegable con firma digital.",
		Duration:    "0:38 min",
		Module:      "Consultorio",
		YouTubeURL:  "https://youtu.be/OVLhf8y8lO0",
	},
}

func Index(r *web.Request) *web.Response {
	return inertia.Render("Knowledge/Index", inertia.Props{
		"manuals": manuals,
		"videos":  videoTutorials,
	})
}

func DownloadManual(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	for _, m := range manuals {
		if m.Slug == slug && m.Available && m.FilePath != "" {
			fullPath := filepath.Clean(m.FilePath)
			if _, err := os.Stat(fullPath); err != nil {
				fullPath = filepath.Join("public", "manuales", filepath.Base(m.FilePath))
			}
			if _, err := os.Stat(fullPath); err == nil {
				resp := web.File(fullPath)
				resp.Header.Set("Content-Type", "application/pdf")
				resp.Header.Set("Content-Disposition", `inline; filename="`+filepath.Base(m.FilePath)+`"`)
				return resp
			}
			return web.Abort(http.StatusNotFound)
		}
	}
	return web.Abort(http.StatusNotFound)
}
