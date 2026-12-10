package billing

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"app/models"
)

func generateTestCSD(t *testing.T) (cerPEM string, cerB64 string, keyPEM string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa generate: %v", err)
	}
	serial := new(big.Int).SetBytes([]byte("30001000000500003416"))
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "CLINICA PRUEBA SA DE CV"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	cerPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	cerB64 = base64.StdEncoding.EncodeToString(der)
	keyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))
	return cerPEM, cerB64, keyPEM
}

func TestCSDSealAndFormasDigitalesFlow(t *testing.T) {
	cerPEM, cerB64, keyPEM := generateTestCSD(t)

	metaFromPEM, err := ParseCertificate(cerPEM)
	if err != nil {
		t.Fatalf("ParseCertificate PEM: %v", err)
	}
	if metaFromPEM.NoCertificado != "30001000000500003416" {
		t.Fatalf("expected 20-digit SAT NoCertificado, got %q", metaFromPEM.NoCertificado)
	}
	metaFromB64, err := ParseCertificate(cerB64)
	if err != nil || metaFromB64.NoCertificado != metaFromPEM.NoCertificado {
		t.Fatalf("ParseCertificate Base64 DER mismatch: err=%v got=%q", err, metaFromB64.NoCertificado)
	}
	if _, err := NormalizePrivateKeyPEM(keyPEM); err != nil {
		t.Fatalf("NormalizePrivateKeyPEM: %v", err)
	}

	profile := models.FiscalProfile{
		RFC:        "EKU9003173C9",
		LegalName:  "ESCUELA KEMPER URGATE",
		TaxRegime:  "601",
		PostalCode: "42501",
	}
	inv := models.CfdiInvoice{
		Serie:          "A",
		Folio:          101,
		FormaPago:      "03",
		MetodoPago:     "PUE",
		ReceptorRFC:    "XAXX010101000",
		ReceptorName:   "PUBLICO EN GENERAL",
		ReceptorZip:    "42501",
		ReceptorRegime: "616",
		UsoCFDI:        "S01",
		SubtotalCents:  100000,
		TaxCents:       16000,
		TotalCents:     116000,
	}
	concept := Concept{
		ClaveProdServ: "85121600",
		ClaveUnidad:   "E48",
		Descripcion:   "Consulta médica especializada",
		Cantidad:      1,
		ValorUnitario: 100000,
	}
	fecha := "2026-12-10T12:00:00"
	cadena := BuildCadenaOriginalWithCert(profile, inv, concept, fecha, metaFromPEM.NoCertificado)
	sello, err := SignRSA(cadena, []byte(keyPEM))
	if err != nil || sello == "" {
		t.Fatalf("SignRSA failed: %v", err)
	}
	xmlSigned, err := BuildXMLWithCert(profile, inv, concept, fecha, sello, metaFromPEM.NoCertificado, metaFromPEM.CertBase64)
	if err != nil {
		t.Fatalf("BuildXMLWithCert: %v", err)
	}
	for _, want := range []string{`NoCertificado="30001000000500003416"`, `Sello="` + sello + `"`, `ObjetoImp="02"`, `TotalImpuestosTrasladados="160.00"`} {
		if !strings.Contains(xmlSigned, want) {
			t.Fatalf("signed XML missing %q", want)
		}
	}

	var sawStamp, sawCancel bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		if strings.Contains(body, "TimbrarCFDIV2") {
			if !strings.Contains(body, `NoCertificado="30001000000500003416"`) || !strings.Contains(body, sello) {
				t.Errorf("TimbrarCFDIV2 did not receive signed XML")
			}
			sawStamp = true
			_, _ = w.Write([]byte(`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><TimbrarCFDIV2Response><return><xmlTimbrado><![CDATA[<cfdi:Comprobante Version="4.0" Sello="ABC"><tfd:TimbreFiscalDigital UUID="12345678-1234-4123-8123-1234567890AB" SelloSAT="SATSEAL99"/></cfdi:Comprobante>]]></xmlTimbrado></return></TimbrarCFDIV2Response></soap:Body></soap:Envelope>`))
			return
		}
		if strings.Contains(body, "Cancelacion40_1") {
			if !strings.Contains(body, "<rfcEmisor>EKU9003173C9</rfcEmisor>") || !strings.Contains(body, "<password>csd-pass-123</password>") {
				t.Errorf("Cancelacion40_1 missing emitter RFC or CSD password")
			}
			sawCancel = true
			_, _ = w.Write([]byte(`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><Cancelacion40_1Response><return><estatus>201</estatus></return></Cancelacion40_1Response></soap:Body></soap:Envelope>`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	pac := &PACClient{
		Mode:   "formas_digitales",
		AppEnv: "production",
		FormasDigitales: FormasDigitalesConfig{
			User:      "fd_user",
			Password:  "fd_pass",
			StampURL:  srv.URL,
			CancelURL: srv.URL,
		},
		HTTPClient: srv.Client(),
	}

	stamped, err := pac.Stamp(context.Background(), StampRequest{DocumentType: "I", XMLSellado: xmlSigned})
	if err != nil {
		t.Fatalf("pac.Stamp failed: %v", err)
	}
	if !sawStamp || stamped.UUIDSAT != "12345678-1234-4123-8123-1234567890AB" {
		t.Fatalf("unexpected stamp result: %+v", stamped)
	}

	cancelled, err := pac.Cancel(context.Background(), CancelRequest{
		UUIDSAT:    stamped.UUIDSAT,
		Motivo:     "02",
		EmitterRFC: profile.RFC,
		CertPEM:    cerPEM,
		KeyPEM:     keyPEM,
		KeyPass:    "csd-pass-123",
	})
	if err != nil || !sawCancel || cancelled.Status != "cancelled" {
		t.Fatalf("pac.Cancel failed: err=%v sawCancel=%v res=%+v", err, sawCancel, cancelled)
	}

	htmlOut, err := RenderCFDIHTML(CFDIPrintData{
		Serie:         "A",
		Folio:         "101",
		UUIDSAT:       stamped.UUIDSAT,
		Status:        "stamped",
		EmitterRFC:    profile.RFC,
		EmitterName:   profile.LegalName,
		ReceiverRFC:   inv.ReceptorRFC,
		ReceiverName:  inv.ReceptorName,
		SubTotal:      "1000.00",
		Tax:           "160.00",
		Total:         "1160.00",
		SelloEmisor:   sello,
		NoCertificado: metaFromPEM.NoCertificado,
	})
	if err != nil || !strings.Contains(htmlOut, stamped.UUIDSAT) || !strings.Contains(htmlOut, "verificacfdi.facturaelectronica.sat.gob.mx") {
		t.Fatalf("RenderCFDIHTML invalid: err=%v", err)
	}
}
