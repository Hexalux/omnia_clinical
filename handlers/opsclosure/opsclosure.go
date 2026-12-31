package opsclosure

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/clinicalpdf"
	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

type PunchInput struct {
	EmpleadoID int64  `json:"empleado_id"`
	Tipo       string `json:"tipo"` // entrada | salida
	Fuente     string `json:"fuente"`
	Nota       string `json:"nota"`
}

func (f *PunchInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, rule.Required, rule.Min(1)),
		rule.Field(&f.Tipo, rule.Required),
	)
}

type CorrectAsistenciaInput struct {
	MinutosExtra int    `json:"minutos_extra"`
	Estado       string `json:"estado"`
	Nota         string `json:"nota"`
}

func (f *CorrectAsistenciaInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Estado, rule.Required))
}

func CancelPosVenta(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("venta")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	motivo := strings.TrimSpace(r.FormValue("motivo"))
	if _, err := legacy.CancelPosVenta(r, tenant.ID, user.ID, id, motivo); err != nil {
		if errors.Is(err, legacy.ErrVentaAlreadyCancelled) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "pos.venta_cancelled", "salud.pos_ventas", id, map[string]any{"motivo": motivo})
	return web.RedirectRoute("pharmacy.index").With("status", "Venta POS cancelada.")
}

func PrintPosTicket(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("venta")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	v, err := legacy.GetPosVenta(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	folio := fmt.Sprintf("POS-%d", v.ID)
	if v.Folio != nil && *v.Folio != "" {
		folio = *v.Folio
	}
	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "ticket_pos",
		ClinicaNombre: tenant.Name,
		Folio:         folio,
		Fecha:         v.CreatedAt.Format("2006-01-02 15:04"),
		Paciente:      "Cliente POS",
		Medico:        user.Name,
		Contenido:     fmt.Sprintf("Subtotal: $%.2f · IVA: $%.2f · Total: $%.2f · Estado: %s", v.Subtotal, v.IVA, v.Total, v.Estado),
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func ApproveLiquidacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("liquidacion")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.ApproveLiquidacionHonorario(r, tenant.ID, user.ID, id); err != nil {
		if errors.Is(err, legacy.ErrLiquidacionState) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("finance.index").With("status", "Liquidación de honorarios aprobada.")
}

func PayLiquidacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("liquidacion")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.PayLiquidacionHonorario(r, tenant.ID, user.ID, id); err != nil {
		if errors.Is(err, legacy.ErrLiquidacionState) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("finance.index").With("status", "Liquidación de honorarios pagada.")
}

func PrintLiquidacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("liquidacion")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	liq, err := legacy.GetLiquidacionHonorario(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "estado_cuenta_honorarios",
		ClinicaNombre: tenant.Name,
		Folio:         fmt.Sprintf("HON-%d", liq.ID),
		Fecha:         time.Now().UTC().Format("2006-01-02 15:04"),
		Paciente:      fmt.Sprintf("Profesional #%d", liq.ProfesionalID),
		Medico:        user.Name,
		Contenido:     fmt.Sprintf("Periodo %s a %s · Cobrado: $%.2f · Comisión: $%.2f · Honorarios: $%.2f (%s)", liq.PeriodoInicio, liq.PeriodoFin, liq.TotalCobrado, liq.TotalComisionBancaria, liq.TotalHonorarios, liq.Estado),
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func ChecadorIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	asistencias, _ := legacy.ListAsistencias(r, tenant.ID, 50)
	empleados, _ := legacy.ListEmpleadosSafe(r, tenant.ID, 50)
	return inertia.Render("Finance/Checador", inertia.Props{
		"asistencias": asistencias,
		"empleados":   empleados,
	})
}

func PunchAsistencia(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[PunchInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.PunchAsistencia(r, tenant.ID, form.EmpleadoID, form.Tipo, form.Fuente, form.Nota); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("checador.index").With("status", "Marcaje de asistencia registrado.")
}

func CorrectAsistencia(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("asistencia")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[CorrectAsistenciaInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CorrectAsistencia(r, tenant.ID, id, form.MinutosExtra, form.Estado, form.Nota); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("checador.index").With("status", "Corrección de asistencia guardada.")
}

func ExportSTPS(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	rows, err := legacy.ListAsistencias(r, tenant.ID, 100)
	if err != nil {
		return web.Fail(err)
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"id", "empleado_id", "fecha", "entrada", "salida", "minutos_extra", "estado", "fuente"})
	for _, a := range rows {
		ent, sal := "", ""
		if a.Entrada != nil {
			ent = a.Entrada.Format(time.RFC3339)
		}
		if a.Salida != nil {
			sal = a.Salida.Format(time.RFC3339)
		}
		_ = w.Write([]string{
			fmt.Sprintf("%d", a.ID),
			fmt.Sprintf("%d", a.EmpleadoID),
			security.CSVCell(a.Fecha),
			security.CSVCell(ent),
			security.CSVCell(sal),
			fmt.Sprintf("%d", a.MinutosExtra),
			security.CSVCell(a.Estado),
			security.CSVCell(a.Fuente),
		})
	}
	w.Flush()
	return web.Text(buf.String()).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", `attachment; filename="asistencias-stps.csv"`)
}

func AcceptCotizacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("cotizacion")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.AcceptCotizacion(r, tenant.ID, id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("finance.index").With("status", "Cotización aceptada.")
}

func ConvertCotizacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("cotizacion")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.ConvertCotizacion(r, tenant.ID, id); err != nil {
		if errors.Is(err, legacy.ErrCotizacionState) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("finance.index").With("status", "Cotización convertida.")
}

func PrintCotizacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("cotizacion")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	cot, err := legacy.GetCotizacion(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	folio := fmt.Sprintf("COT-%d", cot.ID)
	if cot.Folio != nil && *cot.Folio != "" {
		folio = *cot.Folio
	}
	prospecto := "Paciente"
	if cot.ProspectoNombre != nil && *cot.ProspectoNombre != "" {
		prospecto = *cot.ProspectoNombre
	}
	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "cotizacion",
		ClinicaNombre: tenant.Name,
		Folio:         folio,
		Fecha:         cot.CreatedAt.Format("2006-01-02 15:04"),
		Paciente:      prospecto,
		Medico:        user.Name,
		Contenido:     fmt.Sprintf("Subtotal: $%.2f · Descuento: $%.2f · IVA: $%.2f · Total: $%.2f (%s)", cot.Subtotal, cot.Descuento, cot.IVA, cot.Total, cot.Estado),
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func AuthorizeCompraOrden(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("orden")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.AuthorizeCompraOrden(r, tenant.ID, user.ID, id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "compras.orden_authorized", "salud.compras_ordenes", id, nil)
	return web.RedirectRoute("compras.index").With("status", "Orden de compra autorizada.")
}
