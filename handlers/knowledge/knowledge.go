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
		Title:       "Manual de Usuario — Consultorio con Farmacia",
		Description: "Punto de venta (POS), surtido de recetas electrónicas, inventario FEFO/Kárdex, compras y almacén.",
		Version:     "Próximamente",
		Available:   false,
	},
	{
		Slug:        "clinica",
		Tomo:        "Tomo III",
		Title:       "Manual de Usuario — Clínica",
		Description: "Múltiples médicos y consultorios, caja/finanzas, facturación CFDI 4.0, RRHH/checador y laboratorio LOINC completo.",
		Version:     "Próximamente",
		Available:   false,
	},
	{
		Slug:        "hospital",
		Tomo:        "Tomo IV",
		Title:       "Manual de Usuario — Hospital",
		Description: "Admisión programada, mapa de habitaciones/camas, urgencias, quirófanos, equipos médicos y epicrisis NOM-004.",
		Version:     "Próximamente",
		Available:   false,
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
