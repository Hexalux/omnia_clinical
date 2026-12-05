package legacy

import (
	"context"
	"math"
	"time"
)

type LiquidacionHonorario struct {
	ID                    int64      `json:"id" db:"id"`
	TenantID              int64      `json:"tenant_id" db:"tenant_id"`
	ProfesionalID         int64      `json:"profesional_id" db:"profesional_id"`
	PeriodoInicio         string     `json:"periodo_inicio" db:"periodo_inicio"`
	PeriodoFin            string     `json:"periodo_fin" db:"periodo_fin"`
	TotalCobrado          float64    `json:"total_cobrado" db:"total_cobrado"`
	TotalComisionBancaria float64    `json:"total_comision_bancaria" db:"total_comision_bancaria"`
	TotalNeto             float64    `json:"total_neto" db:"total_neto"`
	TotalHonorarios       float64    `json:"total_honorarios" db:"total_honorarios"`
	NumeroCobros          int        `json:"numero_cobros" db:"numero_cobros"`
	Estado                string     `json:"estado" db:"estado"`
	GeneradaEn            *time.Time `json:"generada_en" db:"generada_en"`
	PagadaEn              *time.Time `json:"pagada_en" db:"pagada_en"`
}

type ComisionBancaria struct {
	ID            int64   `json:"id" db:"id"`
	TenantID      int64   `json:"tenant_id" db:"tenant_id"`
	Metodo        string  `json:"metodo" db:"metodo"`
	PlazoMeses    int     `json:"plazo_meses" db:"plazo_meses"`
	Porcentaje    float64 `json:"porcentaje" db:"porcentaje"`
	CuotaFija     float64 `json:"cuota_fija" db:"cuota_fija"`
	IncluyeIVA    bool    `json:"incluye_iva" db:"incluye_iva"`
	PorcentajeIVA float64 `json:"porcentaje_iva" db:"porcentaje_iva"`
	Activo        bool    `json:"activo" db:"activo"`
}

type CotizacionRecord struct {
	ID               int64     `json:"id" db:"id"`
	TenantID         int64     `json:"tenant_id" db:"tenant_id"`
	Folio            *string   `json:"folio" db:"folio"`
	PacienteID       *int64    `json:"paciente_id" db:"paciente_id"`
	ProspectoNombre  *string   `json:"prospecto_nombre" db:"prospecto_nombre"`
	Subtotal         float64   `json:"subtotal" db:"subtotal"`
	Descuento        float64   `json:"descuento" db:"descuento"`
	IVA              float64   `json:"iva" db:"iva"`
	Total            float64   `json:"total" db:"total"`
	Estado           string    `json:"estado" db:"estado"`
	VigenteHasta     *string   `json:"vigente_hasta" db:"vigente_hasta"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}

// EmpleadoRecord intentionally omits RFC, CURP, NSS, and pin_asistencia_hash.
type EmpleadoRecord struct {
	ID                int64   `json:"id" db:"id"`
	TenantID          int64   `json:"tenant_id" db:"tenant_id"`
	UserID            *int64  `json:"user_id" db:"user_id"`
	DepartamentoID    *int64  `json:"departamento_id" db:"departamento_id"`
	PuestoID          *int64  `json:"puesto_id" db:"puesto_id"`
	ModalidadTrabajo  *string `json:"modalidad_trabajo" db:"modalidad_trabajo"`
	Estado            string  `json:"estado" db:"estado"`
	FechaContratacion *string `json:"fecha_contratacion" db:"fecha_contratacion"`
	ToleranciaMinutos int     `json:"tolerancia_minutos" db:"tolerancia_minutos"`
}

type NominaPeriodo struct {
	ID        int64  `json:"id" db:"id"`
	TenantID  int64  `json:"tenant_id" db:"tenant_id"`
	Inicio    string `json:"inicio" db:"inicio"`
	Fin       string `json:"fin" db:"fin"`
	FechaPago string `json:"fecha_pago" db:"fecha_pago"`
	Estado    string `json:"estado" db:"estado"`
}

type NominaCorrida struct {
	ID          int64      `json:"id" db:"id"`
	TenantID    int64      `json:"tenant_id" db:"tenant_id"`
	PeriodoID   int64      `json:"periodo_id" db:"periodo_id"`
	Estado      string     `json:"estado" db:"estado"`
	EntradaHash *string    `json:"entrada_hash" db:"entrada_hash"`
	AprobadaEn  *time.Time `json:"aprobada_en" db:"aprobada_en"`
	CerradaEn   *time.Time `json:"cerrada_en" db:"cerrada_en"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type HonorarioCalculo struct {
	MontoBruto          float64 `json:"monto_bruto"`
	ComisionBase        float64 `json:"comision_base"`
	IVAComision         float64 `json:"iva_comision"`
	ComisionTotal       float64 `json:"comision_total"`
	NetoClinica         float64 `json:"neto_clinica"`
	PorcentajeHonorario float64 `json:"porcentaje_honorario"`
	MontoHonorario      float64 `json:"monto_honorario"`
	RemanenteClinica    float64 `json:"remanente_clinica"`
}

func roundCents(v float64) float64 {
	return math.Round(v*100) / 100
}

func CalcularHonorarioNeto(montoBruto, pctComision, cuotaFija, pctIVA, pctHonorario float64, incluyeIVA bool) HonorarioCalculo {
	comisionBase := roundCents((montoBruto * pctComision / 100.0) + cuotaFija)
	ivaComision := 0.0
	if !incluyeIVA && pctIVA > 0 {
		ivaComision = roundCents(comisionBase * pctIVA / 100.0)
	}
	comisionTotal := roundCents(comisionBase + ivaComision)
	neto := roundCents(montoBruto - comisionTotal)
	if neto < 0 {
		neto = 0
	}
	honorario := roundCents(neto * pctHonorario / 100.0)
	remanente := roundCents(neto - honorario)
	return HonorarioCalculo{
		MontoBruto:          roundCents(montoBruto),
		ComisionBase:        comisionBase,
		IVAComision:         ivaComision,
		ComisionTotal:       comisionTotal,
		NetoClinica:         neto,
		PorcentajeHonorario: pctHonorario,
		MontoHonorario:      honorario,
		RemanenteClinica:    remanente,
	}
}

func ListLiquidacionesHonorarios(ctx context.Context, tenantID int64, limit int) ([]LiquidacionHonorario, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[LiquidacionHonorario](ctx, tenantID,
		`select id, tenant_id, profesional_id, periodo_inicio::text as periodo_inicio, periodo_fin::text as periodo_fin,
		        coalesce(total_cobrado,0)::float8 as total_cobrado, coalesce(total_comision_bancaria,0)::float8 as total_comision_bancaria,
		        coalesce(total_neto,0)::float8 as total_neto, coalesce(total_honorarios,0)::float8 as total_honorarios,
		        coalesce(numero_cobros,0) as numero_cobros, estado, generada_en, pagada_en
		 from salud.liquidaciones_honorarios where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListComisionesBancarias(ctx context.Context, tenantID int64) ([]ComisionBancaria, error) {
	return SelectInTenant[ComisionBancaria](ctx, tenantID,
		`select id, tenant_id, metodo, coalesce(plazo_meses,0) as plazo_meses, coalesce(porcentaje,0)::float8 as porcentaje,
		        coalesce(cuota_fija,0)::float8 as cuota_fija, coalesce(incluye_iva,false) as incluye_iva,
		        coalesce(porcentaje_iva,16)::float8 as porcentaje_iva, coalesce(activo,true) as activo
		 from salud.comisiones_bancarias where tenant_id = ? order by metodo asc, plazo_meses asc`,
		tenantID,
	)
}

func ListCotizaciones(ctx context.Context, tenantID int64, limit int) ([]CotizacionRecord, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[CotizacionRecord](ctx, tenantID,
		`select id, tenant_id, folio, paciente_id, prospecto_nombre,
		        coalesce(subtotal,0)::float8 as subtotal, coalesce(descuento,0)::float8 as descuento,
		        coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total,
		        estado, vigente_hasta::text as vigente_hasta, created_at
		 from salud.cotizaciones where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListEmpleadosSafe(ctx context.Context, tenantID int64, limit int) ([]EmpleadoRecord, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[EmpleadoRecord](ctx, tenantID,
		`select id, tenant_id, user_id, departamento_id, puesto_id, modalidad_trabajo, estado,
		        fecha_contratacion::text as fecha_contratacion, coalesce(tolerancia_minutos,0) as tolerancia_minutos
		 from public.rrhh_empleados where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListNominaPeriodos(ctx context.Context, tenantID int64, limit int) ([]NominaPeriodo, error) {
	limit = clampLimit(limit, 30, 100)
	return SelectInTenant[NominaPeriodo](ctx, tenantID,
		`select id, tenant_id, inicio::text as inicio, fin::text as fin, fecha_pago::text as fecha_pago, estado
		 from public.nomina_periodos where tenant_id = ? order by inicio desc limit ?`,
		tenantID, limit,
	)
}

func ListNominaCorridas(ctx context.Context, tenantID int64, limit int) ([]NominaCorrida, error) {
	limit = clampLimit(limit, 30, 100)
	return SelectInTenant[NominaCorrida](ctx, tenantID,
		`select id, tenant_id, periodo_id, estado, entrada_hash, aprobada_en, cerrada_en, created_at
		 from public.nomina_corridas where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}
