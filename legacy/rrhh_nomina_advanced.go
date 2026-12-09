package legacy

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
)

var ErrCorridaNotApproved = errors.New("la corrida de nómina debe estar aprobada antes de cerrarse o timbrarse")

type DepartamentoRecord struct {
	ID          int64   `json:"id" db:"id"`
	TenantID    int64   `json:"tenant_id" db:"tenant_id"`
	Nombre      string  `json:"nombre" db:"nombre"`
	Descripcion *string `json:"descripcion" db:"descripcion"`
	EsMedico    bool    `json:"es_medico" db:"es_medico"`
}

type PuestoRecord struct {
	ID              int64  `json:"id" db:"id"`
	TenantID        int64  `json:"tenant_id" db:"tenant_id"`
	Nombre          string `json:"nombre" db:"nombre"`
	NivelJerarquico int    `json:"nivel_jerarquico" db:"nivel_jerarquico"`
}

type ContratoRecord struct {
	ID          int64   `json:"id" db:"id"`
	TenantID    int64   `json:"tenant_id" db:"tenant_id"`
	EmpleadoID  int64   `json:"empleado_id" db:"empleado_id"`
	Tipo        string  `json:"tipo" db:"tipo"`
	Inicio      string  `json:"inicio" db:"inicio"`
	Fin         *string `json:"fin" db:"fin"`
	SalarioBase float64 `json:"salario_base" db:"salario_base"`
	Jornada     *string `json:"jornada" db:"jornada"`
	Estado      string  `json:"estado" db:"estado"`
}

// CuentaBancariaSafe strictly omits cuenta_cifrada and clabe_cifrada.
type CuentaBancariaSafe struct {
	ID         int64  `json:"id" db:"id"`
	TenantID   int64  `json:"tenant_id" db:"tenant_id"`
	EmpleadoID int64  `json:"empleado_id" db:"empleado_id"`
	Banco      string `json:"banco" db:"banco"`
	Titular    string `json:"titular" db:"titular"`
	Principal  bool   `json:"principal" db:"principal"`
	Activa     bool   `json:"activa" db:"activa"`
	HasCLABE   bool   `json:"has_clabe" db:"has_clabe"`
}

type PermisoRRHHRecord struct {
	ID          int64      `json:"id" db:"id"`
	TenantID    int64      `json:"tenant_id" db:"tenant_id"`
	EmpleadoID  int64      `json:"empleado_id" db:"empleado_id"`
	AprobadoPor *int64     `json:"aprobado_por" db:"aprobado_por"`
	Tipo        string     `json:"tipo" db:"tipo"`
	Inicio      string     `json:"inicio" db:"inicio"`
	Fin         string     `json:"fin" db:"fin"`
	Dias        float64    `json:"dias" db:"dias"`
	Estado      string     `json:"estado" db:"estado"`
	Motivo      string     `json:"motivo" db:"motivo"`
	AprobadoEn  *time.Time `json:"aprobado_en" db:"aprobado_en"`
}

// IncapacidadSafe strictly omits motivo_cifrado.
type IncapacidadSafe struct {
	ID         int64   `json:"id" db:"id"`
	TenantID   int64   `json:"tenant_id" db:"tenant_id"`
	EmpleadoID int64   `json:"empleado_id" db:"empleado_id"`
	Tipo       string  `json:"tipo" db:"tipo"`
	Inicio     string  `json:"inicio" db:"inicio"`
	Fin        string  `json:"fin" db:"fin"`
	Dias       int     `json:"dias" db:"dias"`
	Folio      *string `json:"folio" db:"folio"`
	Estado     string  `json:"estado" db:"estado"`
}

type NominaDocumentoRecord struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   int64     `json:"tenant_id" db:"tenant_id"`
	CorridaID  int64     `json:"corrida_id" db:"corrida_id"`
	EmpleadoID int64     `json:"empleado_id" db:"empleado_id"`
	Tipo       string    `json:"tipo" db:"tipo"`
	UUID       *string   `json:"uuid" db:"uuid"`
	Estado     string    `json:"estado" db:"estado"`
	Contenido  *string   `json:"contenido" db:"contenido"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

func ListDepartamentos(ctx context.Context, tenantID int64) ([]DepartamentoRecord, error) {
	return SelectInTenant[DepartamentoRecord](ctx, tenantID,
		`select id, coalesce(tenant_id, ?) as tenant_id, nombre, descripcion, es_medico
		 from public.rrhh_departamentos where tenant_id = ? order by nombre asc`,
		tenantID, tenantID,
	)
}

func CreateDepartamento(ctx context.Context, tenantID int64, nombre, descripcion string, esMedico bool) (DepartamentoRecord, error) {
	var out DepartamentoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[DepartamentoRecord](txCtx,
			`insert into public.rrhh_departamentos (tenant_id, nombre, descripcion, es_medico, created_at, updated_at)
			 values (?, ?, ?, ?, now(), now())
			 returning id, tenant_id, nombre, descripcion, es_medico`,
			tenantID, strings.TrimSpace(nombre), nullableStr(descripcion), esMedico,
		)
		return qerr
	})
	return out, err
}

func ListPuestos(ctx context.Context, tenantID int64) ([]PuestoRecord, error) {
	return SelectInTenant[PuestoRecord](ctx, tenantID,
		`select id, coalesce(tenant_id, ?) as tenant_id, nombre, nivel_jerarquico
		 from public.rrhh_puestos where tenant_id = ? order by nivel_jerarquico asc, nombre asc`,
		tenantID, tenantID,
	)
}

func CreatePuesto(ctx context.Context, tenantID int64, nombre string, nivel int) (PuestoRecord, error) {
	if nivel <= 0 {
		nivel = 1
	}
	var out PuestoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PuestoRecord](txCtx,
			`insert into public.rrhh_puestos (tenant_id, nombre, nivel_jerarquico, created_at, updated_at)
			 values (?, ?, ?, now(), now())
			 returning id, tenant_id, nombre, nivel_jerarquico`,
			tenantID, strings.TrimSpace(nombre), nivel,
		)
		return qerr
	})
	return out, err
}

func CreateEmpleadoSafe(ctx context.Context, tenantID, departamentoID, puestoID int64, modalidad string) (EmpleadoRecord, error) {
	if strings.TrimSpace(modalidad) == "" {
		modalidad = "presencial"
	}
	var out EmpleadoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[EmpleadoRecord](txCtx,
			`insert into public.rrhh_empleados
			 (tenant_id, departamento_id, puesto_id, modalidad_trabajo, estado, fecha_contratacion, tolerancia_minutos, created_at, updated_at)
			 values (?, ?, ?, ?, 'activo', current_date, 10, now(), now())
			 returning id, tenant_id, user_id, departamento_id, puesto_id, modalidad_trabajo, estado,
			           to_char(fecha_contratacion, 'YYYY-MM-DD') as fecha_contratacion, tolerancia_minutos`,
			tenantID, departamentoID, puestoID, strings.TrimSpace(modalidad),
		)
		return qerr
	})
	return out, err
}

func ListContratos(ctx context.Context, tenantID int64, limit int) ([]ContratoRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[ContratoRecord](ctx, tenantID,
		`select id, tenant_id, empleado_id, tipo, to_char(inicio, 'YYYY-MM-DD') as inicio,
		        to_char(fin, 'YYYY-MM-DD') as fin, salario_base::float8 as salario_base, jornada, estado
		 from public.rrhh_contratos where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateContrato(ctx context.Context, tenantID, empleadoID int64, tipo, inicio string, salarioBase float64, jornada string) (ContratoRecord, error) {
	if strings.TrimSpace(tipo) == "" {
		tipo = "indeterminado"
	}
	if strings.TrimSpace(inicio) == "" {
		inicio = time.Now().UTC().Format("2006-01-02")
	}
	var out ContratoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[ContratoRecord](txCtx,
			`insert into public.rrhh_contratos
			 (tenant_id, empleado_id, tipo, inicio, salario_base, jornada, estado, created_at, updated_at)
			 values (?, ?, ?, ?::date, ?, ?, 'vigente', now(), now())
			 returning id, tenant_id, empleado_id, tipo, to_char(inicio, 'YYYY-MM-DD') as inicio,
			           to_char(fin, 'YYYY-MM-DD') as fin, salario_base::float8 as salario_base, jornada, estado`,
			tenantID, empleadoID, strings.TrimSpace(tipo), inicio, roundCents(salarioBase), nullableStr(jornada),
		)
		return qerr
	})
	return out, err
}

func ListCuentasBancariasSafe(ctx context.Context, tenantID int64, limit int) ([]CuentaBancariaSafe, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[CuentaBancariaSafe](ctx, tenantID,
		`select id, tenant_id, empleado_id, banco, titular, principal, activa,
		        (clabe_cifrada is not null and clabe_cifrada <> '') as has_clabe
		 from public.rrhh_cuentas_bancarias where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateCuentaBancariaSafe(ctx context.Context, tenantID, empleadoID int64, banco, titular, cuentaEnc, clabeEnc string, principal bool) (CuentaBancariaSafe, error) {
	var out CuentaBancariaSafe
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[CuentaBancariaSafe](txCtx,
			`insert into public.rrhh_cuentas_bancarias
			 (tenant_id, empleado_id, banco, cuenta_cifrada, clabe_cifrada, titular, principal, activa, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, true, now(), now())
			 returning id, tenant_id, empleado_id, banco, titular, principal, activa,
			           (clabe_cifrada is not null and clabe_cifrada <> '') as has_clabe`,
			tenantID, empleadoID, strings.TrimSpace(banco), cuentaEnc, nullableStr(clabeEnc), strings.TrimSpace(titular), principal,
		)
		return qerr
	})
	return out, err
}

func ListPermisosRRHH(ctx context.Context, tenantID int64, limit int) ([]PermisoRRHHRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[PermisoRRHHRecord](ctx, tenantID,
		`select id, tenant_id, empleado_id, aprobado_por, tipo, to_char(inicio, 'YYYY-MM-DD') as inicio,
		        to_char(fin, 'YYYY-MM-DD') as fin, dias::float8 as dias, estado, motivo, aprobado_en
		 from public.rrhh_permisos where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreatePermisoRRHH(ctx context.Context, tenantID, empleadoID int64, tipo, inicio, fin string, dias float64, motivo string) (PermisoRRHHRecord, error) {
	if strings.TrimSpace(tipo) == "" {
		tipo = "vacaciones"
	}
	if dias <= 0 {
		dias = 1
	}
	var out PermisoRRHHRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PermisoRRHHRecord](txCtx,
			`insert into public.rrhh_permisos
			 (tenant_id, empleado_id, tipo, inicio, fin, dias, estado, motivo, created_at, updated_at)
			 values (?, ?, ?, ?::date, ?::date, ?, 'pendiente', ?, now(), now())
			 returning id, tenant_id, empleado_id, aprobado_por, tipo, to_char(inicio, 'YYYY-MM-DD') as inicio,
			           to_char(fin, 'YYYY-MM-DD') as fin, dias::float8 as dias, estado, motivo, aprobado_en`,
			tenantID, empleadoID, strings.TrimSpace(tipo), inicio, fin, dias, strings.TrimSpace(motivo),
		)
		return qerr
	})
	return out, err
}

func ApprovePermisoRRHH(ctx context.Context, tenantID, userID, permisoID int64) (PermisoRRHHRecord, error) {
	var out PermisoRRHHRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PermisoRRHHRecord](txCtx,
			`update public.rrhh_permisos set estado = 'aprobado', aprobado_por = ?, aprobado_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, empleado_id, aprobado_por, tipo, to_char(inicio, 'YYYY-MM-DD') as inicio,
			           to_char(fin, 'YYYY-MM-DD') as fin, dias::float8 as dias, estado, motivo, aprobado_en`,
			userID, tenantID, permisoID,
		)
		return qerr
	})
	return out, err
}

func ListIncapacidadesSafe(ctx context.Context, tenantID int64, limit int) ([]IncapacidadSafe, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[IncapacidadSafe](ctx, tenantID,
		`select id, tenant_id, empleado_id, tipo, to_char(inicio, 'YYYY-MM-DD') as inicio,
		        to_char(fin, 'YYYY-MM-DD') as fin, dias, folio, estado
		 from public.rrhh_incapacidades where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateIncapacidadSafe(ctx context.Context, tenantID, empleadoID int64, tipo, inicio, fin string, dias int, folio, motivoEnc string) (IncapacidadSafe, error) {
	if strings.TrimSpace(tipo) == "" {
		tipo = "enfermedad_general"
	}
	if dias <= 0 {
		dias = 1
	}
	var out IncapacidadSafe
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[IncapacidadSafe](txCtx,
			`insert into public.rrhh_incapacidades
			 (tenant_id, empleado_id, tipo, inicio, fin, dias, folio, motivo_cifrado, estado, created_at, updated_at)
			 values (?, ?, ?, ?::date, ?::date, ?, ?, ?, 'registrada', now(), now())
			 returning id, tenant_id, empleado_id, tipo, to_char(inicio, 'YYYY-MM-DD') as inicio,
			           to_char(fin, 'YYYY-MM-DD') as fin, dias, folio, estado`,
			tenantID, empleadoID, strings.TrimSpace(tipo), inicio, fin, dias, nullableStr(folio), nullableStr(motivoEnc),
		)
		return qerr
	})
	return out, err
}

func CloseNominaCorrida(ctx context.Context, tenantID, corridaID int64) (NominaCorrida, error) {
	var out NominaCorrida
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[NominaCorrida](txCtx,
			`select id, tenant_id, periodo_id, estado, entrada_hash, aprobada_en, cerrada_en, coalesce(created_at, now()) as created_at
			 from public.nomina_corridas where tenant_id = ? and id = ? for update`,
			tenantID, corridaID,
		)
		if err != nil {
			return err
		}
		if cur.Estado != "aprobada" {
			return ErrCorridaNotApproved
		}
		out, err = db.SelectOne[NominaCorrida](txCtx,
			`update public.nomina_corridas set estado = 'cerrada', cerrada_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, periodo_id, estado, entrada_hash, aprobada_en, cerrada_en, coalesce(created_at, now()) as created_at`,
			tenantID, corridaID,
		)
		return err
	})
	return out, err
}

func CreateNominaDocumento(ctx context.Context, tenantID, corridaID, empleadoID int64, uuidSAT, xmlContent string) (NominaDocumentoRecord, error) {
	var out NominaDocumentoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[NominaDocumentoRecord](txCtx,
			`insert into public.nomina_documentos
			 (tenant_id, corrida_id, empleado_id, tipo, uuid, estado, contenido, created_at, updated_at)
			 values (?, ?, ?, 'cfdi_nomina', ?, 'timbrado', ?, now(), now())
			 returning id, tenant_id, corrida_id, empleado_id, tipo, uuid, estado, contenido, coalesce(created_at, now()) as created_at`,
			tenantID, corridaID, empleadoID, nullableStr(uuidSAT), nullableStr(xmlContent),
		)
		return qerr
	})
	return out, err
}

func GetNominaDocumento(ctx context.Context, tenantID, docID int64) (NominaDocumentoRecord, error) {
	var out NominaDocumentoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[NominaDocumentoRecord](txCtx,
			`select id, tenant_id, corrida_id, empleado_id, tipo, uuid, estado, contenido, coalesce(created_at, now()) as created_at
			 from public.nomina_documentos where tenant_id = ? and id = ?`,
			tenantID, docID,
		)
		return qerr
	})
	return out, err
}
