package actions

import (
	"context"
	"math"
	"time"

	"go.laravel.com/db"
)

type DoctorProductivityKPI struct {
	DoctorID        int64   `json:"doctor_id" db:"doctor_id"`
	DoctorName      string  `json:"doctor_name" db:"doctor_name"`
	CitasTotales    int     `json:"citas_totales" db:"citas_totales"`
	CitasAtendidas  int     `json:"citas_atendidas" db:"citas_atendidas"`
	CitasCanceladas int     `json:"citas_canceladas" db:"citas_canceladas"`
	RecetasEmitidas int     `json:"recetas_emitidas" db:"recetas_emitidas"`
	AsistenciaPct   float64 `json:"asistencia_pct" db:"-"`
}

type ConsultorioKPI struct {
	ConsultorioID   int64   `json:"consultorio_id" db:"consultorio_id"`
	ConsultorioName string  `json:"consultorio_name" db:"consultorio_name"`
	Especialidad    string  `json:"especialidad" db:"especialidad"`
	CitasTotales    int     `json:"citas_totales" db:"citas_totales"`
	CitasAtendidas  int     `json:"citas_atendidas" db:"citas_atendidas"`
	AsistenciaPct   float64 `json:"asistencia_pct" db:"-"`
}

type WarehouseInventoryKPI struct {
	AlmacenID        int64   `json:"almacen_id" db:"almacen_id"`
	Nombre           string  `json:"nombre" db:"nombre"`
	Tipo             string  `json:"tipo" db:"tipo"`
	LotesActivos     int     `json:"lotes_activos" db:"lotes_activos"`
	Unidades         int     `json:"unidades" db:"unidades"`
	ValorEstimadoMXN float64 `json:"valor_estimado_mxn" db:"valor_estimado_mxn"`
	PorCaducar30Dias int     `json:"por_caducar_30_dias" db:"por_caducar_30_dias"`
}

type SupplierPurchaseKPI struct {
	ProveedorID      int64   `json:"proveedor_id" db:"proveedor_id"`
	RazonSocial      string  `json:"razon_social" db:"razon_social"`
	OrdenesTotales   int     `json:"ordenes_totales" db:"ordenes_totales"`
	OrdenesRecibidas int     `json:"ordenes_recibidas" db:"ordenes_recibidas"`
	MontoTotalMXN    float64 `json:"monto_total_mxn" db:"monto_total_mxn"`
}

type ClinicIndicators struct {
	From string `json:"from"`
	To   string `json:"to"`

	// Agenda y asistencia (clientes que llegan después de agendar)
	CitasAgendadas      int     `json:"citas_agendadas"`
	CitasConfirmadas    int     `json:"citas_confirmadas"`
	CitasAtendidas      int     `json:"citas_atendidas"`
	CitasCanceladas     int     `json:"citas_canceladas"`
	CitasNoShow         int     `json:"citas_no_show"`
	ConfirmadasWhatsApp int     `json:"confirmadas_whatsapp"`
	TasaAsistenciaPct   float64 `json:"tasa_asistencia_pct"`
	TasaNoShowPct       float64 `json:"tasa_no_show_pct"`
	PacientesUnicos     int     `json:"pacientes_unicos"`

	// Cobros e ingresos
	VentasPOSCount       int     `json:"ventas_pos_count"`
	VentasPOSTotalMXN    float64 `json:"ventas_pos_total_mxn"`
	TicketPromedioMXN    float64 `json:"ticket_promedio_mxn"`
	HonorariosTotalMXN   float64 `json:"honorarios_total_mxn"`
	CotizacionesCount    int     `json:"cotizaciones_count"`
	CotizacionesTotalMXN float64 `json:"cotizaciones_total_mxn"`

	// Farmacia, recetas, CEDIS y compras
	RecetasElectronicas  int     `json:"recetas_electronicas"`
	RecetasSolicitadas   int     `json:"recetas_solicitadas"`
	RecetasSurtidas      int     `json:"recetas_surtidas"`
	TasaSurtidoPct       float64 `json:"tasa_surtido_pct"`
	ComprasOrdenesTotal  int     `json:"compras_ordenes_total"`
	ComprasEntregadas    int     `json:"compras_entregadas"`
	ComprasPendientes    int     `json:"compras_pendientes"`
	ComprasMontoTotalMXN float64 `json:"compras_monto_total_mxn"`
	TasaEntregaProvPct   float64 `json:"tasa_entrega_prov_pct"`

	// Hospital y almacenamiento de archivos
	CamasTotales       int     `json:"camas_totales"`
	CamasOcupadas      int     `json:"camas_ocupadas"`
	OcupacionCamasPct  float64 `json:"ocupacion_camas_pct"`
	UrgenciasEpisodios int     `json:"urgencias_episodios"`
	StorageUsedBytes   int64   `json:"storage_used_bytes"`
	AttachmentsCount   int     `json:"attachments_count"`

	// Desgloses
	PorDoctor      []DoctorProductivityKPI `json:"por_doctor"`
	PorConsultorio []ConsultorioKPI        `json:"por_consultorio"`
	Almacenes      []WarehouseInventoryKPI `json:"almacenes"`
	Proveedores    []SupplierPurchaseKPI   `json:"proveedores"`
}

type PlanBreakdownKPI struct {
	PlanNombre     string  `json:"plan_nombre" db:"plan_nombre"`
	DeploymentMode string  `json:"deployment_mode" db:"deployment_mode"`
	TenantsCount   int     `json:"tenants_count" db:"tenants_count"`
	MRRMXN         float64 `json:"mrr_mxn" db:"mrr_mxn"`
}

type TenantStorageKPI struct {
	TenantID         int64  `json:"tenant_id" db:"tenant_id"`
	TenantName       string `json:"tenant_name" db:"tenant_name"`
	AttachmentsCount int    `json:"attachments_count" db:"attachments_count"`
	SizeBytes        int64  `json:"size_bytes" db:"size_bytes"`
}

type PlatformSaaSIndicators struct {
	From                    string             `json:"from"`
	To                      string             `json:"to"`
	TenantsActivos          int                `json:"tenants_activos"`
	TenantsSuspendidos      int                `json:"tenants_suspendidos"`
	SuscripcionesActivas    int                `json:"suscripciones_activas"`
	SuscripcionesPagadas    int                `json:"suscripciones_pagadas"`
	SuscripcionesPendientes int                `json:"suscripciones_pendientes"`
	PorVencer30Dias         int                `json:"por_vencer_30_dias"`
	MRREstimadoMXN          float64            `json:"mrr_estimado_mxn"`
	AddonsIngresosMXN       float64            `json:"addons_ingresos_mxn"`
	SoporteGrantsPeriodo    int                `json:"soporte_grants_periodo"`
	SoporteSesionesPeriodo  int                `json:"soporte_sesiones_periodo"`
	SoporteSesionesActivas  int                `json:"soporte_sesiones_activas"`
	TotalStorageBytes       int64              `json:"total_storage_bytes"`
	TenantsPorPlan          []PlanBreakdownKPI `json:"tenants_por_plan"`
	StoragePorTenant        []TenantStorageKPI `json:"storage_por_tenant"`
}

func tableExists(ctx context.Context, fqName string) bool {
	type regRow struct {
		Reg *string `db:"reg"`
	}
	r, err := db.SelectOne[regRow](ctx, `select to_regclass(?)::text as reg`, fqName)
	return err == nil && r.Reg != nil && *r.Reg != ""
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func pct(num, den int) float64 {
	if den <= 0 {
		return 0
	}
	return round1(float64(num) * 100.0 / float64(den))
}

func GetClinicIndicators(ctx context.Context, tenantID int64, from, to time.Time) ClinicIndicators {
	out := ClinicIndicators{
		From:           from.Format("2006-01-02"),
		To:             to.Format("2006-01-02"),
		PorDoctor:      []DoctorProductivityKPI{},
		PorConsultorio: []ConsultorioKPI{},
		Almacenes:      []WarehouseInventoryKPI{},
		Proveedores:    []SupplierPurchaseKPI{},
	}
	endExclusive := to.AddDate(0, 0, 1)

	// 1. Agenda: asistencia, no-show, confirmaciones WhatsApp, productividad por doctor y consultorio
	if tableExists(ctx, "salud.agenda_citas") {
		type agendaAgg struct {
			Total         int `db:"total"`
			Confirmadas   int `db:"confirmadas"`
			Atendidas     int `db:"atendidas"`
			Canceladas    int `db:"canceladas"`
			NoShow        int `db:"no_show"`
			ConfirmWA     int `db:"confirm_wa"`
			PacientesUniq int `db:"pacientes_uniq"`
		}
		if a, err := db.SelectOne[agendaAgg](ctx,
			`select
			   count(*)::int as total,
			   count(*) filter (where lower(estado) in ('confirmada','confirmed'))::int as confirmadas,
			   count(*) filter (where lower(estado) in ('completada','completed','atendida'))::int as atendidas,
			   count(*) filter (where lower(estado) in ('cancelada','cancelled'))::int as canceladas,
			   count(*) filter (where lower(estado) in ('programada','scheduled','confirmada','confirmed','no_show') and inicia_en < now())::int as no_show,
			   count(*) filter (where patient_confirmed_at is not null)::int as confirm_wa,
			   count(distinct coalesce(paciente_id::text, lower(coalesce(prospecto_nombre,''))))::int as pacientes_uniq
			 from salud.agenda_citas
			 where tenant_id = ? and inicia_en >= ? and inicia_en < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.CitasAgendadas = a.Total
			out.CitasConfirmadas = a.Confirmadas
			out.CitasAtendidas = a.Atendidas
			out.CitasCanceladas = a.Canceladas
			out.CitasNoShow = a.NoShow
			out.ConfirmadasWhatsApp = a.ConfirmWA
			out.PacientesUnicos = a.PacientesUniq
			out.TasaAsistenciaPct = pct(a.Atendidas, a.Total)
			out.TasaNoShowPct = pct(a.NoShow, a.Total)
		}

		if docs, err := db.Select[DoctorProductivityKPI](ctx,
			`select
			   coalesce(c.profesional_id, 0) as doctor_id,
			   coalesce(u.name, 'Sin médico asignado') as doctor_name,
			   count(*)::int as citas_totales,
			   count(*) filter (where lower(c.estado) in ('completada','completed','atendida'))::int as citas_atendidas,
			   count(*) filter (where lower(c.estado) in ('cancelada','cancelled'))::int as citas_canceladas,
			   0::int as recetas_emitidas
			 from salud.agenda_citas c
			 left join public.users u on u.id = c.profesional_id
			 where c.tenant_id = ? and c.inicia_en >= ? and c.inicia_en < ?
			 group by c.profesional_id, u.name
			 order by citas_atendidas desc, citas_totales desc
			 limit 25`,
			tenantID, from, endExclusive,
		); err == nil {
			for i := range docs {
				docs[i].AsistenciaPct = pct(docs[i].CitasAtendidas, docs[i].CitasTotales)
			}
			out.PorDoctor = docs
		}

		if tableExists(ctx, "salud.consultorios") {
			if cons, err := db.Select[ConsultorioKPI](ctx,
				`select
				   coalesce(c.consultorio_id, 0) as consultorio_id,
				   coalesce(co.nombre, 'Sin consultorio asignado') as consultorio_name,
				   coalesce(co.especialidad, 'General') as especialidad,
				   count(*)::int as citas_totales,
				   count(*) filter (where lower(c.estado) in ('completada','completed','atendida'))::int as citas_atendidas
				 from salud.agenda_citas c
				 left join salud.consultorios co on co.id = c.consultorio_id
				 where c.tenant_id = ? and c.inicia_en >= ? and c.inicia_en < ?
				 group by c.consultorio_id, co.nombre, co.especialidad
				 order by citas_atendidas desc, citas_totales desc
				 limit 25`,
				tenantID, from, endExclusive,
			); err == nil {
				for i := range cons {
					cons[i].AsistenciaPct = pct(cons[i].CitasAtendidas, cons[i].CitasTotales)
				}
				out.PorConsultorio = cons
			}
		}
	}

	// 2. Cobros e ingresos (POS, honorarios, cotizaciones)
	if tableExists(ctx, "salud.pos_ventas") {
		type posAgg struct {
			C     int     `db:"c"`
			Total float64 `db:"total"`
		}
		if p, err := db.SelectOne[posAgg](ctx,
			`select count(*)::int as c, coalesce(sum(total), 0)::float8 as total
			 from salud.pos_ventas
			 where tenant_id = ? and estado = 'pagada' and created_at >= ? and created_at < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.VentasPOSCount = p.C
			out.VentasPOSTotalMXN = p.Total
			if p.C > 0 {
				out.TicketPromedioMXN = math.Round((p.Total/float64(p.C))*100) / 100
			}
		}
	}
	if tableExists(ctx, "salud.liquidaciones_honorarios") {
		type honAgg struct {
			Total float64 `db:"total"`
		}
		if h, err := db.SelectOne[honAgg](ctx,
			`select coalesce(sum(total_honorarios), 0)::float8 as total
			 from salud.liquidaciones_honorarios
			 where tenant_id = ? and estado = 'pagado' and coalesce(pagado_en, updated_at) >= ? and coalesce(pagado_en, updated_at) < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.HonorariosTotalMXN = h.Total
		}
	}
	if tableExists(ctx, "salud.cotizaciones") {
		type cotAgg struct {
			C     int     `db:"c"`
			Total float64 `db:"total"`
		}
		if q, err := db.SelectOne[cotAgg](ctx,
			`select count(*)::int as c, coalesce(sum(total), 0)::float8 as total
			 from salud.cotizaciones
			 where tenant_id = ? and created_at >= ? and created_at < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.CotizacionesCount = q.C
			out.CotizacionesTotalMXN = q.Total
		}
	}

	// 3. Farmacia: recetas electrónicas, surtido de recetas, inventario Farmacia vs CEDIS
	if tableExists(ctx, "public.electronic_prescriptions") {
		type cnt struct {
			C int `db:"c"`
		}
		if r, err := db.SelectOne[cnt](ctx,
			`select count(*)::int as c from public.electronic_prescriptions where tenant_id = ? and created_at >= ? and created_at < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.RecetasElectronicas = r.C
		}
	}
	if tableExists(ctx, "salud.receta_solicitudes") {
		type cnt struct {
			C int `db:"c"`
		}
		if r, err := db.SelectOne[cnt](ctx,
			`select count(*)::int as c from salud.receta_solicitudes where tenant_id = ? and enviada_en >= ? and enviada_en < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.RecetasSolicitadas = r.C
		}
		if tableExists(ctx, "salud.receta_entregas") {
			if r, err := db.SelectOne[cnt](ctx,
				`select count(distinct e.solicitud_id)::int as c
				 from salud.receta_entregas e
				 join salud.receta_solicitudes s on s.id = e.solicitud_id and s.tenant_id = e.tenant_id
				 where e.tenant_id = ?
				   and coalesce(e.tipo, 'surtido') <> 'devolucion'
				   and s.enviada_en >= ? and s.enviada_en < ?`,
				tenantID, from, endExclusive,
			); err == nil {
				out.RecetasSurtidas = r.C
			}
		}
		out.TasaSurtidoPct = pct(out.RecetasSurtidas, out.RecetasSolicitadas)
	}
	if tableExists(ctx, "salud.farmacia_almacenes") && tableExists(ctx, "salud.lotes_medicamentos") {
		if alms, err := db.Select[WarehouseInventoryKPI](ctx,
			`select
			   a.id as almacen_id,
			   a.nombre,
			   coalesce(a.tipo, 'farmacia') as tipo,
			   count(l.id) filter (where coalesce(l.cantidad_disponible,0) > 0)::int as lotes_activos,
			   coalesce(sum(l.cantidad_disponible), 0)::int as unidades,
			   coalesce(sum(coalesce(l.cantidad_disponible,0) * coalesce(l.costo_unitario,0)), 0)::float8 as valor_estimado_mxn,
			   count(l.id) filter (where coalesce(l.cantidad_disponible,0) > 0 and l.fecha_caducidad <= current_date + interval '30 days')::int as por_caducar_30_dias
			 from salud.farmacia_almacenes a
			 left join salud.lotes_medicamentos l on l.almacen_id = a.id and l.tenant_id = a.tenant_id
			 where a.tenant_id = ?
			 group by a.id, a.nombre, a.tipo
			 order by a.tipo asc, a.nombre asc`,
			tenantID,
		); err == nil {
			out.Almacenes = alms
		}
	}

	// 4. Compras a proveedores y entrega de mercancía
	if tableExists(ctx, "salud.compras_ordenes") {
		type compAgg struct {
			Total      int     `db:"total"`
			Entregadas int     `db:"entregadas"`
			Monto      float64 `db:"monto"`
		}
		if co, err := db.SelectOne[compAgg](ctx,
			`select
			   count(*)::int as total,
			   count(*) filter (where lower(coalesce(estado,'')) in ('recibida','entregada','completada','cerrada'))::int as entregadas,
			   coalesce(sum(total), 0)::float8 as monto
			 from salud.compras_ordenes
			 where tenant_id = ? and created_at >= ? and created_at < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.ComprasOrdenesTotal = co.Total
			out.ComprasEntregadas = co.Entregadas
			out.ComprasPendientes = co.Total - co.Entregadas
			out.ComprasMontoTotalMXN = co.Monto
			out.TasaEntregaProvPct = pct(co.Entregadas, co.Total)
		}

		if tableExists(ctx, "salud.compras_proveedores") {
			if provs, err := db.Select[SupplierPurchaseKPI](ctx,
				`select
				   p.id as proveedor_id,
				   p.razon_social,
				   count(o.id)::int as ordenes_totales,
				   count(o.id) filter (where lower(coalesce(o.estado,'')) in ('recibida','entregada','completada','cerrada'))::int as ordenes_recibidas,
				   coalesce(sum(o.total), 0)::float8 as monto_total_mxn
				 from salud.compras_proveedores p
				 left join salud.compras_ordenes o on o.proveedor_id = p.id and o.tenant_id = p.tenant_id and o.created_at >= ? and o.created_at < ?
				 where p.tenant_id = ?
				 group by p.id, p.razon_social
				 order by monto_total_mxn desc, ordenes_totales desc
				 limit 20`,
				from, endExclusive, tenantID,
			); err == nil {
				out.Proveedores = provs
			}
		}
	}

	// 5. Hospitalización y almacenamiento de archivos
	if tableExists(ctx, "salud.camas") {
		type camaAgg struct {
			Total    int `db:"total"`
			Ocupadas int `db:"ocupadas"`
		}
		if c, err := db.SelectOne[camaAgg](ctx,
			`select count(*)::int as total,
			        count(*) filter (where lower(coalesce(estado,'')) in ('ocupada','occupied'))::int as ocupadas
			 from salud.camas where tenant_id = ?`,
			tenantID,
		); err == nil {
			out.CamasTotales = c.Total
			out.CamasOcupadas = c.Ocupadas
			out.OcupacionCamasPct = pct(c.Ocupadas, c.Total)
		}
	}
	if tableExists(ctx, "public.urgencias_episodios") {
		type cnt struct {
			C int `db:"c"`
		}
		if u, err := db.SelectOne[cnt](ctx,
			`select count(*)::int as c from public.urgencias_episodios where tenant_id = ? and created_at >= ? and created_at < ?`,
			tenantID, from, endExclusive,
		); err == nil {
			out.UrgenciasEpisodios = u.C
		}
	}
	if tableExists(ctx, "public.clinical_attachments") {
		type stAgg struct {
			C     int   `db:"c"`
			Bytes int64 `db:"bytes"`
		}
		if s, err := db.SelectOne[stAgg](ctx,
			`select count(*)::int as c, coalesce(sum(size_bytes),0)::bigint as bytes
			 from public.clinical_attachments where tenant_id = ?`,
			tenantID,
		); err == nil {
			out.AttachmentsCount = s.C
			out.StorageUsedBytes = s.Bytes
		}
	}

	return out
}

func GetPlatformSaaSIndicators(ctx context.Context, from, to time.Time) PlatformSaaSIndicators {
	out := PlatformSaaSIndicators{
		From:             from.Format("2006-01-02"),
		To:               to.Format("2006-01-02"),
		TenantsPorPlan:   []PlanBreakdownKPI{},
		StoragePorTenant: []TenantStorageKPI{},
	}
	endExclusive := to.AddDate(0, 0, 1)

	type tAgg struct {
		Activos     int `db:"activos"`
		Suspendidos int `db:"suspendidos"`
	}
	if t, err := db.SelectOne[tAgg](ctx,
		`select count(*) filter (where is_active = true)::int as activos,
		        count(*) filter (where is_active = false)::int as suspendidos
		 from public.tenants`,
	); err == nil {
		out.TenantsActivos = t.Activos
		out.TenantsSuspendidos = t.Suspendidos
	}

	if tableExists(ctx, "public.suscripciones") {
		type sAgg struct {
			Activas    int     `db:"activas"`
			Pagadas    int     `db:"pagadas"`
			Pendientes int     `db:"pendientes"`
			PorVencer  int     `db:"por_vencer"`
			MRR        float64 `db:"mrr"`
		}
		if s, err := db.SelectOne[sAgg](ctx,
			`select
			   count(*) filter (where estado = 'activa')::int as activas,
			   count(*) filter (where estado = 'activa' and lower(coalesce(estado_pago,'')) = 'pagado')::int as pagadas,
			   count(*) filter (where estado = 'activa' and lower(coalesce(estado_pago,'')) <> 'pagado')::int as pendientes,
			   count(*) filter (where estado = 'activa' and fecha_fin is not null and fecha_fin between current_date and current_date + interval '30 days')::int as por_vencer,
			   coalesce(sum(case when estado = 'activa' then case when lower(ciclo) = 'anual' then precio_pactado / 12.0 else precio_pactado end else 0 end), 0)::float8 as mrr
			 from public.suscripciones`,
		); err == nil {
			out.SuscripcionesActivas = s.Activas
			out.SuscripcionesPagadas = s.Pagadas
			out.SuscripcionesPendientes = s.Pendientes
			out.PorVencer30Dias = s.PorVencer
			out.MRREstimadoMXN = math.Round(s.MRR*100) / 100
		}

		if plans, err := db.Select[PlanBreakdownKPI](ctx,
			`select
			   p.nombre as plan_nombre,
			   coalesce(p.deployment_mode, 'saas') as deployment_mode,
			   count(distinct s.tenant_id)::int as tenants_count,
			   coalesce(sum(case when lower(s.ciclo) = 'anual' then s.precio_pactado / 12.0 else s.precio_pactado end), 0)::float8 as mrr_mxn
			 from public.planes p
			 left join public.suscripciones s on s.plan_id = p.id and s.estado = 'activa'
			 group by p.id, p.nombre, p.deployment_mode
			 order by tenants_count desc, p.id asc`,
		); err == nil {
			out.TenantsPorPlan = plans
		}
	}

	if tableExists(ctx, "public.tenant_addons") {
		type aAgg struct {
			Total float64 `db:"total"`
		}
		if a, err := db.SelectOne[aAgg](ctx, `select coalesce(sum(precio),0)::float8 as total from public.tenant_addons where is_active = true`); err == nil {
			out.AddonsIngresosMXN = a.Total
		}
	}

	if tableExists(ctx, "public.support_grants") {
		type cnt struct {
			C int `db:"c"`
		}
		if g, err := db.SelectOne[cnt](ctx, `select count(*)::int as c from public.support_grants where created_at >= ? and created_at < ?`, from, endExclusive); err == nil {
			out.SoporteGrantsPeriodo = g.C
		}
	}
	if tableExists(ctx, "public.support_sessions") {
		type supAgg struct {
			Periodo int `db:"periodo"`
			Activas int `db:"activas"`
		}
		if s, err := db.SelectOne[supAgg](ctx,
			`select
			   count(*) filter (where started_at >= ? and started_at < ?)::int as periodo,
			   count(*) filter (where ended_at is null and expires_at > now())::int as activas
			 from public.support_sessions`,
			from, endExclusive,
		); err == nil {
			out.SoporteSesionesPeriodo = s.Periodo
			out.SoporteSesionesActivas = s.Activas
		}
	}

	if tableExists(ctx, "public.clinical_attachments") {
		type totalRow struct {
			Bytes int64 `db:"bytes"`
		}
		if tot, err := db.SelectOne[totalRow](ctx, `select coalesce(sum(size_bytes), 0)::bigint as bytes from public.clinical_attachments`); err == nil {
			out.TotalStorageBytes = tot.Bytes
		}
		if rows, err := db.Select[TenantStorageKPI](ctx,
			`select t.id as tenant_id, t.name as tenant_name,
			        count(a.id)::int as attachments_count,
			        coalesce(sum(a.size_bytes), 0)::bigint as size_bytes
			 from public.tenants t
			 left join public.clinical_attachments a on a.tenant_id = t.id
			 group by t.id, t.name
			 order by size_bytes desc, t.id asc
			 limit 25`,
		); err == nil {
			out.StoragePorTenant = rows
		}
	}

	return out
}
