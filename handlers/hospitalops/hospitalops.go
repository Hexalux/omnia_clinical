package hospitalops

import (
	"errors"
	"fmt"
	"net/http"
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

type TransferInput struct {
	CamaDestinoID int64  `json:"cama_destino_id"`
	Motivo        string `json:"motivo"`
}

func (f *TransferInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CamaDestinoID, rule.Required, rule.Min(1)))
}

type CareInput struct {
	Tipo        string `json:"tipo"`
	Descripcion string `json:"descripcion"`
}

func (f *CareInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Descripcion, rule.Required))
}

type AccountChargeInput struct {
	PacienteID int64   `json:"paciente_id"`
	AdmisionID *int64  `json:"admision_id"`
	Rubro      string  `json:"rubro"`
	Concepto   string  `json:"concepto"`
	Importe    float64 `json:"importe"`
}

func (f *AccountChargeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PacienteID, rule.Required, rule.Min(1)),
		rule.Field(&f.Concepto, rule.Required, rule.Max(200)),
		rule.Field(&f.Importe, rule.Required),
	)
}

type AccountPaymentInput struct {
	Importe    float64 `json:"importe"`
	Metodo     string  `json:"metodo"`
	Referencia string  `json:"referencia"`
}

func (f *AccountPaymentInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Importe, rule.Required))
}

type InterconsultaInput struct {
	PacienteID   int64  `json:"paciente_id"`
	Especialidad string `json:"especialidad"`
	Prioridad    string `json:"prioridad"`
	Motivo       string `json:"motivo"`
}

func (f *InterconsultaInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PacienteID, rule.Required, rule.Min(1)),
		rule.Field(&f.Especialidad, rule.Required, rule.Max(80)),
		rule.Field(&f.Motivo, rule.Required),
	)
}

type InterconsultaResponseInput struct {
	Respuesta string `json:"respuesta"`
}

func (f *InterconsultaResponseInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Respuesta, rule.Required))
}

type UrgenciasInput struct {
	PacienteID int64  `json:"paciente_id"`
	Prioridad  string `json:"prioridad"`
	Motivo     string `json:"motivo"`
}

func (f *UrgenciasInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PacienteID, rule.Required, rule.Min(1)),
		rule.Field(&f.Motivo, rule.Required),
	)
}

type UrgenciasResolveInput struct {
	Disposicion string `json:"disposicion"`
}

func (f *UrgenciasResolveInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Disposicion, rule.Required))
}

type QuirofanoStoreInput struct {
	PacienteID    int64  `json:"paciente_id"`
	Sala          string `json:"sala"`
	Procedimiento string `json:"procedimiento"`
}

func (f *QuirofanoStoreInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PacienteID, rule.Required, rule.Min(1)),
		rule.Field(&f.Procedimiento, rule.Required, rule.Max(200)),
	)
}

type QuirofanoUpdateInput struct {
	Estado             string `json:"estado"`
	NotaPostoperatoria string `json:"nota_postoperatoria"`
}

func (f *QuirofanoUpdateInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Estado, rule.Required))
}

func Transfer(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	admID, err := r.PathInt("admision")
	if err != nil || admID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[TransferInput]()
	if err != nil {
		return web.Fail(err)
	}
	tr, err := legacy.TransferHospitalPatient(r, tenant.ID, user.ID, admID, form.CamaDestinoID, form.Motivo)
	if err != nil {
		if errors.Is(err, legacy.ErrBedOccupied) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "hospital.transferred", "public.hospital_traslados", tr.ID, map[string]any{"admision_id": admID})
	return web.RedirectRoute("hospital.index").With("status", "Traslado de cama registrado.")
}

func StoreCare(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	admID, err := r.PathInt("admision")
	if err != nil || admID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[CareInput]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := legacy.CreateHospitalCuidado(r, tenant.ID, user.ID, admID, form.Tipo, form.Descripcion)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "hospital.care_recorded", "salud.hospital_cuidados", c.ID, map[string]any{"admision_id": admID})
	return web.RedirectRoute("hospital.index").With("status", "Cuidado de enfermería registrado.")
}

func ShowEpicrisis(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	admID, err := r.PathInt("admision")
	if err != nil || admID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	adm, err := legacy.GetHospitalAdmission(r, tenant.ID, admID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	cuidados, _ := legacy.ListHospitalCuidados(r, tenant.ID, admID)
	var items []string
	for _, c := range cuidados {
		items = append(items, fmt.Sprintf("[%s] %s", c.Tipo, c.Descripcion))
	}
	resumen := "Paciente en estancia hospitalaria."
	if adm.ResumenAlta != nil && *adm.ResumenAlta != "" {
		resumen = *adm.ResumenAlta
	}
	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "epicrisis",
		ClinicaNombre: tenant.Name,
		Folio:         fmt.Sprintf("EPI-%d", adm.ID),
		Fecha:         time.Now().UTC().Format("2006-01-02 15:04"),
		Paciente:      fmt.Sprintf("Paciente #%d", adm.PacienteID),
		Medico:        user.Name,
		Contenido:     resumen,
		Indicaciones:  items,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func StoreAccountCharge(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[AccountChargeInput]()
	if err != nil {
		return web.Fail(err)
	}
	cuenta, _, err := legacy.StoreCuentaCargo(r, tenant.ID, user.ID, form.PacienteID, form.AdmisionID, form.Rubro, form.Concepto, form.Importe)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/hospital/cuentas/%d", cuenta.ID)).With("status", "Cargo agregado a la cuenta hospitalaria.")
}

func ShowAccount(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	cuentaID, err := r.PathInt("cuenta")
	if err != nil || cuentaID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	cuenta, movs, pagos, err := legacy.GetCuentaDetail(r, tenant.ID, cuentaID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"cuenta":      cuenta,
		"movimientos": movs,
		"pagos":       pagos,
	})
}

func PrintAccount(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	cuentaID, err := r.PathInt("cuenta")
	if err != nil || cuentaID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	cuenta, movs, _, err := legacy.GetCuentaDetail(r, tenant.ID, cuentaID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	var lines []string
	for _, m := range movs {
		lines = append(lines, fmt.Sprintf("%s · %s: $%.2f", m.Tipo, m.Concepto, m.Importe))
	}
	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "estado_cuenta_hospital",
		ClinicaNombre: tenant.Name,
		Folio:         fmt.Sprintf("CTA-%d", cuenta.ID),
		Fecha:         time.Now().UTC().Format("2006-01-02 15:04"),
		Paciente:      fmt.Sprintf("Paciente #%d", cuenta.PacienteID),
		Medico:        user.Name,
		Contenido:     fmt.Sprintf("Estado: %s · Saldo pendiente: $%.2f MXN", cuenta.Estado, cuenta.Saldo),
		Indicaciones:  lines,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func StoreAccountPayment(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	cuentaID, err := r.PathInt("cuenta")
	if err != nil || cuentaID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[AccountPaymentInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, _, err := legacy.StoreCuentaPago(r, tenant.ID, user.ID, cuentaID, form.Importe, form.Metodo, form.Referencia); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/hospital/cuentas/%d", cuentaID)).With("status", "Pago registrado en la cuenta.")
}

func StoreInterconsulta(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[InterconsultaInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateInterconsulta(r, tenant.ID, user.ID, form.PacienteID, form.Especialidad, form.Prioridad, form.Motivo); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("hospital.index").With("status", "Interconsulta solicitada.")
}

func AcceptInterconsulta(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("interconsulta")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.AcceptInterconsulta(r, tenant.ID, user.ID, id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("hospital.index").With("status", "Interconsulta aceptada.")
}

func RespondInterconsulta(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("interconsulta")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[InterconsultaResponseInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.RespondInterconsulta(r, tenant.ID, user.ID, id, form.Respuesta); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("hospital.index").With("status", "Interconsulta respondida.")
}

func StoreUrgencias(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[UrgenciasInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateUrgenciasEpisode(r, tenant.ID, user.ID, legacy.CreateUrgenciasInput{
		PacienteID: form.PacienteID,
		Prioridad:  form.Prioridad,
		Motivo:     form.Motivo,
	}); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("hospital.index").With("status", "Episodio de urgencias registrado.")
}

func StoreUrgenciasObservacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("episodio")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.StoreUrgenciasObservacion(r, tenant.ID, user.ID, id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("hospital.index").With("status", "Paciente pasado a observación en urgencias.")
}

func ResolveUrgencias(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("episodio")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UrgenciasResolveInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.ResolveUrgenciasEpisodio(r, tenant.ID, user.ID, id, form.Disposicion); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("hospital.index").With("status", "Episodio de urgencias resuelto.")
}

func QuirofanosIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	casos, _ := legacy.ListQuirofanoCasos(r, tenant.ID, 25)
	cuentas, _ := legacy.ListCuentasPaciente(r, tenant.ID, 25)
	interconsultas, _ := legacy.ListInterconsultas(r, tenant.ID, 25)

	return inertia.Render("Hospital/Quirofanos", inertia.Props{
		"casos":          casos,
		"cuentas":        cuentas,
		"interconsultas": interconsultas,
	})
}

func StoreQuirofanoCaso(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[QuirofanoStoreInput]()
	if err != nil {
		return web.Fail(err)
	}
	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if capInfo.QuirofanosLimit == 0 {
		return web.Invalid("sala", "Tu plan actual no incluye quirófanos. Solicita un paquete add-on de 1, 3 o 5 quirófanos.")
	}
	if capInfo.QuirofanosLimit > 0 && !legacy.HasActiveQuirofanoSala(r, tenant.ID, form.Sala) && capInfo.QuirofanosUsed >= capInfo.QuirofanosLimit {
		return web.Invalid("sala", fmt.Sprintf("Límite de salas de quirófano activas alcanzado (%d/%d). Agrega un paquete add-on de quirófanos (1, 3 o 5).", capInfo.QuirofanosUsed, capInfo.QuirofanosLimit))
	}
	if _, err := legacy.CreateQuirofanoCaso(r, tenant.ID, user.ID, form.PacienteID, form.Sala, form.Procedimiento); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("quirofanos.index").With("status", "Caso quirúrgico programado.")
}

func UpdateQuirofanoCaso(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("caso")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[QuirofanoUpdateInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.UpdateQuirofanoCaso(r, tenant.ID, id, form.Estado, form.NotaPostoperatoria); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("quirofanos.index").With("status", "Caso quirúrgico actualizado.")
}
