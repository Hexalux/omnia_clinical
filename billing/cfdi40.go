package billing

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"app/models"
)

type Concept struct {
	ClaveProdServ string
	ClaveUnidad   string
	Descripcion   string
	Cantidad      int64
	ValorUnitario int64 // cents
}

type CSDMetadata struct {
	NoCertificado string
	CertBase64    string
	CertPEM       string
	ValidoDesde   time.Time
	ValidoHasta   time.Time
}

type cfdiComprobante struct {
	XMLName           xml.Name       `xml:"cfdi:Comprobante"`
	XmlnsCFDI         string         `xml:"xmlns:cfdi,attr"`
	XmlnsXSI          string         `xml:"xmlns:xsi,attr,omitempty"`
	SchemaLocation    string         `xml:"xsi:schemaLocation,attr,omitempty"`
	Version           string         `xml:"Version,attr"`
	Serie             string         `xml:"Serie,attr,omitempty"`
	Folio             string         `xml:"Folio,attr,omitempty"`
	Fecha             string         `xml:"Fecha,attr"`
	Sello             string         `xml:"Sello,attr,omitempty"`
	FormaPago         string         `xml:"FormaPago,attr"`
	NoCertificado     string         `xml:"NoCertificado,attr,omitempty"`
	Certificado       string         `xml:"Certificado,attr,omitempty"`
	SubTotal          string         `xml:"SubTotal,attr"`
	Moneda            string         `xml:"Moneda,attr"`
	Total             string         `xml:"Total,attr"`
	TipoDeComprobante string         `xml:"TipoDeComprobante,attr"`
	Exportacion       string         `xml:"Exportacion,attr"`
	MetodoPago        string         `xml:"MetodoPago,attr"`
	LugarExpedicion   string         `xml:"LugarExpedicion,attr"`
	Emisor            cfdiEmisor     `xml:"cfdi:Emisor"`
	Receptor          cfdiReceptor   `xml:"cfdi:Receptor"`
	Conceptos         cfdiConceptos  `xml:"cfdi:Conceptos"`
	Impuestos         *cfdiImpuestos `xml:"cfdi:Impuestos,omitempty"`
}

type cfdiEmisor struct {
	RFC           string `xml:"Rfc,attr"`
	Nombre        string `xml:"Nombre,attr"`
	RegimenFiscal string `xml:"RegimenFiscal,attr"`
}

type cfdiReceptor struct {
	RFC                     string `xml:"Rfc,attr"`
	Nombre                  string `xml:"Nombre,attr"`
	DomicilioFiscalReceptor string `xml:"DomicilioFiscalReceptor,attr"`
	RegimenFiscalReceptor   string `xml:"RegimenFiscalReceptor,attr"`
	UsoCFDI                 string `xml:"UsoCFDI,attr"`
}

type cfdiConceptos struct {
	Items []cfdiConcepto `xml:"cfdi:Concepto"`
}

type cfdiConcepto struct {
	ClaveProdServ string                 `xml:"ClaveProdServ,attr"`
	Cantidad      string                 `xml:"Cantidad,attr"`
	ClaveUnidad   string                 `xml:"ClaveUnidad,attr"`
	Descripcion   string                 `xml:"Descripcion,attr"`
	ValorUnitario string                 `xml:"ValorUnitario,attr"`
	Importe       string                 `xml:"Importe,attr"`
	ObjetoImp     string                 `xml:"ObjetoImp,attr"`
	Impuestos     *cfdiConceptoImpuestos `xml:"cfdi:Impuestos,omitempty"`
}

type cfdiConceptoImpuestos struct {
	Traslados cfdiConceptoTraslados `xml:"cfdi:Traslados"`
}

type cfdiConceptoTraslados struct {
	Items []cfdiTraslado `xml:"cfdi:Traslado"`
}

type cfdiImpuestos struct {
	TotalImpuestosTrasladados string         `xml:"TotalImpuestosTrasladados,attr"`
	Traslados                 cfdiTraslados  `xml:"cfdi:Traslados"`
}

type cfdiTraslados struct {
	Items []cfdiTraslado `xml:"cfdi:Traslado"`
}

type cfdiTraslado struct {
	Base       string `xml:"Base,attr"`
	Impuesto   string `xml:"Impuesto,attr"`
	TipoFactor string `xml:"TipoFactor,attr"`
	TasaOCuota string `xml:"TasaOCuota,attr"`
	Importe    string `xml:"Importe,attr"`
}

func formatCents(c int64) string {
	return fmt.Sprintf("%.2f", float64(c)/100.0)
}

// ParseCertificate parses a SAT CSD .cer (PEM, raw DER, or Base64 DER) and extracts
// the 20-character NoCertificado, single-line Base64 DER Certificado, PEM, and validity window.
func ParseCertificate(input string) (CSDMetadata, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return CSDMetadata{}, errors.New("cfdi: certificado CSD vacío")
	}

	var der []byte
	if strings.Contains(trimmed, "-----BEGIN") {
		block, _ := pem.Decode([]byte(trimmed))
		if block == nil {
			return CSDMetadata{}, errors.New("cfdi: certificado PEM inválido")
		}
		der = block.Bytes
	} else {
		clean := strings.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, trimmed)
		decoded, err := base64.StdEncoding.DecodeString(clean)
		if err != nil {
			der = []byte(trimmed)
		} else {
			der = decoded
		}
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return CSDMetadata{}, fmt.Errorf("cfdi: certificado X.509 inválido: %w", err)
	}

	serialBytes := cert.SerialNumber.Bytes()
	noCert := string(serialBytes)
	isASCII := len(serialBytes) > 0
	for _, b := range serialBytes {
		if b < '0' || b > '9' {
			isASCII = false
			break
		}
	}
	if !isASCII {
		noCert = fmt.Sprintf("%020s", cert.SerialNumber.Text(10))
		if len(noCert) > 20 {
			noCert = noCert[len(noCert)-20:]
		}
	}

	certPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: cert.Raw,
	}))

	return CSDMetadata{
		NoCertificado: noCert,
		CertBase64:    base64.StdEncoding.EncodeToString(cert.Raw),
		CertPEM:       strings.TrimSpace(certPEM),
		ValidoDesde:   cert.NotBefore.UTC(),
		ValidoHasta:   cert.NotAfter.UTC(),
	}, nil
}

// NormalizePrivateKeyPEM validates that privateKeyPEM is a parseable RSA PKCS#1 or PKCS#8 PEM key.
func NormalizePrivateKeyPEM(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("cfdi: llave privada CSD vacía")
	}
	block, _ := pem.Decode([]byte(trimmed))
	if block == nil {
		// Try Base64-encoded DER PKCS#8/PKCS#1
		clean := strings.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, trimmed)
		der, err := base64.StdEncoding.DecodeString(clean)
		if err != nil {
			return "", errors.New("cfdi: la llave privada CSD debe estar en formato PEM sin cifrar (PKCS#8/PKCS#1)")
		}
		if _, err := parseRSAPrivateKeyDER(der); err != nil {
			return "", err
		}
		return strings.TrimSpace(string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))), nil
	}
	if _, err := parseRSAPrivateKeyDER(block.Bytes); err != nil {
		return "", err
	}
	return trimmed, nil
}

func parseRSAPrivateKeyDER(der []byte) (*rsa.PrivateKey, error) {
	if k, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		rsaKey, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("cfdi: la llave CSD no es RSA")
		}
		return rsaKey, nil
	}
	if k, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return k, nil
	}
	return nil, errors.New("cfdi: no se pudo leer la llave RSA (si tu .key del SAT está cifrada con contraseña, conviértela primero con: openssl pkcs8 -inform DER -in llave.key -passin pass:TU_PASS -out llave.pem)")
}

func BuildCadenaOriginal(profile models.FiscalProfile, inv models.CfdiInvoice, concept Concept, fecha string) string {
	return BuildCadenaOriginalWithCert(profile, inv, concept, fecha, "")
}

func BuildCadenaOriginalWithCert(profile models.FiscalProfile, inv models.CfdiInvoice, concept Concept, fecha, noCertificado string) string {
	objetoImp := "01"
	if inv.TaxCents > 0 {
		objetoImp = "02"
	}

	parts := []string{"4.0"}
	if inv.Serie != "" {
		parts = append(parts, inv.Serie)
	}
	if inv.Folio > 0 {
		parts = append(parts, fmt.Sprintf("%d", inv.Folio))
	}
	parts = append(parts, fecha, inv.FormaPago)
	if noCertificado != "" {
		parts = append(parts, noCertificado)
	}
	parts = append(parts,
		formatCents(inv.SubtotalCents), "MXN", formatCents(inv.TotalCents),
		"I", "01", inv.MetodoPago, profile.PostalCode,
		profile.RFC, profile.LegalName, profile.TaxRegime,
		inv.ReceptorRFC, inv.ReceptorName, inv.ReceptorZip, inv.ReceptorRegime, inv.UsoCFDI,
		concept.ClaveProdServ, fmt.Sprintf("%d", concept.Cantidad), concept.ClaveUnidad,
		concept.Descripcion, formatCents(concept.ValorUnitario), formatCents(inv.SubtotalCents), objetoImp,
	)

	if inv.TaxCents > 0 {
		tasa := "0.160000"
		parts = append(parts,
			formatCents(inv.SubtotalCents), "002", "Tasa", tasa, formatCents(inv.TaxCents),
			formatCents(inv.SubtotalCents), "002", "Tasa", tasa, formatCents(inv.TaxCents),
			formatCents(inv.TaxCents),
		)
	}

	return "||" + strings.Join(parts, "|") + "||"
}

func BuildXML(profile models.FiscalProfile, inv models.CfdiInvoice, concept Concept, fecha, sello string) (string, error) {
	return BuildXMLWithCert(profile, inv, concept, fecha, sello, "", "")
}

func BuildXMLWithCert(profile models.FiscalProfile, inv models.CfdiInvoice, concept Concept, fecha, sello, noCertificado, certBase64 string) (string, error) {
	objetoImp := "01"
	var concImp *cfdiConceptoImpuestos
	var rootImp *cfdiImpuestos
	if inv.TaxCents > 0 {
		objetoImp = "02"
		traslado := cfdiTraslado{
			Base:       formatCents(inv.SubtotalCents),
			Impuesto:   "002",
			TipoFactor: "Tasa",
			TasaOCuota: "0.160000",
			Importe:    formatCents(inv.TaxCents),
		}
		concImp = &cfdiConceptoImpuestos{
			Traslados: cfdiConceptoTraslados{Items: []cfdiTraslado{traslado}},
		}
		rootImp = &cfdiImpuestos{
			TotalImpuestosTrasladados: formatCents(inv.TaxCents),
			Traslados:                 cfdiTraslados{Items: []cfdiTraslado{traslado}},
		}
	}

	doc := cfdiComprobante{
		XmlnsCFDI:         "http://www.sat.gob.mx/cfd/4",
		XmlnsXSI:          "http://www.w3.org/2001/XMLSchema-instance",
		SchemaLocation:    "http://www.sat.gob.mx/cfd/4 http://www.sat.gob.mx/sitio_internet/cfd/4/cfdv40.xsd",
		Version:           "4.0",
		Serie:             inv.Serie,
		Folio:             fmt.Sprintf("%d", inv.Folio),
		Fecha:             fecha,
		Sello:             sello,
		FormaPago:         inv.FormaPago,
		NoCertificado:     noCertificado,
		Certificado:       certBase64,
		SubTotal:          formatCents(inv.SubtotalCents),
		Moneda:            "MXN",
		Total:             formatCents(inv.TotalCents),
		TipoDeComprobante: "I",
		Exportacion:       "01",
		MetodoPago:        inv.MetodoPago,
		LugarExpedicion:   profile.PostalCode,
		Emisor: cfdiEmisor{
			RFC:           profile.RFC,
			Nombre:        profile.LegalName,
			RegimenFiscal: profile.TaxRegime,
		},
		Receptor: cfdiReceptor{
			RFC:                     inv.ReceptorRFC,
			Nombre:                  inv.ReceptorName,
			DomicilioFiscalReceptor: inv.ReceptorZip,
			RegimenFiscalReceptor:   inv.ReceptorRegime,
			UsoCFDI:                 inv.UsoCFDI,
		},
		Conceptos: cfdiConceptos{
			Items: []cfdiConcepto{
				{
					ClaveProdServ: concept.ClaveProdServ,
					Cantidad:      fmt.Sprintf("%d", concept.Cantidad),
					ClaveUnidad:   concept.ClaveUnidad,
					Descripcion:   concept.Descripcion,
					ValorUnitario: formatCents(concept.ValorUnitario),
					Importe:       formatCents(inv.SubtotalCents),
					ObjetoImp:     objetoImp,
					Impuestos:     concImp,
				},
			},
		},
		Impuestos: rootImp,
	}

	raw, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", err
	}
	return xml.Header + string(raw), nil
}

func SignRSA(cadenaOriginal string, privateKeyPEM []byte) (string, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return "", errors.New("cfdi: PEM privado inválido")
	}

	rsaKey, err := parseRSAPrivateKeyDER(block.Bytes)
	if err != nil {
		return "", err
	}

	digest := sha256.Sum256([]byte(cadenaOriginal))
	sig, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func StampSimulation() (string, time.Time) {
	return strings.ToUpper(uuid.NewString()), time.Now().UTC()
}
