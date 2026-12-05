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

type cfdiComprobante struct {
	XMLName           xml.Name      `xml:"cfdi:Comprobante"`
	XmlnsCFDI         string        `xml:"xmlns:cfdi,attr"`
	Version           string        `xml:"Version,attr"`
	Serie             string        `xml:"Serie,attr"`
	Folio             string        `xml:"Folio,attr"`
	Fecha             string        `xml:"Fecha,attr"`
	FormaPago         string        `xml:"FormaPago,attr"`
	SubTotal          string        `xml:"SubTotal,attr"`
	Moneda            string        `xml:"Moneda,attr"`
	Total             string        `xml:"Total,attr"`
	TipoDeComprobante string        `xml:"TipoDeComprobante,attr"`
	Exportacion       string        `xml:"Exportacion,attr"`
	MetodoPago        string        `xml:"MetodoPago,attr"`
	LugarExpedicion   string        `xml:"LugarExpedicion,attr"`
	Sello             string        `xml:"Sello,attr,omitempty"`
	Emisor            cfdiEmisor    `xml:"cfdi:Emisor"`
	Receptor          cfdiReceptor  `xml:"cfdi:Receptor"`
	Conceptos         cfdiConceptos `xml:"cfdi:Conceptos"`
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
	ClaveProdServ string `xml:"ClaveProdServ,attr"`
	Cantidad      string `xml:"Cantidad,attr"`
	ClaveUnidad   string `xml:"ClaveUnidad,attr"`
	Descripcion   string `xml:"Descripcion,attr"`
	ValorUnitario string `xml:"ValorUnitario,attr"`
	Importe       string `xml:"Importe,attr"`
	ObjetoImp     string `xml:"ObjetoImp,attr"`
}

func formatCents(c int64) string {
	return fmt.Sprintf("%.2f", float64(c)/100.0)
}

func BuildCadenaOriginal(profile models.FiscalProfile, inv models.CfdiInvoice, concept Concept, fecha string) string {
	parts := []string{
		"4.0", inv.Serie, fmt.Sprintf("%d", inv.Folio), fecha, inv.FormaPago,
		formatCents(inv.SubtotalCents), "MXN", formatCents(inv.TotalCents),
		"I", "01", inv.MetodoPago, profile.PostalCode,
		profile.RFC, profile.LegalName, profile.TaxRegime,
		inv.ReceptorRFC, inv.ReceptorName, inv.ReceptorZip, inv.ReceptorRegime, inv.UsoCFDI,
		concept.ClaveProdServ, fmt.Sprintf("%d", concept.Cantidad), concept.ClaveUnidad,
		concept.Descripcion, formatCents(concept.ValorUnitario), formatCents(inv.SubtotalCents), "02",
	}
	return "||" + strings.Join(parts, "|") + "||"
}

func BuildXML(profile models.FiscalProfile, inv models.CfdiInvoice, concept Concept, fecha, sello string) (string, error) {
	doc := cfdiComprobante{
		XmlnsCFDI:         "http://www.sat.gob.mx/cfd/4",
		Version:           "4.0",
		Serie:             inv.Serie,
		Folio:             fmt.Sprintf("%d", inv.Folio),
		Fecha:             fecha,
		FormaPago:         inv.FormaPago,
		SubTotal:          formatCents(inv.SubtotalCents),
		Moneda:            "MXN",
		Total:             formatCents(inv.TotalCents),
		TipoDeComprobante: "I",
		Exportacion:       "01",
		MetodoPago:        inv.MetodoPago,
		LugarExpedicion:   profile.PostalCode,
		Sello:             sello,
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
					ObjetoImp:     "02",
				},
			},
		},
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

	var rsaKey *rsa.PrivateKey
	if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		var ok bool
		rsaKey, ok = k.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("cfdi: la llave CSD no es RSA")
		}
	} else if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		rsaKey = k
	} else {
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
