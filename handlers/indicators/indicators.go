package indicators

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/legal"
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

func parseDateRange(r *web.Request) (time.Time, time.Time) {
	now := time.Now().UTC()
	to := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	from := to.AddDate(0, 0, -29)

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
	if to.Before(from) {
		to = from
	}
	return from, to
}

func isSuperAdmin(u *models.User) bool {
	if u == nil {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	return role == "superadmin" || role == "super_admin"
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	from, to := parseDateRange(r)

	clinicKPIs := actions.GetClinicIndicators(r, tenant.ID, from, to)

	var saasKPIs *actions.PlatformSaaSIndicators
	if isSuperAdmin(user) {
		k := actions.GetPlatformSaaSIndicators(r, from, to)
		saasKPIs = &k
	}

	return inertia.Render("Indicators/Index", inertia.Props{
		"clinic_kpis":     clinicKPIs,
		"saas_kpis":       saasKPIs,
		"is_on_premise":   legal.IsOnPremise(),
		"is_super_admin":  isSuperAdmin(user),
		"deployment_mode": legal.LoadConfig().DeploymentMode,
	})
}

func PlatformIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !isSuperAdmin(user) {
		return web.Abort(http.StatusForbidden)
	}
	from, to := parseDateRange(r)
	saas := actions.GetPlatformSaaSIndicators(r, from, to)

	return inertia.Render("Indicators/Index", inertia.Props{
		"clinic_kpis":     actions.ClinicIndicators{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")},
		"saas_kpis":       &saas,
		"is_on_premise":   legal.IsOnPremise(),
		"is_super_admin":  true,
		"deployment_mode": legal.LoadConfig().DeploymentMode,
	})
}

func ExportCSV(r *web.Request) *web.Response {
	if _, inSupport := support.FromContext(r); inSupport {
		return web.Abort(http.StatusForbidden)
	}
	tenant, _ := tenancy.FromContext(r)
	from, to := parseDateRange(r)
	kpi := actions.GetClinicIndicators(r, tenant.ID, from, to)

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Sección", "Concepto", "Valor 1", "Valor 2", "Valor 3"})
	_ = w.Write([]string{"Agenda", "Citas agendadas / atendidas / % asistencia", strconv.Itoa(kpi.CitasAgendadas), strconv.Itoa(kpi.CitasAtendidas), fmt.Sprintf("%.1f%%", kpi.TasaAsistenciaPct)})
	_ = w.Write([]string{"Agenda", "No-show / Canceladas / Confirmadas WhatsApp", strconv.Itoa(kpi.CitasNoShow), strconv.Itoa(kpi.CitasCanceladas), strconv.Itoa(kpi.ConfirmadasWhatsApp)})
	_ = w.Write([]string{"Cobros", "Ventas POS / Total MXN / Ticket promedio", strconv.Itoa(kpi.VentasPOSCount), fmt.Sprintf("%.2f", kpi.VentasPOSTotalMXN), fmt.Sprintf("%.2f", kpi.TicketPromedioMXN)})
	_ = w.Write([]string{"Farmacia", "Recetas electrónicas / Solicitadas / Surtidas", strconv.Itoa(kpi.RecetasElectronicas), strconv.Itoa(kpi.RecetasSolicitadas), strconv.Itoa(kpi.RecetasSurtidas)})
	_ = w.Write([]string{"Compras", "Órdenes totales / Entregadas / Monto MXN", strconv.Itoa(kpi.ComprasOrdenesTotal), strconv.Itoa(kpi.ComprasEntregadas), fmt.Sprintf("%.2f", kpi.ComprasMontoTotalMXN)})
	for _, d := range kpi.PorDoctor {
		_ = w.Write([]string{"Por Médico", csvText(d.DoctorName), strconv.Itoa(d.CitasTotales), strconv.Itoa(d.CitasAtendidas), fmt.Sprintf("%.1f%%", d.AsistenciaPct)})
	}
	for _, c := range kpi.PorConsultorio {
		_ = w.Write([]string{"Por Consultorio", csvText(c.ConsultorioName), strconv.Itoa(c.CitasTotales), strconv.Itoa(c.CitasAtendidas), fmt.Sprintf("%.1f%%", c.AsistenciaPct)})
	}
	for _, a := range kpi.Almacenes {
		_ = w.Write([]string{"Inventario " + strings.ToUpper(a.Tipo), csvText(a.Nombre), strconv.Itoa(a.Unidades), fmt.Sprintf("%.2f", a.ValorEstimadoMXN), strconv.Itoa(a.PorCaducar30Dias) + " por caducar"})
	}
	w.Flush()

	filename := fmt.Sprintf("indicadores-omnia-%s-a-%s.csv", kpi.From, kpi.To)
	resp := web.Attachment(filename, bytes.NewReader(buf.Bytes()))
	resp.Header.Set("Content-Type", "text/csv; charset=utf-8")
	return resp
}
