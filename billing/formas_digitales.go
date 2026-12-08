package billing

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	ErrSimulationNotAllowedInProd = errors.New("la simulación de timbrado/cancelación no está permitida en producción; configura PAC_MODE=hexafact o PAC_MODE=formas_digitales")
	uuidAttrRegex                 = regexp.MustCompile(`(?i)UUID="([0-9a-f-]{36})"`)
)

type FormasDigitalesConfig struct {
	User      string
	Password  string
	StampURL  string
	CancelURL string
}

func FormasDigitalesConfigFromEnv() FormasDigitalesConfig {
	return FormasDigitalesConfig{
		User:      strings.TrimSpace(os.Getenv("FORMAS_DIGITALES_USER")),
		Password:  strings.TrimSpace(os.Getenv("FORMAS_DIGITALES_PASSWORD")),
		StampURL:  strings.TrimSuffix(strings.TrimSpace(os.Getenv("FORMAS_DIGITALES_STAMP_URL")), "?wsdl"),
		CancelURL: strings.TrimSuffix(strings.TrimSpace(os.Getenv("FORMAS_DIGITALES_CANCEL_URL")), "?wsdl"),
	}
}

func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func readXMLTag(body, tag string) string {
	re := regexp.MustCompile(`(?is)<(?:[a-z0-9_]+:)?` + regexp.QuoteMeta(tag) + `[^>]*>(.*?)</(?:[a-z0-9_]+:)?` + regexp.QuoteMeta(tag) + `>`)
	m := re.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	val := strings.TrimSpace(m[1])
	val = strings.TrimPrefix(val, "<![CDATA[")
	val = strings.TrimSuffix(val, "]]>")
	return strings.TrimSpace(val)
}

func extractTFDUUID(xmlStr string) string {
	m := uuidAttrRegex.FindStringSubmatch(xmlStr)
	if len(m) >= 2 {
		return strings.ToUpper(m[1])
	}
	return ""
}

func (c *PACClient) stampFormasDigitales(ctx context.Context, req StampRequest) (StampResult, error) {
	cfg := c.FormasDigitales
	if cfg.User == "" || cfg.Password == "" || cfg.StampURL == "" {
		return StampResult{}, errors.New("faltan credenciales de Formas Digitales (FORMAS_DIGITALES_USER/PASSWORD/STAMP_URL)")
	}

	soapBody := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>`+
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:wser="http://wservicios/">`+
		`<soapenv:Header/>`+
		`<soapenv:Body>`+
		`<wser:TimbrarCFDIV2>`+
		`<accesos><password>%s</password><usuario>%s</usuario></accesos>`+
		`<comprobante><![CDATA[%s]]></comprobante>`+
		`</wser:TimbrarCFDIV2>`+
		`</soapenv:Body>`+
		`</soapenv:Envelope>`,
		xmlEscape(cfg.Password), xmlEscape(cfg.User), req.XMLSellado,
	)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.StampURL, strings.NewReader(soapBody))
	if err != nil {
		return StampResult{}, err
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")
	httpReq.Header.Set("SOAPAction", "")

	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return StampResult{}, fmt.Errorf("formas_digitales stamp request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	body := string(raw)

	if resp.StatusCode >= 400 {
		return StampResult{}, fmt.Errorf("formas_digitales HTTP %d", resp.StatusCode)
	}

	codErr := readXMLTag(body, "codigoError")
	xmlTimbrado := readXMLTag(body, "xmlTimbrado")
	if codErr != "" || xmlTimbrado == "" {
		msg := firstNonEmpty(readXMLTag(body, "error"), readXMLTag(body, "mensaje"), readXMLTag(body, "descripcion"), codErr, "Formas Digitales no regresó XML timbrado")
		return StampResult{}, fmt.Errorf("formas_digitales PAC error: %s", msg)
	}

	uid := extractTFDUUID(xmlTimbrado)
	if uid == "" {
		return StampResult{}, errors.New("formas_digitales regresó XML sin UUID de Timbre Fiscal Digital")
	}

	return StampResult{
		Mode:            "formas_digitales",
		Provider:        "FormasDigitales",
		UUIDSAT:         uid,
		FechaTimbrado:   time.Now().UTC(),
		XMLTimbrado:     xmlTimbrado,
		ComplementoTipo: req.ComplementoTipo,
	}, nil
}

func (c *PACClient) cancelFormasDigitales(ctx context.Context, req CancelRequest, emitterRFC, certPEM, keyPEM, keyPass string) (CancelResult, error) {
	cfg := c.FormasDigitales
	if cfg.User == "" || cfg.Password == "" || cfg.CancelURL == "" {
		return CancelResult{}, errors.New("faltan credenciales de cancelación Formas Digitales")
	}

	soapBody := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>`+
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:wser="http://wservicios/">`+
		`<soapenv:Header/>`+
		`<soapenv:Body>`+
		`<wser:Cancelacion40_1>`+
		`<rfcEmisor>%s</rfcEmisor>`+
		`<fecha>%s</fecha>`+
		`<folios><folio><folioSustitucion>%s</folioSustitucion><motivo>%s</motivo><uuid>%s</uuid></folio></folios>`+
		`<publicKey>%s</publicKey>`+
		`<privateKey>%s</privateKey>`+
		`<password>%s</password>`+
		`<accesos><password>%s</password><usuario>%s</usuario></accesos>`+
		`</wser:Cancelacion40_1>`+
		`</soapenv:Body>`+
		`</soapenv:Envelope>`,
		xmlEscape(emitterRFC),
		time.Now().UTC().Format("2006-01-02T15:04:05"),
		xmlEscape(req.FolioSustitucion),
		xmlEscape(req.Motivo),
		xmlEscape(req.UUIDSAT),
		base64.StdEncoding.EncodeToString([]byte(certPEM)),
		base64.StdEncoding.EncodeToString([]byte(keyPEM)),
		xmlEscape(keyPass),
		xmlEscape(cfg.Password),
		xmlEscape(cfg.User),
	)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.CancelURL, strings.NewReader(soapBody))
	if err != nil {
		return CancelResult{}, err
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")
	httpReq.Header.Set("SOAPAction", "")

	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return CancelResult{}, fmt.Errorf("formas_digitales cancel request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return CancelResult{}, fmt.Errorf("formas_digitales cancel HTTP %d", resp.StatusCode)
	}

	return CancelResult{
		Mode:        "formas_digitales",
		Provider:    "FormasDigitales",
		UUIDSAT:     req.UUIDSAT,
		Motivo:      req.Motivo,
		Status:      "cancelled",
		CancelledAt: time.Now().UTC(),
	}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" && strings.ToLower(strings.TrimSpace(v)) != "null" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
