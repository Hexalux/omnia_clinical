package rrhhops

import (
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

	cfdi "app/billing"
	"app/clinicalpdf"
	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

type DepartamentoInput struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	EsMedico    bool   `json:"es_medico"`
}

func (f *DepartamentoInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Nombre, rule.Required, rule.Max(120)))
}

type PuestoInput struct {
	Nombre          string `json:"nombre"`
	NivelJerarquico int    `json:"nivel_jerarquico"`
}

func (f *PuestoInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Nombre, rule.Required, rule.Max(120)))
}

type EmpleadoInput struct {
	DepartamentoID int64  `json:"departamento_id"`
	PuestoID       int64  `json:"puesto_id"`
	Modalidad      string `json:"modalidad_trabajo"`
}

func (f *EmpleadoInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DepartamentoID, rule.Required, rule.Min(1)),
		rule.Field(&f.PuestoID, rule.Required, rule.Min(1)),
	)
}

type ContratoInput struct {
	EmpleadoID  int64   `json:"empleado_id"`
	Tipo        string  `json:"tipo"`
	Inicio      string  `json:"inicio"`
	SalarioBase float64 `json:"salario_base"`
	Jornada     string  `json:"jornada"`
}

func (f *ContratoInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, rule.Required, rule.Min(1)),
		rule.Field(&f.SalarioBase, rule.Required),
	)
}

type CuentaBancariaInput struct {
	EmpleadoID int64  `json:"empleado_id"`
	Banco      string `json:"banco"`
	Titular    string `json:"titular"`
	Cuenta     string `json:"cuenta"`
	CLABE      string `json:"clabe"`
	Principal  bool   `json:"principal"`
}

func (f *CuentaBancariaInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, rule.Required, rule.Min(1)),
		rule.Field(&f.Banco, rule.Required, rule.Max(80)),
		rule.Field(&f.Titular, rule.Required, rule.Max(150)),
		rule.Field(&f.Cuenta, rule.Required, rule.Max(40)),
	)
}

type PermisoInput struct {
	EmpleadoID int64   `json:"empleado_id"`
	Tipo       string  `json:"tipo"`
	Inicio     string  `json:"inicio"`
	Fin        string  `json:"fin"`
	Dias       float64 `json:"dias"`
	Motivo     string  `json:"motivo"`
}

func (f *PermisoInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, rule.Required, rule.Min(1)),
		rule.Field(&f.Inicio, rule.Required),
		rule.Field(&f.Fin, rule.Required),
		rule.Field(&f.Motivo, rule.Required),
	)
}

type IncapacidadInput struct {
	EmpleadoID int64  `json:"empleado_id"`
	Tipo       string `json:"tipo"`
	Inicio     string `json:"inicio"`
	Fin        string `json:"fin"`
	Dias       int    `json:"dias"`
	Folio      string `json:"folio"`
	Motivo     string `json:"motivo"`
}

func (f *IncapacidadInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, rule.Required, rule.Min(1)),
		rule.Field(&f.Inicio, rule.Required),
		rule.Field(&f.Fin, rule.Required),
	)
}

type StampNominaInput struct {
	EmpleadoID int64   `json:"empleado_id"`
	MontoNeto  float64 `json:"monto_neto"`
}

func (f *StampNominaInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, rule.Required, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	deptos, _ := legacy.ListDepartamentos(r, tenant.ID)
	puestos, _ := legacy.ListPuestos(r, tenant.ID)
	empleados, _ := legacy.ListEmpleadosSafe(r, tenant.ID, 50)
	contratos, _ := legacy.ListContratos(r, tenant.ID, 50)
	cuentas, _ := legacy.ListCuentasBancariasSafe(r, tenant.ID, 50)
	permisos, _ := legacy.ListPermisosRRHH(r, tenant.ID, 50)
	incapacidades, _ := legacy.ListIncapacidadesSafe(r, tenant.ID, 50)

	return inertia.Render("Finance/RRHH", inertia.Props{
		"departamentos": deptos,
		"puestos":       puestos,
		"empleados":     empleados,
		"contratos":     contratos,
		"cuentas":       cuentas,
		"permisos":      permisos,
		"incapacidades": incapacidades,
	})
}

func StoreDepartamento(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[DepartamentoInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateDepartamento(r, tenant.ID, form.Nombre, form.Descripcion, form.EsMedico); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("rrhh.index").With("status", "Departamento creado.")
}

func StorePuesto(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[PuestoInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreatePuesto(r, tenant.ID, form.Nombre, form.NivelJerarquico); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("rrhh.index").With("status", "Puesto registrado.")
}

func StoreEmpleado(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[EmpleadoInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateEmpleadoSafe(r, tenant.ID, form.DepartamentoID, form.PuestoID, form.Modalidad); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("rrhh.index").With("status", "Colaborador registrado.")
}

func StoreContrato(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[ContratoInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreateContrato(r, tenant.ID, form.EmpleadoID, form.Tipo, form.Inicio, form.SalarioBase, form.Jornada); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("rrhh.index").With("status", "Contrato laboral registrado.")
}

func StoreCuentaBancaria(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[CuentaBancariaInput]()
	if err != nil {
		return web.Fail(err)
	}
	cuentaEnc, err := security.EncryptVersioned(form.Cuenta)
	if err != nil {
		return web.Fail(err)
	}
	clabeEnc := ""
	if strings.TrimSpace(form.CLABE) != "" {
		clabeEnc, err = security.EncryptVersioned(form.CLABE)
		if err != nil {
			return web.Fail(err)
		}
	}
	c, err := legacy.CreateCuentaBancariaSafe(r, tenant.ID, form.EmpleadoID, form.Banco, form.Titular, cuentaEnc, clabeEnc, form.Principal)
	if err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "rrhh.bank_account_saved", "public.rrhh_cuentas_bancarias", c.ID, map[string]any{"banco": c.Banco})
	return web.RedirectRoute("rrhh.index").With("status", "Cuenta bancaria cifrada guardada.")
}

func StorePermiso(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[PermisoInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := legacy.CreatePermisoRRHH(r, tenant.ID, form.EmpleadoID, form.Tipo, form.Inicio, form.Fin, form.Dias, form.Motivo); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("rrhh.index").With("status", "Permiso / vacaciones registrado.")
}

func ApprovePermiso(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("permiso")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.ApprovePermisoRRHH(r, tenant.ID, user.ID, id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("rrhh.index").With("status", "Permiso aprobado.")
}

func StoreIncapacidad(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[IncapacidadInput]()
	if err != nil {
		return web.Fail(err)
	}
	motivoEnc := ""
	if strings.TrimSpace(form.Motivo) != "" {
		motivoEnc, err = security.EncryptVersioned(form.Motivo)
		if err != nil {
			return web.Fail(err)
		}
	}
	if _, err := legacy.CreateIncapacidadSafe(r, tenant.ID, form.EmpleadoID, form.Tipo, form.Inicio, form.Fin, form.Dias, form.Folio, motivoEnc); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("rrhh.index").With("status", "Incapacidad registrada (motivo cifrado).")
}

func CloseCorrida(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("corrida")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := legacy.CloseNominaCorrida(r, tenant.ID, id); err != nil {
		if errors.Is(err, legacy.ErrCorridaNotApproved) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "nomina.corrida_closed", "public.nomina_corridas", id, nil)
	return web.RedirectRoute("finance.index").With("status", "Corrida de nómina cerrada.")
}

func StampNomina(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("corrida")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[StampNominaInput]()
	if err != nil {
		return web.Fail(err)
	}
	xmlSeed := fmt.Sprintf(`<cfdi:Comprobante Version="4.0" TipoDeComprobante="N" Total="%.2f"/>`, form.MontoNeto)
	pac := cfdi.NewPACClientFromEnv()
	stamped, err := pac.Stamp(r, cfdi.StampRequest{
		DocumentType: "N",
		XMLSellado:   xmlSeed,
		Total:        form.MontoNeto,
	})
	if err != nil {
		return web.Fail(err)
	}
	doc, err := legacy.CreateNominaDocumento(r, tenant.ID, id, form.EmpleadoID, stamped.UUIDSAT, stamped.XMLTimbrado)
	if err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "nomina.cfdi_stamped", "public.nomina_documentos", doc.ID, map[string]any{"uuid": stamped.UUIDSAT})
	return web.Redirect(fmt.Sprintf("/finanzas/nomina/documentos/%d/recibo", doc.ID)).With("status", "CFDI de nómina timbrado.")
}

func PrintRecibo(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("documento")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := legacy.GetNominaDocumento(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	uid := ""
	if doc.UUID != nil {
		uid = *doc.UUID
	}
	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "recibo_nomina_cfdi",
		ClinicaNombre: tenant.Name,
		Folio:         fmt.Sprintf("NOM-%d", doc.ID),
		Fecha:         time.Now().UTC().Format("2006-01-02 15:04"),
		Paciente:      fmt.Sprintf("Empleado #%d", doc.EmpleadoID),
		Medico:        user.Name,
		Contenido:     fmt.Sprintf("Recibo CFDI de Nómina · Corrida #%d · Estado: %s", doc.CorridaID, doc.Estado),
		FirmaHash:     uid,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}
