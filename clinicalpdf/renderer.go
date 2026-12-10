package clinicalpdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

type ClinicalDocument struct {
	Tipo          string            `json:"tipo"` // receta, resumen_clinico, orden_laboratorio, nota_evolucion
	ClinicaNombre string            `json:"clinica_nombre"`
	Folio         string            `json:"folio"`
	Fecha         string            `json:"fecha"`
	Paciente      string            `json:"paciente"`
	Medico        string            `json:"medico"`
	Cedula        string            `json:"cedula"`
	Diagnostico   string            `json:"diagnostico"`
	Contenido     string            `json:"contenido"`
	Indicaciones  []string          `json:"indicaciones"`
	FirmaHash     string            `json:"firma_hash,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

var docTmpl = template.Must(template.New("clinical_doc").Parse(`<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="utf-8">
<title>{{.Tipo}} — {{.Folio}}</title>
<style>
  body { font-family: Arial, Helvetica, sans-serif; color: #111827; margin: 28px; font-size: 13px; line-height: 1.5; }
  header { border-bottom: 2px solid #0f766e; padding-bottom: 10px; margin-bottom: 16px; display: flex; justify-content: space-between; }
  h1 { margin: 0; font-size: 18px; color: #0f766e; }
  .meta { font-size: 12px; color: #4b5563; }
  .box { border: 1px solid #d1d5db; border-radius: 6px; padding: 12px; margin-bottom: 12px; }
  .label { font-weight: bold; color: #374151; }
  ul { margin: 6px 0 0 18px; }
  footer { margin-top: 24px; border-top: 1px solid #e5e7eb; padding-top: 8px; font-size: 11px; color: #6b7280; }
</style>
</head>
<body>
<header>
  <div>
    <h1>{{.ClinicaNombre}}</h1>
    <div class="meta">Documento Clínico: {{.Tipo}}</div>
  </div>
  <div class="meta">
    <div><strong>Folio:</strong> {{.Folio}}</div>
    <div><strong>Fecha:</strong> {{.Fecha}}</div>
  </div>
</header>
<div class="box">
  <div><span class="label">Paciente:</span> {{.Paciente}}</div>
  <div><span class="label">Médico:</span> {{.Medico}} {{if .Cedula}}(Céd. {{.Cedula}}){{end}}</div>
  {{if .Diagnostico}}<div><span class="label">Diagnóstico:</span> {{.Diagnostico}}</div>{{end}}
</div>
<div class="box">
  <div class="label">Contenido clínico</div>
  <p>{{.Contenido}}</p>
  {{if .Indicaciones}}
  <div class="label">Indicaciones</div>
  <ul>{{range .Indicaciones}}<li>{{.}}</li>{{end}}</ul>
  {{end}}
</div>
<footer>
  Generado por Omnia Clinical (NOM-004 / NOM-024){{if .FirmaHash}} · Sello SHA-256: {{.FirmaHash}}{{end}}
</footer>
</body>
</html>`))

func RenderDocumentHTML(doc ClinicalDocument) (string, error) {
	if strings.TrimSpace(doc.Paciente) == "" || strings.TrimSpace(doc.Tipo) == "" {
		return "", errors.New("tipo y paciente son obligatorios")
	}
	if doc.ClinicaNombre == "" {
		doc.ClinicaNombre = "Omnia Clinical"
	}
	if doc.Fecha == "" {
		doc.Fecha = time.Now().Format("2006-01-02 15:04")
	}
	var buf bytes.Buffer
	if err := docTmpl.Execute(&buf, doc); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderOutput renders PDF via Gotenberg when GOTENBERG_URL is configured; otherwise returns printable HTML.
func RenderOutput(ctx context.Context, doc ClinicalDocument) ([]byte, string, string, error) {
	htmlStr, err := RenderDocumentHTML(doc)
	if err != nil {
		return nil, "", "", err
	}
	return RenderHTMLToPDF(ctx, htmlStr)
}

// RenderHTMLToPDF converts an arbitrary printable HTML document to PDF via Gotenberg 8
// when GOTENBERG_URL is configured, or falls back to returning HTML in local/test environments.
func RenderHTMLToPDF(ctx context.Context, htmlStr string) ([]byte, string, string, error) {
	gotenbergURL := strings.TrimRight(strings.TrimSpace(os.Getenv("GOTENBERG_URL")), "/")
	if gotenbergURL == "" {
		return []byte(htmlStr), "text/html; charset=utf-8", "html-fallback", nil
	}

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("files", "index.html")
	if err != nil {
		return nil, "", "", err
	}
	if _, err := io.WriteString(part, htmlStr); err != nil {
		return nil, "", "", err
	}
	_ = w.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gotenbergURL+"/forms/chromium/convert/html", &body)
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()

	pdfBytes, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, "", "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", "", fmt.Errorf("gotenberg error (%d): %s", resp.StatusCode, strings.TrimSpace(string(pdfBytes)))
	}
	return pdfBytes, "application/pdf", "gotenberg-pdf", nil
}
