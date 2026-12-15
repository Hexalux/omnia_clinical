import { router } from '@inertiajs/react';
import { useState } from 'react';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type DoctorKPI = {
    doctor_id: number;
    doctor_name: string;
    citas_totales: number;
    citas_atendidas: number;
    citas_canceladas: number;
    asistencia_pct: number;
};

type ConsultorioKPI = {
    consultorio_id: number;
    consultorio_name: string;
    especialidad: string;
    citas_totales: number;
    citas_atendidas: number;
    asistencia_pct: number;
};

type WarehouseKPI = {
    almacen_id: number;
    nombre: string;
    tipo: string;
    lotes_activos: number;
    unidades: number;
    valor_estimado_mxn: number;
    por_caducar_30_dias: number;
};

type SupplierKPI = {
    proveedor_id: number;
    razon_social: string;
    ordenes_totales: number;
    ordenes_recibidas: number;
    monto_total_mxn: number;
};

type ClinicKPIs = {
    from: string;
    to: string;
    citas_agendadas: number;
    citas_confirmadas: number;
    citas_atendidas: number;
    citas_canceladas: number;
    citas_no_show: number;
    confirmadas_whatsapp: number;
    tasa_asistencia_pct: number;
    tasa_no_show_pct: number;
    pacientes_unicos: number;
    ventas_pos_count: number;
    ventas_pos_total_mxn: number;
    ticket_promedio_mxn: number;
    honorarios_total_mxn: number;
    cotizaciones_count: number;
    cotizaciones_total_mxn: number;
    recetas_electronicas: number;
    recetas_solicitadas: number;
    recetas_surtidas: number;
    tasa_surtido_pct: number;
    compras_ordenes_total: number;
    compras_entregadas: number;
    compras_pendientes: number;
    compras_monto_total_mxn: number;
    tasa_entrega_prov_pct: number;
    camas_totales: number;
    camas_ocupadas: number;
    ocupacion_camas_pct: number;
    urgencias_episodios: number;
    storage_used_bytes: number;
    attachments_count: number;
    por_doctor: DoctorKPI[];
    por_consultorio: ConsultorioKPI[];
    almacenes: WarehouseKPI[];
    proveedores: SupplierKPI[];
};

type SaaSKPIs = {
    from: string;
    to: string;
    tenants_activos: number;
    tenants_suspendidos: number;
    suscripciones_activas: number;
    suscripciones_pagadas: number;
    suscripciones_pendientes: number;
    por_vencer_30_dias: number;
    mrr_estimado_mxn: number;
    addons_ingresos_mxn: number;
    soporte_grants_periodo: number;
    soporte_sesiones_periodo: number;
    soporte_sesiones_activas: number;
    total_storage_bytes: number;
    tenants_por_plan: { plan_nombre: string; deployment_mode: string; tenants_count: number; mrr_mxn: number }[];
    storage_por_tenant: { tenant_id: number; tenant_name: string; attachments_count: number; size_bytes: number }[];
};

type TabKey = 'clinica' | 'farmacia' | 'cobros' | 'saas';

const mxn = (n: number) =>
    new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(n ?? 0);

const fmtBytes = (b: number) => {
    if (!b || b <= 0) return '0 MB';
    if (b >= 1024 * 1024 * 1024) return `${(b / (1024 * 1024 * 1024)).toFixed(2)} GB`;
    return `${(b / (1024 * 1024)).toFixed(2)} MB`;
};

export default function IndicatorsIndex({
    clinic_kpis,
    saas_kpis = null,
    is_on_premise = false,
    is_super_admin = false,
}: {
    clinic_kpis: ClinicKPIs;
    saas_kpis?: SaaSKPIs | null;
    is_on_premise?: boolean;
    is_super_admin?: boolean;
}) {
    const [from, setFrom] = useState(clinic_kpis.from);
    const [to, setTo] = useState(clinic_kpis.to);
    const [tab, setTab] = useState<TabKey>(is_super_admin && !is_on_premise && saas_kpis ? 'saas' : 'clinica');

    const applyFilter = (e: React.FormEvent) => {
        e.preventDefault();
        router.get('/indicadores', { from, to }, { preserveState: true });
    };

    const tabs: { key: TabKey; label: string }[] = [
        { key: 'clinica', label: 'Agenda, Doctores y Consultorios' },
        { key: 'farmacia', label: 'Farmacia, CEDIS y Proveedores' },
        { key: 'cobros', label: 'Cobros, Hospital y Storage' },
    ];
    if (is_super_admin && saas_kpis) {
        tabs.unshift({ key: 'saas', label: 'Negocio SaaS (Super-Admin)' });
    }

    return (
        <ClinicalLayout title="Indicadores y Reportes (KPIs)">
            <div className="space-y-6">
                {/* Filtro de fechas y exportación */}
                <div className="flex flex-wrap items-end justify-between gap-3 rounded-2xl border border-slate-200 bg-white p-4">
                    <form onSubmit={applyFilter} className="flex flex-wrap items-end gap-3">
                        <div>
                            <label className="block text-[11px] font-semibold uppercase text-slate-500">Desde</label>
                            <input
                                type="date"
                                value={from}
                                onChange={(e) => setFrom(e.target.value)}
                                className="mt-1 rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                            />
                        </div>
                        <div>
                            <label className="block text-[11px] font-semibold uppercase text-slate-500">Hasta</label>
                            <input
                                type="date"
                                value={to}
                                onChange={(e) => setTo(e.target.value)}
                                className="mt-1 rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                            />
                        </div>
                        <button
                            type="submit"
                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                        >
                            Actualizar periodo
                        </button>
                    </form>
                    <div className="flex items-center gap-2">
                        <StatusPill label={is_on_premise ? 'Modo On-Premise' : 'Modo SaaS'} variant="slate" />
                        <a
                            href={`/indicadores/suive-1?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`}
                            className="rounded-lg border border-indigo-300 bg-indigo-50 px-3.5 py-2 text-xs font-semibold text-indigo-800 hover:bg-indigo-100"
                        >
                            Exportar SUIVE-1 (SSA)
                        </a>
                        <a
                            href={`/indicadores/exportar?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`}
                            className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Exportar CSV
                        </a>
                    </div>
                </div>

                {/* Pestañas */}
                <div className="flex flex-wrap gap-2">
                    {tabs.map((t) => (
                        <button
                            key={t.key}
                            type="button"
                            onClick={() => setTab(t.key)}
                            className={`rounded-xl px-4 py-2 text-xs font-semibold transition ${
                                tab === t.key
                                    ? 'bg-slate-900 text-white'
                                    : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                            }`}
                        >
                            {t.label}
                        </button>
                    ))}
                </div>

                {/* TAB SAAS SUPER-ADMIN */}
                {tab === 'saas' && saas_kpis && (
                    <div className="space-y-6">
                        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                            <StatCard label="MRR Estimado" value={mxn(saas_kpis.mrr_estimado_mxn)} sub={`Add-ons: ${mxn(saas_kpis.addons_ingresos_mxn)}`} />
                            <StatCard label="Tenants Activos" value={saas_kpis.tenants_activos} sub={`Suspendidos: ${saas_kpis.tenants_suspendidos}`} />
                            <StatCard
                                label="Suscripciones Pagadas"
                                value={`${saas_kpis.suscripciones_pagadas} / ${saas_kpis.suscripciones_activas}`}
                                sub={`Por vencer (30d): ${saas_kpis.por_vencer_30_dias}`}
                            />
                            <StatCard
                                label="Soporte Autorizado"
                                value={saas_kpis.soporte_sesiones_periodo}
                                sub={`Permisos: ${saas_kpis.soporte_grants_periodo} · Activas: ${saas_kpis.soporte_sesiones_activas}`}
                            />
                        </div>

                        <div className="grid gap-6 lg:grid-cols-2">
                            <SectionCard title="Distribución de Tenants y MRR por Plan" subtitle="SaaS y On-Premise">
                                {saas_kpis.tenants_por_plan.length > 0 ? (
                                    <div className="space-y-2 text-xs">
                                        {saas_kpis.tenants_por_plan.map((p) => (
                                            <div key={p.plan_nombre} className="flex items-center justify-between rounded-xl border border-slate-100 px-3.5 py-2.5">
                                                <div>
                                                    <div className="font-semibold text-slate-900">{p.plan_nombre}</div>
                                                    <div className="text-[11px] text-slate-500">{p.deployment_mode}</div>
                                                </div>
                                                <div className="text-right">
                                                    <div className="font-semibold text-slate-900">{p.tenants_count} clínicas</div>
                                                    <div className="text-[11px] text-emerald-700">{mxn(p.mrr_mxn)} / mes</div>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <EmptyState message="Sin planes con suscripciones activas." />
                                )}
                            </SectionCard>

                            <SectionCard
                                title="Almacenamiento de Archivos por Tenant"
                                subtitle={`Total plataforma: ${fmtBytes(saas_kpis.total_storage_bytes)}`}
                            >
                                {saas_kpis.storage_por_tenant.length > 0 ? (
                                    <div className="space-y-2 text-xs">
                                        {saas_kpis.storage_por_tenant.map((s) => (
                                            <div key={s.tenant_id} className="flex items-center justify-between rounded-xl border border-slate-100 px-3.5 py-2.5">
                                                <span className="font-medium text-slate-900">{s.tenant_name}</span>
                                                <span className="text-slate-600">
                                                    {s.attachments_count} archivos · <strong>{fmtBytes(s.size_bytes)}</strong>
                                                </span>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <EmptyState message="Sin archivos clínicos almacenados aún." />
                                )}
                            </SectionCard>
                        </div>
                    </div>
                )}

                {/* TAB CLÍNICA: AGENDA, ASISTENCIA, DOCTORES Y CONSULTORIOS */}
                {tab === 'clinica' && (
                    <div className="space-y-6">
                        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                            <StatCard
                                label="Asistencia a Citas"
                                value={`${clinic_kpis.tasa_asistencia_pct}%`}
                                sub={`${clinic_kpis.citas_atendidas} atendidas de ${clinic_kpis.citas_agendadas} agendadas`}
                            />
                            <StatCard
                                label="Ausentismo (No-Show)"
                                value={`${clinic_kpis.tasa_no_show_pct}%`}
                                sub={`No-show: ${clinic_kpis.citas_no_show} · Canceladas: ${clinic_kpis.citas_canceladas}`}
                            />
                            <StatCard
                                label="Confirmadas por WhatsApp"
                                value={clinic_kpis.confirmadas_whatsapp}
                                sub={`Confirmadas totales: ${clinic_kpis.citas_confirmadas}`}
                            />
                            <StatCard
                                label="Pacientes Únicos"
                                value={clinic_kpis.pacientes_unicos}
                                sub={`Periodo ${clinic_kpis.from} → ${clinic_kpis.to}`}
                            />
                        </div>

                        <div className="grid gap-6 lg:grid-cols-2">
                            <SectionCard title="Pacientes atendidos por Médico" subtitle="Productividad y tasa de asistencia por profesional">
                                {clinic_kpis.por_doctor.length > 0 ? (
                                    <div className="space-y-2 text-xs">
                                        {clinic_kpis.por_doctor.map((d) => (
                                            <div key={`${d.doctor_id}-${d.doctor_name}`} className="flex items-center justify-between rounded-xl border border-slate-100 px-3.5 py-2.5">
                                                <div>
                                                    <div className="font-semibold text-slate-900">{d.doctor_name}</div>
                                                    <div className="text-[11px] text-slate-500">
                                                        Agendadas: {d.citas_totales} · Canceladas: {d.citas_canceladas}
                                                    </div>
                                                </div>
                                                <div className="text-right">
                                                    <div className="font-semibold text-emerald-700">{d.citas_atendidas} atendidos</div>
                                                    <div className="text-[11px] text-slate-500">{d.asistencia_pct}% asistencia</div>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <EmptyState message="Sin citas registradas en el periodo seleccionado." />
                                )}
                            </SectionCard>

                            <SectionCard title="Pacientes atendidos por Consultorio" subtitle="Ocupación y volumen por consultorio / especialidad">
                                {clinic_kpis.por_consultorio.length > 0 ? (
                                    <div className="space-y-2 text-xs">
                                        {clinic_kpis.por_consultorio.map((c) => (
                                            <div key={`${c.consultorio_id}-${c.consultorio_name}`} className="flex items-center justify-between rounded-xl border border-slate-100 px-3.5 py-2.5">
                                                <div>
                                                    <div className="font-semibold text-slate-900">{c.consultorio_name}</div>
                                                    <div className="text-[11px] text-slate-500">{c.especialidad}</div>
                                                </div>
                                                <div className="text-right">
                                                    <div className="font-semibold text-slate-900">
                                                        {c.citas_atendidas} / {c.citas_totales}
                                                    </div>
                                                    <div className="text-[11px] text-slate-500">{c.asistencia_pct}% asistencia</div>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <EmptyState message="Sin actividad por consultorio en este periodo." />
                                )}
                            </SectionCard>
                        </div>
                    </div>
                )}

                {/* TAB FARMACIA, CEDIS Y PROVEEDORES */}
                {tab === 'farmacia' && (
                    <div className="space-y-6">
                        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                            <StatCard
                                label="Surtido de Recetas"
                                value={`${clinic_kpis.tasa_surtido_pct}%`}
                                sub={`${clinic_kpis.recetas_surtidas} surtidas de ${clinic_kpis.recetas_solicitadas} solicitadas`}
                            />
                            <StatCard
                                label="Recetas Electrónicas QR"
                                value={clinic_kpis.recetas_electronicas}
                                sub="Emitidas en el periodo"
                            />
                            <StatCard
                                label="Entrega de Proveedores"
                                value={`${clinic_kpis.tasa_entrega_prov_pct}%`}
                                sub={`${clinic_kpis.compras_entregadas} recibidas · ${clinic_kpis.compras_pendientes} pendientes`}
                            />
                            <StatCard
                                label="Monto en Compras"
                                value={mxn(clinic_kpis.compras_monto_total_mxn)}
                                sub={`${clinic_kpis.compras_ordenes_total} órdenes de compra`}
                            />
                        </div>

                        <div className="grid gap-6 lg:grid-cols-2">
                            <SectionCard title="Inventario de Farmacia y CEDIS" subtitle="Existencias, valor estimado y caducidades <= 30 días">
                                {clinic_kpis.almacenes.length > 0 ? (
                                    <div className="space-y-2 text-xs">
                                        {clinic_kpis.almacenes.map((a) => (
                                            <div key={a.almacen_id} className="flex items-center justify-between rounded-xl border border-slate-100 px-3.5 py-2.5">
                                                <div>
                                                    <div className="font-semibold text-slate-900">
                                                        {a.nombre}{' '}
                                                        <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] uppercase text-slate-600">
                                                            {a.tipo}
                                                        </span>
                                                    </div>
                                                    <div className="text-[11px] text-slate-500">
                                                        {a.lotes_activos} lotes activos · {a.por_caducar_30_dias} por caducar (30d)
                                                    </div>
                                                </div>
                                                <div className="text-right">
                                                    <div className="font-semibold text-slate-900">{a.unidades} uds</div>
                                                    <div className="text-[11px] text-emerald-700">{mxn(a.valor_estimado_mxn)}</div>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <EmptyState message="Sin almacenes de farmacia o CEDIS configurados." />
                                )}
                            </SectionCard>

                            <SectionCard title="Compras por Proveedor y Entregas" subtitle="Cumplimiento de entregas de mercancía">
                                {clinic_kpis.proveedores.length > 0 ? (
                                    <div className="space-y-2 text-xs">
                                        {clinic_kpis.proveedores.map((p) => (
                                            <div key={p.proveedor_id} className="flex items-center justify-between rounded-xl border border-slate-100 px-3.5 py-2.5">
                                                <div>
                                                    <div className="font-semibold text-slate-900">{p.razon_social}</div>
                                                    <div className="text-[11px] text-slate-500">
                                                        {p.ordenes_recibidas} / {p.ordenes_totales} órdenes entregadas
                                                    </div>
                                                </div>
                                                <div className="font-semibold text-slate-900">{mxn(p.monto_total_mxn)}</div>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <EmptyState message="Sin órdenes de compra registradas en este periodo." />
                                )}
                            </SectionCard>
                        </div>
                    </div>
                )}

                {/* TAB COBROS, HOSPITAL Y STORAGE */}
                {tab === 'cobros' && (
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <StatCard
                            label="Cobros / Ventas POS"
                            value={mxn(clinic_kpis.ventas_pos_total_mxn)}
                            sub={`${clinic_kpis.ventas_pos_count} tickets · Promedio: ${mxn(clinic_kpis.ticket_promedio_mxn)}`}
                        />
                        <StatCard
                            label="Honorarios Liquidados"
                            value={mxn(clinic_kpis.honorarios_total_mxn)}
                            sub={`Cotizaciones: ${clinic_kpis.cotizaciones_count} (${mxn(clinic_kpis.cotizaciones_total_mxn)})`}
                        />
                        <StatCard
                            label="Ocupación de Camas"
                            value={`${clinic_kpis.ocupacion_camas_pct}%`}
                            sub={`${clinic_kpis.camas_ocupadas} / ${clinic_kpis.camas_totales} camas · Urgencias: ${clinic_kpis.urgencias_episodios}`}
                        />
                        <StatCard
                            label="Almacenamiento Clínico"
                            value={fmtBytes(clinic_kpis.storage_used_bytes)}
                            sub={`${clinic_kpis.attachments_count} adjuntos (fotos, PDFs, radiografías)`}
                        />
                    </div>
                )}
            </div>
        </ClinicalLayout>
    );
}
