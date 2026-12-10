package billing

import (
	"bytes"
	"fmt"
	"html/template"
	"net/url"
	"regexp"
	"strings"
)

type CFDIPrintData struct {
	Serie           string
	Folio           string
	UUIDSAT         string
	Status          string
	FechaTimbrado   string
	Provider        string
	EmitterRFC      string
	EmitterName     string
	EmitterRegime   string
	EmitterZip      string
	NoCertificado   string
	ReceiverRFC     string
	ReceiverName    string
	ReceiverZip     string
	ReceiverRegime  string
	UseCFDI         string
	FormaPago       string
	MetodoPago      string
	Description     string
	SubTotal        string
	Tax             string
	Total           string
	CadenaOriginal  string
	SelloEmisor     string
	SelloSAT        string
	SATVerifyURL    string
}

var (
	xmlAttrRe = map[string]*regexp.Regexp{
		"SubTotal":      regexp.MustCompile(`(?i)\bSubTotal="([^"]+)"`),
		"Total":         regexp.MustCompile(`(?i)\bTotal="([^"]+)"`),
		"FormaPago":     regexp.MustCompile(`(?i)\bFormaPago="([^"]+)"`),
		"MetodoPago":    regexp.MustCompile(`(?i)\bMetodoPago="([^"]+)"`),
		"Descripcion":   regexp.MustCompile(`(?i)\bDescripcion="([^"]+)"`),
		"Sello":         regexp.MustCompile(`(?i)\bSello="([^"]+)"`),
		"SelloSAT":      regexp.MustCompile(`(?i)\bSelloSAT="([^"]+)"`),
		"NoCertificado": regexp.MustCompile(`(?i)\bNoCertificado="([^"]+)"`),
		"TotalImp":      regexp.MustCompile(`(?i)\bTotalImpuestosTrasladados="([^"]+)"`),
	}
)

func ExtractXMLAttr(xmlStr, key string) string {
	re, ok := xmlAttrRe[key]
	if !ok || xmlStr == "" {
		return ""
	}
	m := re.FindStringSubmatch(xmlStr)
	if len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func BuildSATVerifyURL(uuidSAT, emitterRFC, receiverRFC, total, selloEmisor string) string {
	fe := selloEmisor
	if len(fe) > 8 {
		fe = fe[len(fe)-8:]
	}
	return fmt.Sprintf(
		"https://verificacfdi.facturaelectronica.sat.gob.mx/default.aspx?id=%s&re=%s&rr=%s&tt=%s&fe=%s",
		url.QueryEscape(uuidSAT),
		url.QueryEscape(emitterRFC),
		url.QueryEscape(receiverRFC),
		url.QueryEscape(total),
		url.QueryEscape(fe),
	)
}

var cfdiPDFTemplate = template.Must(template.New("cfdi_pdf").Parse(`<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8" />
<title>CFDI 4.0 {{.Serie}}-{{.Folio}}</title>
<style>
  @page { size: Letter; margin: 14mm; }
  body { font-family: "Inter", "Segoe UI", Arial, sans-serif; color: #0f172a; font-size: 11px; line-height: 1.45; margin: 0; }
  .header { display: flex; justify-content: space-between; align-items: center; border-bottom: 2px solid #0f172a; padding-bottom: 10px; margin-bottom: 14px; }
  .brand { display: flex; align-items: center; gap: 10px; }
  .title-box { text-align: right; }
  .title-box h1 { margin: 0; font-size: 16px; letter-spacing: -0.3px; }
  .badge { display: inline-block; padding: 2px 8px; border-radius: 999px; font-size: 10px; font-weight: 700; text-transform: uppercase; background: #e0f2fe; color: #0369a1; }
  .badge.cancelled { background: #fee2e2; color: #b91c1c; }
  .grid { display: flex; gap: 12px; margin-bottom: 12px; }
  .card { flex: 1; border: 1px solid #cbd5e1; border-radius: 6px; padding: 9px 11px; }
  .card h2 { margin: 0 0 6px 0; font-size: 10px; text-transform: uppercase; letter-spacing: 0.7px; color: #475569; border-bottom: 1px solid #e2e8f0; padding-bottom: 3px; }
  .row { margin: 2px 0; }
  .label { color: #64748b; font-weight: 600; }
  table { width: 100%; border-collapse: collapse; margin: 12px 0; }
  th { background: #0f172a; color: #ffffff; text-align: left; padding: 6px 8px; font-size: 10px; text-transform: uppercase; }
  td { border-bottom: 1px solid #e2e8f0; padding: 7px 8px; }
  .num { text-align: right; font-family: ui-monospace, Consolas, monospace; }
  .totals { width: 240px; margin-left: auto; border: 1px solid #cbd5e1; border-radius: 6px; padding: 8px 10px; }
  .totals .trow { display: flex; justify-content: space-between; margin: 3px 0; }
  .totals .grand { border-top: 1.5px solid #0f172a; padding-top: 5px; margin-top: 5px; font-size: 13px; font-weight: 700; }
  .seal-box { border: 1px solid #cbd5e1; border-radius: 6px; padding: 8px 10px; margin-top: 12px; background: #f8fafc; }
  .seal-box h3 { margin: 0 0 3px 0; font-size: 9px; text-transform: uppercase; color: #475569; }
  .mono { font-family: ui-monospace, Consolas, monospace; font-size: 8.5px; word-break: break-all; color: #334155; }
  .footer { margin-top: 14px; border-top: 1px solid #cbd5e1; padding-top: 6px; font-size: 9px; color: #64748b; display: flex; justify-content: space-between; }
</style>
</head>
<body>
  <div class="header">
    <div class="brand">
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 340 76" width="185" height="41">
        <g transform="translate(6,6)">
          <path d="M52 21 A24 24 0 1 0 52 43" fill="none" stroke="#111827" stroke-width="8.5" stroke-linecap="round"/>
          <path d="M43 24 A13 13 0 1 0 43 40" fill="none" stroke="#111827" stroke-width="6.5" stroke-linecap="round"/>
          <circle cx="53.5" cy="32" r="4.5" fill="#111827"/>
        </g>
        <text x="82" y="48" fill="#111827" font-family="Inter, Segoe UI, Arial, sans-serif" font-size="34" font-weight="700" letter-spacing="-1">Omnia</text>
        <text x="193" y="48" fill="#374151" font-family="Inter, Segoe UI, Arial, sans-serif" font-size="32" font-weight="400" letter-spacing="-0.5">Clinical</text>
      </svg>
    </div>
    <div class="title-box">
      <h1>CFDI 4.0 · Factura {{.Serie}}-{{.Folio}}</h1>
      <div class="row"><span class="badge {{if eq .Status "cancelled"}}cancelled{{end}}">{{.Status}}</span></div>
      <div class="row"><span class="label">Folio Fiscal (UUID):</span> <span class="mono">{{.UUIDSAT}}</span></div>
      <div class="row"><span class="label">Fecha Timbrado:</span> {{.FechaTimbrado}} · <span class="label">PAC:</span> {{.Provider}}</div>
    </div>
  </div>

  <div class="grid">
    <div class="card">
      <h2>Emisor</h2>
      <div class="row"><strong>{{.EmitterName}}</strong></div>
      <div class="row"><span class="label">RFC:</span> {{.EmitterRFC}}</div>
      <div class="row"><span class="label">Régimen Fiscal:</span> {{.EmitterRegime}}</div>
      <div class="row"><span class="label">Lugar de Expedición:</span> {{.EmitterZip}}</div>
      <div class="row"><span class="label">No. Certificado CSD:</span> <span class="mono">{{.NoCertificado}}</span></div>
    </div>
    <div class="card">
      <h2>Receptor</h2>
      <div class="row"><strong>{{.ReceiverName}}</strong></div>
      <div class="row"><span class="label">RFC:</span> {{.ReceiverRFC}}</div>
      <div class="row"><span class="label">Domicilio Fiscal (CP):</span> {{.ReceiverZip}}</div>
      <div class="row"><span class="label">Régimen Fiscal:</span> {{.ReceiverRegime}}</div>
      <div class="row"><span class="label">Uso CFDI:</span> {{.UseCFDI}} · <span class="label">Pago:</span> {{.FormaPago}} / {{.MetodoPago}}</div>
    </div>
  </div>

  <table>
    <thead>
      <tr>
        <th>Clave SAT</th>
        <th>Cant.</th>
        <th>Unidad</th>
        <th>Descripción</th>
        <th class="num">Importe (MXN)</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td>85121600</td>
        <td>1</td>
        <td>E48</td>
        <td>{{.Description}}</td>
        <td class="num">${{.SubTotal}}</td>
      </tr>
    </tbody>
  </table>

  <div class="totals">
    <div class="trow"><span class="label">Subtotal</span><span class="num">${{.SubTotal}} MXN</span></div>
    <div class="trow"><span class="label">IVA Trasladado</span><span class="num">${{.Tax}} MXN</span></div>
    <div class="trow grand"><span>Total</span><span class="num">${{.Total}} MXN</span></div>
  </div>

  <div class="seal-box">
    <h3>Sello Digital del Emisor</h3>
    <div class="mono">{{.SelloEmisor}}</div>
    {{if .SelloSAT}}
    <h3 style="margin-top:6px;">Sello Digital del SAT</h3>
    <div class="mono">{{.SelloSAT}}</div>
    {{end}}
    <h3 style="margin-top:6px;">Cadena Original</h3>
    <div class="mono">{{.CadenaOriginal}}</div>
    <h3 style="margin-top:6px;">Verificación SAT</h3>
    <div class="mono">{{.SATVerifyURL}}</div>
  </div>

  <div class="footer">
    <span>Este documento es una representación impresa de un CFDI versión 4.0.</span>
    <span>Generado por Omnia Clinical · Hexalux</span>
  </div>
</body>
</html>`))

func RenderCFDIHTML(data CFDIPrintData) (string, error) {
	if data.Serie == "" {
		data.Serie = "A"
	}
	if data.FormaPago == "" {
		data.FormaPago = "01"
	}
	if data.MetodoPago == "" {
		data.MetodoPago = "PUE"
	}
	if data.SATVerifyURL == "" && data.UUIDSAT != "" {
		data.SATVerifyURL = BuildSATVerifyURL(data.UUIDSAT, data.EmitterRFC, data.ReceiverRFC, data.Total, data.SelloEmisor)
	}
	var buf bytes.Buffer
	if err := cfdiPDFTemplate.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
