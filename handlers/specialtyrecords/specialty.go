package specialtyrecords

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/support"
	"app/tenancy"
)

func csvText(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.GetPatientDetail(r, tenant.ID, pacienteID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	specialtyKey := strings.ToLower(strings.TrimSpace(r.FormValue("specialty_key")))
	payload := map[string]any{}
	if raw := strings.TrimSpace(r.FormValue("payload_json")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			inertia.Flash(r, "toast", "El formato de datos de la plantilla de especialidad no es JSON válido.")
			return web.Invalid("payload_json", "payload_json inválido")
		}
	}

	rec, err := actions.CreateSpecialtyRecord(r, actions.CreateSpecialtyRecordInput{
		TenantID:         tenant.ID,
		PacienteID:       pacienteID,
		AuthorUserID:     user.ID,
		SpecialtyKey:     specialtyKey,
		DiagnosticoCIE10: r.FormValue("diagnostico_cie10"),
		Payload:          payload,
		Summary:          r.FormValue("summary"),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}

	inertia.Flash(r, "toast", "Registro de especialidad ("+rec.NormaRef+") guardado con sello SHA-256.")
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
}

func ExportSUIVE1CSV(r *web.Request) *web.Response {
	if _, inSupport := support.FromContext(r); inSupport {
		return web.Abort(http.StatusForbidden)
	}
	tenant, _ := tenancy.FromContext(r)
	now := time.Now().UTC()
	to := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	from := to.AddDate(0, 0, -6)

	q := r.URL.Query()
	if raw := strings.TrimSpace(q.Get("from")); raw != "" {
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			from = t.UTC()
		}
	}
	if raw := strings.TrimSpace(q.Get("to")); raw != "" {
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			to = t.UTC()
		}
	}

	rows := actions.GenerateSUIVE1Report(r, tenant.ID, from, to)

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"CLUES", "CIE-10", "Total", "Masculino", "Femenino",
		"<1", "1-4", "5-9", "10-14", "15-19", "20-24", "25-44", "45-49", "50-59", "60-64", "65+", "Ignorado",
	})
	for _, row := range rows {
		_ = w.Write([]string{
			csvText(row.CLUES), csvText(row.CIE10), strconv.Itoa(row.Total), strconv.Itoa(row.Masculino), strconv.Itoa(row.Femenino),
			strconv.Itoa(row.Menor1), strconv.Itoa(row.De1a4), strconv.Itoa(row.De5a9), strconv.Itoa(row.De10a14),
			strconv.Itoa(row.De15a19), strconv.Itoa(row.De20a24), strconv.Itoa(row.De25a44), strconv.Itoa(row.De45a49),
			strconv.Itoa(row.De50a59), strconv.Itoa(row.De60a64), strconv.Itoa(row.De65yMas), strconv.Itoa(row.Ignorado),
		})
	}
	w.Flush()

	filename := fmt.Sprintf("SUIVE-1-%s-a-%s.csv", from.Format("2006-01-02"), to.Format("2006-01-02"))
	resp := web.Attachment(filename, bytes.NewReader(buf.Bytes()))
	resp.Header.Set("Content-Type", "text/csv; charset=utf-8")
	return resp
}
