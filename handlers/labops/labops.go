package labops

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

type EstudioInput struct {
	Codigo      string  `json:"codigo"`
	Nombre      string  `json:"nombre"`
	Area        string  `json:"area"`
	MuestraTipo string  `json:"muestra_tipo"`
	Modalidad   string  `json:"modalidad"`
	SLAHoras    int     `json:"sla_horas"`
	PrecioBase  float64 `json:"precio_base"`
}

func (f *EstudioInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Codigo, rule.Required, rule.Max(40)),
		rule.Field(&f.Nombre, rule.Required, rule.Max(160)),
	)
}

type ProveedorInput struct {
	Nombre          string `json:"nombre"`
	RFC             string `json:"rfc"`
	SLAEntregaHoras int    `json:"sla_entrega_horas"`
}

func (f *ProveedorInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Nombre, rule.Required, rule.Max(150)))
}

type ConvenioInput struct {
	ProveedorID   int64   `json:"proveedor_id"`
	EstudioID     int64   `json:"estudio_id"`
	CodigoExterno string  `json:"codigo_externo"`
	CostoPactado  float64 `json:"costo_pactado"`
	SLAHoras      int     `json:"sla_horas"`
}

func (f *ConvenioInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProveedorID, rule.Required, rule.Min(1)),
		rule.Field(&f.EstudioID, rule.Required, rule.Min(1)),
	)
}

type PartidaInput struct {
	EstudioID int64 `json:"estudio_id"`
}

func (f *PartidaInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.EstudioID, rule.Required, rule.Min(1)))
}

type MuestraInput struct {
	PartidaID   int64  `json:"partida_id"`
	MuestraTipo string `json:"muestra_tipo"`
}

func (f *MuestraInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PartidaID, rule.Required, rule.Min(1)))
}

type ConciliarInput struct {
	Referencia string `json:"referencia"`
}

func (f *ConciliarInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Referencia, rule.Required, rule.Max(120)))
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	estudios, _ := legacy.ListLabEstudios(r, tenant.ID, 50)
	proveedores, _ := legacy.ListLabProveedores(r, tenant.ID)
	convenios, _ := legacy.ListLabConvenios(r, tenant.ID)
	muestras, _ := legacy.ListLabMuestras(r, tenant.ID, 50)
	ordenes, _ := legacy.ListLabOrders(r, tenant.ID, "", 50)
	loincStudies, _ := actions.ListLabCatalogStudies(r, tenant.ID)

	return inertia.Render("Clinical/Laboratory", inertia.Props{
		"estudios":      estudios,
		"proveedores":   proveedores,
		"convenios":     convenios,
		"muestras":      muestras,
		"ordenes":       ordenes,
		"loinc_studies": loincStudies,
	})
}

func StoreEstudio(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[EstudioInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateLabEstudio(r, tenant.ID, form.Codigo, form.Nombre, form.Area, form.MuestraTipo, form.Modalidad, form.SLAHoras, form.PrecioBase); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("laboratorio.index").With("status", "Estudio agregado al catálogo de laboratorio.")
}

func StoreProveedor(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[ProveedorInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateLabProveedor(r, tenant.ID, form.Nombre, form.RFC, form.SLAEntregaHoras); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("laboratorio.index").With("status", "Proveedor de maquila registrado.")
}

func StoreConvenio(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[ConvenioInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateLabConvenio(r, tenant.ID, form.ProveedorID, form.EstudioID, form.CodigoExterno, form.CostoPactado, form.SLAHoras); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("laboratorio.index").With("status", "Convenio de laboratorio registrado.")
}

func StorePartida(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[PartidaInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateLabOrdenPartida(r, tenant.ID, ordenID, form.EstudioID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("laboratorio.index").With("status", "Partida agregada a la orden de laboratorio.")
}

func StoreMuestra(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[MuestraInput]()
	if err != nil {
		return web.Fail(err)
	}
	m, err := legacy.CreateLabMuestra(r, tenant.ID, user.ID, ordenID, form.PartidaID, form.MuestraTipo)
	if err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "lab.muestra_taken", "salud.lab_muestras", m.ID, map[string]any{"etiqueta": m.CodigoEtiqueta})
	return web.RedirectRoute("laboratorio.index").With("status", "Muestra tomada y etiquetada.")
}

func TransitionMuestra(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("muestra")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	action := strings.TrimSpace(r.PathValue("accion"))
	motivo := strings.TrimSpace(r.FormValue("motivo"))
	m, err := legacy.TransitionLabMuestra(r, tenant.ID, user.ID, id, action, motivo)
	if err != nil {
		if errors.Is(err, legacy.ErrInvalidTransition) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "lab.muestra_"+action, "salud.lab_muestras", m.ID, map[string]any{"estado": m.Estado})
	return web.RedirectRoute("laboratorio.index").With("status", "Estado de muestra actualizado.")
}

func ConciliarPartida(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("partida")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[ConciliarInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.ConciliarLabPartida(r, tenant.ID, user.ID, id, form.Referencia); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("laboratorio.index").With("status", "Partida de laboratorio conciliada.")
}

type ExpandOrderInput struct {
	PacienteID int64    `json:"paciente_id"`
	Sexo       string   `json:"sexo"`
	EdadDias   int      `json:"edad_dias"`
	StudyCodes []string `json:"study_codes"`
}

func (f *ExpandOrderInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PacienteID, rule.Required, rule.Min(1)),
	)
}

type CaptureResultInput struct {
	ValorNumerico float64 `json:"valor_numerico"`
}

func SeedCatalogMX(r *web.Request) *web.Response {
	if _, err := actions.SeedLabCatalogMX(r); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("laboratorio.index").With("status", "Catálogo LOINC / NOM-007-SSA3-2011 precargado correctamente.")
}

func ExpandOrder(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[ExpandOrderInput]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.StudyCodes) == 0 {
		return web.RedirectRoute("laboratorio.index").With("status", "Selecciona al menos un estudio o perfil LOINC.")
	}
	edadDias := form.EdadDias
	if edadDias <= 0 {
		edadDias = 10950 // 30 años por defecto si no se especifica edad
	}
	worksheet, err := actions.ExpandLabOrderAnalytes(r, tenant.ID, ordenID, form.PacienteID, form.Sexo, edadDias, form.StudyCodes)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(worksheet)
}

func WorksheetJSON(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	worksheet, err := actions.GetLabOrderWorksheet(r, tenant.ID, ordenID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(worksheet)
}

func CaptureResult(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	resultID, err := r.PathInt("id")
	if err != nil || resultID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[CaptureResultInput]()
	if err != nil {
		return web.Fail(err)
	}
	updated, err := actions.CaptureLabAnalyteResult(r, tenant.ID, user.ID, resultID, form.ValorNumerico)
	if err != nil {
		if errors.Is(err, actions.ErrLabResultNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(updated)
}
