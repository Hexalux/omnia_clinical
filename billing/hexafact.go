package billing

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type PACClient struct {
	Mode            string // "simulation" | "hexafact" | "formas_digitales"
	AppEnv          string // "production" forbids simulation
	BaseURL         string
	APIToken        string
	FormasDigitales FormasDigitalesConfig
	HTTPClient      *http.Client
}

type StampRequest struct {
	IdempotencyKey  string         `json:"idempotency_key"`
	DocumentType    string         `json:"document_type"`              // I, E, P, T, N
	ComplementoTipo string         `json:"tipo_complemento,omitempty"` // "", "pagos", "carta_porte", "retenciones", "global"
	ComplementoData map[string]any `json:"complemento_data,omitempty"`
	XMLSellado      string         `json:"xml_sellado"`
	ReceiverRFC     string         `json:"receiver_rfc"`
	ReceiverName    string         `json:"receiver_name"`
	Total           float64        `json:"total"`
}

type StampResult struct {
	Mode             string    `json:"mode"`
	Provider         string    `json:"provider"`
	UUIDSAT          string    `json:"uuid_sat"`
	NoCertificadoSAT string    `json:"no_certificado_sat"`
	FechaTimbrado    time.Time `json:"fecha_timbrado"`
	SelloSAT         string    `json:"sello_sat"`
	XMLTimbrado      string    `json:"xml_timbrado"`
	RemoteDraftID    string    `json:"remote_draft_id,omitempty"`
	ComplementoTipo  string    `json:"tipo_complemento,omitempty"`
}

type CancelRequest struct {
	UUIDSAT          string `json:"uuid_sat"`
	Motivo           string `json:"motivo"` // 01, 02, 03, 04
	FolioSustitucion string `json:"folio_sustitucion,omitempty"`
	EmitterRFC       string `json:"-"`
	CertPEM          string `json:"-"`
	KeyPEM           string `json:"-"`
	KeyPass          string `json:"-"`
}

type CancelResult struct {
	Mode        string    `json:"mode"`
	Provider    string    `json:"provider"`
	UUIDSAT     string    `json:"uuid_sat"`
	Motivo      string    `json:"motivo"`
	Status      string    `json:"status"`
	CancelledAt time.Time `json:"cancelled_at"`
}

func NewPACClientFromEnv() *PACClient {
	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("PAC_MODE")))
	if mode == "" && appEnv != "production" {
		mode = "simulation"
	}
	return &PACClient{
		Mode:            mode,
		AppEnv:          appEnv,
		BaseURL:         strings.TrimRight(strings.TrimSpace(os.Getenv("HEXAFACT_BASE_URL")), "/"),
		APIToken:        strings.TrimSpace(os.Getenv("HEXAFACT_API_TOKEN")),
		FormasDigitales: FormasDigitalesConfigFromEnv(),
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func ValidateComplement(tipo string, data map[string]any) error {
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	if tipo == "" {
		return nil
	}
	switch tipo {
	case "pagos":
		if data == nil || data["fecha_pago"] == nil || data["monto"] == nil {
			return errors.New("complemento pagos requiere fecha_pago y monto")
		}
	case "carta_porte":
		if data == nil || data["ubicaciones"] == nil || data["mercancias"] == nil {
			return errors.New("complemento carta_porte requiere ubicaciones y mercancias")
		}
	case "retenciones":
		if data == nil || data["cve_retenc"] == nil || data["monto_tot_ret"] == nil {
			return errors.New("complemento retenciones requiere cve_retenc y monto_tot_ret")
		}
	case "global":
		if data == nil || data["periodicidad"] == nil || data["meses"] == nil || data["anio"] == nil {
			return errors.New("complemento global requiere periodicidad, meses y anio")
		}
	default:
		return fmt.Errorf("tipo_complemento no soportado: %s", tipo)
	}
	return nil
}

func (c *PACClient) Stamp(ctx context.Context, req StampRequest) (StampResult, error) {
	if strings.TrimSpace(req.XMLSellado) == "" {
		return StampResult{}, errors.New("xml_sellado es requerido para timbrar")
	}
	if err := ValidateComplement(req.ComplementoTipo, req.ComplementoData); err != nil {
		return StampResult{}, err
	}

	if c.Mode == "formas_digitales" {
		return c.stampFormasDigitales(ctx, req)
	}
	if c.Mode != "hexafact" {
		if strings.EqualFold(c.AppEnv, "production") {
			return StampResult{}, ErrSimulationNotAllowedInProd
		}
		uid, ts := StampSimulation()
		sum := sha256.Sum256([]byte(uid + "|" + req.XMLSellado))
		selloSAT := hex.EncodeToString(sum[:])
		tfd := fmt.Sprintf(`<tfd:TimbreFiscalDigital Version="1.1" UUID="%s" FechaTimbrado="%s" NoCertificadoSAT="00001000000504465028" SelloSAT="%s"/>`,
			uid, ts.Format("2006-01-02T15:04:05"), selloSAT)
		xmlOut := req.XMLSellado + "\n<!-- " + tfd + " -->"
		return StampResult{
			Mode:             "simulation",
			Provider:         "omnia-pac-sim",
			UUIDSAT:          uid,
			NoCertificadoSAT: "00001000000504465028",
			FechaTimbrado:    ts,
			SelloSAT:         selloSAT,
			XMLTimbrado:      xmlOut,
			ComplementoTipo:  req.ComplementoTipo,
		}, nil
	}

	if c.BaseURL == "" {
		return StampResult{}, errors.New("HEXAFACT_BASE_URL no configurado")
	}

	body, err := json.Marshal(req)
	if err != nil {
		return StampResult{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/v4/cfdi/stamp", bytes.NewReader(body))
	if err != nil {
		return StampResult{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if c.APIToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIToken)
	}
	if req.IdempotencyKey != "" {
		httpReq.Header.Set("Idempotency-Key", req.IdempotencyKey)
	}

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return StampResult{}, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return StampResult{}, fmt.Errorf("hexafact stamp error (%d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		UUIDSAT          string `json:"uuid_sat"`
		NoCertificadoSAT string `json:"no_certificado_sat"`
		FechaTimbrado    string `json:"fecha_timbrado"`
		SelloSAT         string `json:"sello_sat"`
		XMLTimbrado      string `json:"xml_timbrado"`
		RemoteDraftID    string `json:"remote_draft_id"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return StampResult{}, err
	}
	ts, err := time.Parse(time.RFC3339, parsed.FechaTimbrado)
	if err != nil {
		ts = time.Now().UTC()
	}
	return StampResult{
		Mode:             "hexafact",
		Provider:         "hexafact",
		UUIDSAT:          parsed.UUIDSAT,
		NoCertificadoSAT: parsed.NoCertificadoSAT,
		FechaTimbrado:    ts,
		SelloSAT:         parsed.SelloSAT,
		XMLTimbrado:      parsed.XMLTimbrado,
		RemoteDraftID:    parsed.RemoteDraftID,
		ComplementoTipo:  req.ComplementoTipo,
	}, nil
}

func (c *PACClient) Cancel(ctx context.Context, req CancelRequest) (CancelResult, error) {
	if strings.TrimSpace(req.UUIDSAT) == "" {
		return CancelResult{}, errors.New("uuid_sat es requerido")
	}
	switch req.Motivo {
	case "01", "02", "03", "04":
	default:
		return CancelResult{}, errors.New("motivo SAT debe ser 01, 02, 03 o 04")
	}
	if req.Motivo == "01" && strings.TrimSpace(req.FolioSustitucion) == "" {
		return CancelResult{}, errors.New("motivo 01 requiere folio_sustitucion")
	}

	if c.Mode == "formas_digitales" {
		return c.cancelFormasDigitales(ctx, req, req.EmitterRFC, req.CertPEM, req.KeyPEM, req.KeyPass)
	}
	if c.Mode != "hexafact" {
		if strings.EqualFold(c.AppEnv, "production") {
			return CancelResult{}, ErrSimulationNotAllowedInProd
		}
		return CancelResult{
			Mode:        "simulation",
			Provider:    "omnia-pac-sim",
			UUIDSAT:     req.UUIDSAT,
			Motivo:      req.Motivo,
			Status:      "cancelled",
			CancelledAt: time.Now().UTC(),
		}, nil
	}

	if c.BaseURL == "" {
		return CancelResult{}, errors.New("HEXAFACT_BASE_URL no configurado")
	}
	body, err := json.Marshal(req)
	if err != nil {
		return CancelResult{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/v4/cfdi/cancel", bytes.NewReader(body))
	if err != nil {
		return CancelResult{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIToken)
	}
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return CancelResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CancelResult{}, fmt.Errorf("hexafact cancel error (%d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return CancelResult{
		Mode:        "hexafact",
		Provider:    "hexafact",
		UUIDSAT:     req.UUIDSAT,
		Motivo:      req.Motivo,
		Status:      "cancelled",
		CancelledAt: time.Now().UTC(),
	}, nil
}
