package inventario

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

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

type StoreAlmacenInput struct {
	Nombre         string `json:"nombre"`
	Codigo         string `json:"codigo"`
	Tipo           string `json:"tipo"`
	PermiteCompras bool   `json:"permite_compras"`
}

func (f *StoreAlmacenInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, rule.Required, rule.Max(120)),
		rule.Field(&f.Codigo, rule.Required, rule.Max(40)),
	)
}

type UpdateAlmacenInput struct {
	Nombre         string `json:"nombre"`
	Tipo           string `json:"tipo"`
	PermiteCompras bool   `json:"permite_compras"`
	Activo         bool   `json:"activo"`
}

func (f *UpdateAlmacenInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, rule.Required, rule.Max(120)),
	)
}

type StoreRecepcionInput struct {
	AlmacenID       int64   `json:"almacen_id"`
	MedicamentoID   int64   `json:"medicamento_id"`
	NumeroLote      string  `json:"numero_lote"`
	FechaCaducidad  string  `json:"fecha_caducidad"`
	Cantidad        int     `json:"cantidad"`
	UnidadesPorCaja int     `json:"unidades_por_caja"`
	CostoUnitario   float64 `json:"costo_unitario"`
	Motivo          string  `json:"motivo"`
}

func (f *StoreRecepcionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AlmacenID, rule.Required, rule.Min(1)),
		rule.Field(&f.MedicamentoID, rule.Required, rule.Min(1)),
		rule.Field(&f.NumeroLote, rule.Required, rule.Max(60)),
		rule.Field(&f.Cantidad, rule.Required, rule.Min(1)),
	)
}

type StoreDispensacionInput struct {
	AlmacenID     int64  `json:"almacen_id"`
	MedicamentoID int64  `json:"medicamento_id"`
	LoteID        int64  `json:"lote_id"`
	Cantidad      int    `json:"cantidad"`
	Motivo        string `json:"motivo"`
}

func (f *StoreDispensacionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AlmacenID, rule.Required, rule.Min(1)),
		rule.Field(&f.MedicamentoID, rule.Required, rule.Min(1)),
		rule.Field(&f.LoteID, rule.Required, rule.Min(1)),
		rule.Field(&f.Cantidad, rule.Required, rule.Min(1)),
	)
}

type FulfillRecetaInput struct {
	AlmacenID int64  `json:"almacen_id"`
	Partida   int    `json:"partida"`
	Cantidad  int    `json:"cantidad"`
	Motivo    string `json:"motivo"`
}

func (f *FulfillRecetaInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AlmacenID, rule.Required, rule.Min(1)),
		rule.Field(&f.Cantidad, rule.Required, rule.Min(1)),
	)
}

type ReturnRecetaInput struct {
	AlmacenID          int64  `json:"almacen_id"`
	EntregaOrigenID    string `json:"entrega_origen_id"`
	MovimientoOrigenID int64  `json:"movimiento_origen_id"`
	Partida            int    `json:"partida"`
	Cantidad           int    `json:"cantidad"`
	Motivo             string `json:"motivo"`
}

func (f *ReturnRecetaInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AlmacenID, rule.Required, rule.Min(1)),
		rule.Field(&f.EntregaOrigenID, rule.Required),
		rule.Field(&f.MovimientoOrigenID, rule.Required, rule.Min(1)),
		rule.Field(&f.Cantidad, rule.Required, rule.Min(1)),
	)
}

type CloseRecetaInput struct {
	Motivo string `json:"motivo"`
}

func (f *CloseRecetaInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Motivo, rule.Required, rule.Max(200)))
}

type StoreSolicitudInput struct {
	AlmacenSolicitanteID int64  `json:"almacen_solicitante_id"`
	AlmacenSurtidorID    int64  `json:"almacen_surtidor_id"`
	MedicamentoID        int64  `json:"medicamento_id"`
	Cantidad             int    `json:"cantidad"`
	Prioridad            string `json:"prioridad"`
	Notas                string `json:"notas"`
}

func (f *StoreSolicitudInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AlmacenSolicitanteID, rule.Required, rule.Min(1)),
		rule.Field(&f.AlmacenSurtidorID, rule.Required, rule.Min(1)),
		rule.Field(&f.Cantidad, rule.Required, rule.Min(1)),
	)
}

func ExistenciasIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	page := legacy.ParsePageParams(r.URL.Query())
	meds, meta, _ := legacy.ListMedicamentosPage(r, tenant.ID, page)
	almacenes, _ := legacy.ListFarmaciaAlmacenes(r, tenant.ID)
	lotes, _ := legacy.ListLotesMedicamentos(r, tenant.ID, page.PerPage)
	kardex, _ := legacy.ListFarmaciaMovimientos(r, tenant.ID, page.PerPage)
	solicitudes, _ := legacy.ListFarmaciaSolicitudes(r, tenant.ID, page.PerPage)

	return inertia.Render("Inventory/Index", inertia.Props{
		"medicamentos": meds,
		"almacenes":    almacenes,
		"lotes":        lotes,
		"kardex":       kardex,
		"solicitudes":  solicitudes,
		"pagination":   meta,
	})
}

func StoreAlmacen(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreAlmacenInput]()
	if err != nil {
		return web.Fail(err)
	}
	alm, err := legacy.CreateFarmaciaAlmacen(r, tenant.ID, form.Nombre, form.Codigo, form.Tipo, form.PermiteCompras)
	if err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "inventario.almacen_created", "salud.farmacia_almacenes", alm.ID, map[string]any{"codigo": alm.Codigo})
	return web.RedirectRoute("inventario.existencias").With("status", "Almacén registrado.")
}

func UpdateAlmacen(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("almacen")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdateAlmacenInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.UpdateFarmaciaAlmacen(r, tenant.ID, id, form.Nombre, form.Tipo, form.PermiteCompras, form.Activo); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("inventario.existencias").With("status", "Almacén actualizado.")
}

func StoreRecepcion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreRecepcionInput]()
	if err != nil {
		return web.Fail(err)
	}
	lote, _, err := legacy.ReceiveLoteMedicamento(r, tenant.ID, user.ID, legacy.ReceiveLoteInput{
		AlmacenID:       form.AlmacenID,
		MedicamentoID:   form.MedicamentoID,
		NumeroLote:      form.NumeroLote,
		FechaCaducidad:  form.FechaCaducidad,
		Cantidad:        form.Cantidad,
		UnidadesPorCaja: form.UnidadesPorCaja,
		CostoUnitario:   form.CostoUnitario,
		Motivo:          form.Motivo,
	})
	if err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "inventario.lote_received", "salud.lotes_medicamentos", lote.ID, map[string]any{"lote": lote.NumeroLote})
	return web.RedirectRoute("inventario.existencias").With("status", "Recepción de lote registrada en kárdex inmutable.")
}

func StoreDispensacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreDispensacionInput]()
	if err != nil {
		return web.Fail(err)
	}
	mov, err := legacy.DispenseFromLote(r, tenant.ID, user.ID, form.AlmacenID, form.MedicamentoID, form.LoteID, form.Cantidad, form.Motivo)
	if err != nil {
		if errors.Is(err, legacy.ErrInsufficientStock) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "inventario.dispensed", "salud.farmacia_movimientos", mov.ID, map[string]any{"cantidad": form.Cantidad})
	return web.RedirectRoute("inventario.existencias").With("status", "Dispensación registrada.")
}

func RecetasIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	recetas, _ := legacy.ListRecetaSolicitudes(r, tenant.ID, 50)
	almacenes, _ := legacy.ListFarmaciaAlmacenes(r, tenant.ID)
	return inertia.Render("Inventory/Recetas", inertia.Props{
		"recetas":   recetas,
		"almacenes": almacenes,
	})
}

func SendReceta(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	notaID, err := r.PathInt("nota")
	if err != nil || notaID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	rec, err := legacy.SendNoteToPharmacy(r, tenant.ID, user.ID, notaID)
	if err != nil {
		if errors.Is(err, legacy.ErrNoteNotSigned) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "receta.sent_to_pharmacy", "salud.receta_solicitudes", notaID, map[string]any{"folio": rec.Folio})
	return web.Redirect(fmt.Sprintf("/inventario/recetas/%s", rec.Folio)).With("status", "Receta enviada a farmacia.")
}

func RecetaShow(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	folio := strings.TrimSpace(r.PathValue("folio"))
	sol, err := legacy.GetRecetaSolicitudByFolio(r, tenant.ID, folio)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	entregas, _ := legacy.ListRecetaEntregas(r, tenant.ID, sol.ID)
	cierre, _ := legacy.GetRecetaCierre(r, tenant.ID, sol.ID)
	almacenes, _ := legacy.ListFarmaciaAlmacenes(r, tenant.ID)

	return inertia.Render("Inventory/Recetas", inertia.Props{
		"selected":  sol,
		"entregas":  entregas,
		"cierre":    cierre,
		"almacenes": almacenes,
		"recetas":   []legacy.RecetaSolicitudRecord{sol},
	})
}

func RecetaPrint(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	folio := strings.TrimSpace(r.PathValue("folio"))
	sol, err := legacy.GetRecetaSolicitudByFolio(r, tenant.ID, folio)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	note, _ := legacy.GetClinicalNote(r, tenant.ID, sol.NotaID)
	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "receta",
		ClinicaNombre: tenant.Name,
		Folio:         sol.Folio,
		Fecha:         sol.EnviadaEn.Format("2006-01-02 15:04"),
		Paciente:      fmt.Sprintf("Paciente #%d", note.PacienteID),
		Medico:        user.Name,
		Contenido:     note.Contenido,
		FirmaHash:     sol.NotaHash,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func RecetaFulfill(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	folio := strings.TrimSpace(r.PathValue("folio"))
	form, err := r.Validate[FulfillRecetaInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.FulfillRecetaEntrega(r, tenant.ID, user.ID, folio, form.AlmacenID, form.Partida, form.Cantidad, form.Motivo); err != nil {
		if errors.Is(err, legacy.ErrRecetaAlreadyClose) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/inventario/recetas/%s", folio)).With("status", "Entrega de receta registrada.")
}

func RecetaReturn(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	folio := strings.TrimSpace(r.PathValue("folio"))
	form, err := r.Validate[ReturnRecetaInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.ReturnRecetaEntrega(r, tenant.ID, user.ID, folio, form.EntregaOrigenID, form.MovimientoOrigenID, form.AlmacenID, form.Partida, form.Cantidad, form.Motivo); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/inventario/recetas/%s", folio)).With("status", "Devolución registrada.")
}

func RecetaClose(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	folio := strings.TrimSpace(r.PathValue("folio"))
	form, err := r.Validate[CloseRecetaInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CloseRecetaSolicitud(r, tenant.ID, user.ID, folio, form.Motivo); err != nil {
		if errors.Is(err, legacy.ErrRecetaAlreadyClose) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/inventario/recetas/%s", folio)).With("status", "Receta cerrada.")
}

func StoreSolicitud(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreSolicitudInput]()
	if err != nil {
		return web.Fail(err)
	}
	if form.AlmacenSolicitanteID == form.AlmacenSurtidorID {
		return web.Invalid("almacen_surtidor_id", "El almacén surtidor debe ser distinto al solicitante.")
	}
	sol, err := legacy.CreateFarmaciaSolicitud(r, tenant.ID, user.ID, form.AlmacenSolicitanteID, form.AlmacenSurtidorID, form.Prioridad, form.Notas, form.MedicamentoID, form.Cantidad)
	if err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "inventario.solicitud_created", "salud.farmacia_solicitudes", sol.ID, map[string]any{"folio": sol.Folio})
	return web.RedirectRoute("inventario.existencias").With("status", "Solicitud de farmacia creada.")
}

func ActionSolicitud(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("solicitud")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	action := strings.TrimSpace(r.PathValue("accion"))
	motivo := strings.TrimSpace(r.FormValue("motivo"))

	sol, err := legacy.TransitionFarmaciaSolicitud(r, tenant.ID, user.ID, id, action, motivo)
	if err != nil {
		if errors.Is(err, legacy.ErrInvalidTransition) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "inventario.solicitud_"+action, "salud.farmacia_solicitudes", sol.ID, map[string]any{"estado": sol.Estado, "prioridad": sol.Prioridad})
	return web.RedirectRoute("inventario.existencias").With("status", fmt.Sprintf("Solicitud actualizada (%s).", sol.Estado))
}
