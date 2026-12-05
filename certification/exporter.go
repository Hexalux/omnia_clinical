package certification

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
	"time"
)

type DgisRecord struct {
	EvaluationID int64          `json:"evaluation_id" xml:"evaluation_id"`
	PatientID    int64          `json:"patient_id" xml:"patient_id"`
	CLUES        string         `json:"clues" xml:"clues"`
	CIE10        string         `json:"cie10" xml:"cie10"`
	OccurredAt   string         `json:"occurred_at" xml:"occurred_at"`
	Payload      map[string]any `json:"payload" xml:"-"`
}

type ExportOutput struct {
	Folio    string `json:"folio"`
	FileName string `json:"file_name"`
	Format   string `json:"format"`
	Count    int    `json:"count"`
	SHA256   string `json:"sha256"`
	Content  string `json:"content"`
}

type xmlBatch struct {
	XMLName   xml.Name     `xml:"LoteDGIS"`
	Folio     string       `xml:"folio,attr"`
	Guia      string       `xml:"guia,attr"`
	Generated string       `xml:"generado_en,attr"`
	Records   []DgisRecord `xml:"Registro"`
}

func RenderDgisBatch(guiaTipo, formato string, records []DgisRecord) (ExportOutput, error) {
	if len(records) == 0 {
		return ExportOutput{}, fmt.Errorf("no existen evaluaciones para generar el lote DGIS")
	}

	folio := fmt.Sprintf("DGIS-%s-%s", strings.ToUpper(guiaTipo), time.Now().UTC().Format("20060102150405"))
	var content string
	var ext string

	switch formato {
	case "txt_pipe":
		ext = "txt"
		var b strings.Builder
		b.WriteString("FOLIO|GUIA|EVALUACION_ID|PACIENTE_ID|CLUES|CIE10|FECHA\n")
		for _, rec := range records {
			b.WriteString(fmt.Sprintf("%s|%s|%d|%d|%s|%s|%s\n",
				folio, guiaTipo, rec.EvaluationID, rec.PatientID, rec.CLUES, rec.CIE10, rec.OccurredAt))
		}
		content = b.String()

	case "json":
		ext = "json"
		raw, err := json.MarshalIndent(map[string]any{
			"folio":       folio,
			"guia":        guiaTipo,
			"generado_en": time.Now().UTC().Format(time.RFC3339),
			"registros":   records,
		}, "", "  ")
		if err != nil {
			return ExportOutput{}, err
		}
		content = string(raw)

	case "xml":
		ext = "xml"
		raw, err := xml.MarshalIndent(xmlBatch{
			Folio:     folio,
			Guia:      guiaTipo,
			Generated: time.Now().UTC().Format(time.RFC3339),
			Records:   records,
		}, "", "  ")
		if err != nil {
			return ExportOutput{}, err
		}
		content = xml.Header + string(raw)

	default:
		return ExportOutput{}, fmt.Errorf("formato DGIS no soportado: %s", formato)
	}

	sum := sha256.Sum256([]byte(content))
	return ExportOutput{
		Folio:    folio,
		FileName: folio + "." + ext,
		Format:   formato,
		Count:    len(records),
		SHA256:   hex.EncodeToString(sum[:]),
		Content:  content,
	}, nil
}
