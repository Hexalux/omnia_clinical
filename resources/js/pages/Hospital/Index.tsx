import { Form, Link, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Bed = { id: number; area: string; codigo: string; estado: string };
type Admission = {
    id: number;
    paciente_id: number;
    cama_id: number | null;
    estado: string;
    ingreso_en: string | null;
    alta_en: string | null;
    resumen_alta: string | null;
};
type Urgencia = {
    id: number;
    paciente_id: number;
    prioridad: string;
    estado: string;
    motivo: string | null;
    created_at: string;
};
type LabOrder = {
    id: number;
    folio: string | null;
    paciente_id: number;
    prioridad: string | null;
    estado: string;
};
type Patient = { id: number; nombres: string; apellidos: string | null };

type HospitalRoom = {
    id: number;
    codigo: string;
    nombre: string;
    piso_area: string;
    tipo: string;
    capacidad_camas: number;
    precio_habitacion_dia: number;
    precio_cama_dia: number;
    camas_asignadas: number;
    activo: boolean;
};

type HospitalEquipment = {
    id: number;
    codigo: string;
    nombre: string;
    categoria: string;
    precio_hora: number;
    precio_dia: number;
    estado: string;
};

type AdmissionSchedule = {
    id: number;
    paciente_id: number;
    room_id: number | null;
    cama_id: number | null;
    admision_id: number | null;
    tipo_ingreso: string;
    fecha_programada: string;
    diagnostico_ingreso: string;
    notas_enfermeria: string | null;
    estado: string;
};

type EquipmentUsage = {
    id: number;
    admision_id: number;
    paciente_id: number;
    equipment_id: number;
    equipment_nombre: string;
    unidad_cobro: string;
    cantidad: number;
    tarifa_unitaria: number;
    importe_total: number;
    iniciado_en: string;
    notas: string | null;
    cargado_en_cuenta: boolean;
};

type HospitalTab = 'agenda_admision' | 'habitaciones_camas' | 'equipos' | 'urgencias_lab';

type Props = {
    beds?: Bed[] | null;
    admissions?: Admission[] | null;
    active_admissions?: Admission[] | null;
    urgencias?: Urgencia[] | null;
    labOrders?: LabOrder[] | null;
    patients?: Patient[] | null;
    rooms?: HospitalRoom[] | null;
    equipment?: HospitalEquipment[] | null;
    admission_schedules?: AdmissionSchedule[] | null;
    equipment_usages?: EquipmentUsage[] | null;
};

const ROOM_TYPE_LABELS: Record<string, string> = {
    individual: 'Individual (1 cama)',
    suite: 'Suite (1 cama)',
    compartida: 'Compartida (múltiples camas)',
    uci: 'Terapia Intensiva (UCI)',
    urgencias_observacion: 'Observación Urgencias',
};

const money = (v: number) => `$${(v ?? 0).toLocaleString('es-MX', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;

export default function HospitalIndex({
    beds = [],
    admissions = [],
    active_admissions = null,
    urgencias = [],
    labOrders = [],
    patients = [],
    rooms = [],
    equipment = [],
    admission_schedules = [],
    equipment_usages = [],
}: Props) {
    const page = usePage<SharedProps>();
    const toast = (page as unknown as { flash?: { toast?: unknown } }).flash?.toast;

    const safeBeds = beds ?? [];
    const safeAdmissions = admissions ?? [];
    const safeUrgencias = urgencias ?? [];
    const safeLabOrders = labOrders ?? [];
    const safePatients = patients ?? [];
    const safeRooms = rooms ?? [];
    const safeEquipment = equipment ?? [];
    const safeSchedules = admission_schedules ?? [];
    const safeUsages = equipment_usages ?? [];

    const [activeTab, setActiveTab] = useState<HospitalTab>('agenda_admision');
    const [selectedUsageAdmId, setSelectedUsageAdmId] = useState<string>('');

    const availableBeds = safeBeds.filter((b) => b.estado === 'disponible');
    const occupiedBeds = safeBeds.filter((b) => b.estado !== 'disponible');
    // Las estancias activas llegan aparte del historial, que está limitado a las más recientes.
    const activeAdmissions = active_admissions ?? safeAdmissions.filter((a) => a.estado === 'activa');
    // Every active stay keeps its discharge button, even when it is older than the history page.
    const admissionRows = [...activeAdmissions, ...safeAdmissions.filter((a) => a.estado !== 'activa')];
    const pendingSchedules = safeSchedules.filter((s) => s.estado === 'programada');

    const patientNameById = useMemo(() => {
        const m = new Map<number, string>();
        for (const p of safePatients) {
            m.set(p.id, [p.nombres, p.apellidos].filter(Boolean).join(' '));
        }
        return m;
    }, [safePatients]);

    const bedLabelById = useMemo(() => {
        const m = new Map<number, string>();
        for (const b of safeBeds) {
            m.set(b.id, `${b.codigo} (${b.area})`);
        }
        return m;
    }, [safeBeds]);

    const roomLabelById = useMemo(() => {
        const m = new Map<number, string>();
        for (const r of safeRooms) {
            m.set(r.id, `${r.codigo} · ${r.nombre}`);
        }
        return m;
    }, [safeRooms]);

    const selectedAdmission = activeAdmissions.find((a) => String(a.id) === selectedUsageAdmId) ?? activeAdmissions[0] ?? null;

    const tabs: { key: HospitalTab; label: string; count: number }[] = [
        { key: 'agenda_admision', label: 'Admisión y Estancias', count: pendingSchedules.length + activeAdmissions.length },
        { key: 'habitaciones_camas', label: 'Habitaciones y Camas', count: safeRooms.length + safeBeds.length },
        { key: 'equipos', label: 'Equipos Médicos', count: safeEquipment.length },
        { key: 'urgencias_lab', label: 'Urgencias y Lab', count: safeUrgencias.length + safeLabOrders.length },
    ];

    return (
        <ClinicalLayout title="Hospital, Admisión, Habitaciones y Urgencias">
            <div className="space-y-6">
                {typeof toast === 'string' && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard
                        label="Ingresos Programados"
                        value={pendingSchedules.length}
                        tone="clinical"
                        sub="Agenda de admisión hospitalaria"
                    />
                    <StatCard
                        label="Camas Disponibles"
                        value={availableBeds.length}
                        tone="emerald"
                        sub={`de ${safeBeds.length} camas · ${safeRooms.length} habitaciones`}
                    />
                    <StatCard
                        label="Camas Ocupadas"
                        value={occupiedBeds.length}
                        tone="amber"
                        sub={`${activeAdmissions.length} admisiones activas`}
                    />
                    <StatCard
                        label="Urgencias / Equipos"
                        value={`${safeUrgencias.length} / ${safeEquipment.length}`}
                        tone="rose"
                        sub={`${safeUsages.length} cargos de equipos`}
                    />
                </section>

                {/* Tabs */}
                <div className="flex flex-nowrap gap-2 overflow-x-auto border-b border-slate-200 pb-3 sm:flex-wrap">
                    {tabs.map((tab) => {
                        const active = activeTab === tab.key;
                        return (
                            <button
                                key={tab.key}
                                type="button"
                                onClick={() => setActiveTab(tab.key)}
                                className={`inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-xl px-3.5 py-2 text-xs font-semibold transition ${
                                    active
                                        ? 'bg-slate-900 text-white shadow-xs'
                                        : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                                }`}
                            >
                                <span>{tab.label}</span>
                                <span
                                    className={`rounded-full px-1.5 py-0.5 text-[10px] ${
                                        active ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'
                                    }`}
                                >
                                    {tab.count}
                                </span>
                            </button>
                        );
                    })}
                </div>

                {/* ==================== TAB 1: AGENDA DE ADMISIÓN Y ESTANCIAS ==================== */}
                {activeTab === 'agenda_admision' && (
                    <div className="space-y-6">
                        <SectionCard
                            title="Agenda de Admisión Hospitalaria (Enfermería)"
                            subtitle="Agenda independiente de consultas para programar día/hora de ingreso y cama reservada, o recibir ingresos imprevistos asignando cama al llegar"
                        >
                            <Form
                                action="/hospital/agenda-admisiones"
                                method="post"
                                className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-4"
                            >
                                {({ processing }) => (
                                    <>
                                        <select
                                            name="paciente_id"
                                            required
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="">Paciente...</option>
                                            {safePatients.map((p) => (
                                                <option key={p.id} value={p.id}>
                                                    #{p.id} · {[p.nombres, p.apellidos].filter(Boolean).join(' ')}
                                                </option>
                                            ))}
                                        </select>
                                        <input
                                            name="fecha_programada"
                                            type="datetime-local"
                                            required
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        />
                                        <select
                                            name="tipo_ingreso"
                                            defaultValue="programado"
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="programado">Ingreso programado</option>
                                            <option value="imprevisto">Ingreso imprevisto</option>
                                            <option value="urgencias">Derivado de urgencias</option>
                                        </select>
                                        <select
                                            name="room_id"
                                            defaultValue=""
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="">Habitación (opcional)</option>
                                            {safeRooms.map((r) => (
                                                <option key={r.id} value={r.id}>
                                                    {r.codigo} · {r.nombre} ({r.tipo})
                                                </option>
                                            ))}
                                        </select>
                                        <select
                                            name="cama_id"
                                            defaultValue=""
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="">Cama reservada (o asignar al llegar)</option>
                                            {availableBeds.map((b) => (
                                                <option key={b.id} value={b.id}>
                                                    {b.codigo} ({b.area})
                                                </option>
                                            ))}
                                        </select>
                                        <input
                                            name="diagnostico_ingreso"
                                            required
                                            placeholder="Diagnóstico / motivo de hospitalización"
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm lg:col-span-2"
                                        />
                                        <input
                                            name="notas_enfermeria"
                                            placeholder="Indicaciones de enfermería / ayuno / equipo"
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        />
                                        <div className="sm:col-span-2 lg:col-span-4">
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                            >
                                                Agendar ingreso hospitalario
                                            </button>
                                        </div>
                                    </>
                                )}
                            </Form>

                            {safeSchedules.length > 0 ? (
                                <div className="space-y-3">
                                    {safeSchedules.map((s) => (
                                        <div
                                            key={s.id}
                                            className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 p-3.5"
                                        >
                                            <div className="space-y-0.5">
                                                <div className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
                                                    <span>
                                                        {patientNameById.get(s.paciente_id) ?? `Paciente #${s.paciente_id}`}
                                                    </span>
                                                    <StatusPill
                                                        label={s.estado}
                                                        variant={
                                                            s.estado === 'programada'
                                                                ? 'amber'
                                                                : s.estado === 'ingresada'
                                                                  ? 'emerald'
                                                                  : 'slate'
                                                        }
                                                    />
                                                    <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-medium text-slate-600">
                                                        {s.tipo_ingreso}
                                                    </span>
                                                </div>
                                                <div className="text-xs text-slate-600">
                                                    Fecha: {new Date(s.fecha_programada).toLocaleString('es-MX')} ·{' '}
                                                    {s.diagnostico_ingreso}
                                                    {s.room_id ? ` · Hab: ${roomLabelById.get(s.room_id) ?? `#${s.room_id}`}` : ''}
                                                    {s.cama_id ? ` · Cama: ${bedLabelById.get(s.cama_id) ?? `#${s.cama_id}`}` : ' · Cama pendiente'}
                                                </div>
                                                {s.notas_enfermeria && (
                                                    <div className="text-[11px] text-slate-500">
                                                        Enfermería: {s.notas_enfermeria}
                                                    </div>
                                                )}
                                            </div>

                                            <div className="flex flex-wrap items-center gap-2">
                                                <Link
                                                    href={`/consentimientos?paciente_id=${s.paciente_id}`}
                                                    className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1.5 text-xs font-semibold text-indigo-800 hover:bg-indigo-100"
                                                >
                                                    Carta NOM-004 Ingreso
                                                </Link>
                                                {s.estado === 'programada' && (
                                                    <>
                                                        <Form
                                                            action={`/hospital/agenda-admisiones/${s.id}/confirmar`}
                                                            method="post"
                                                            className="flex items-center gap-1.5"
                                                        >
                                                            <select
                                                                name="cama_id"
                                                                defaultValue={s.cama_id ? String(s.cama_id) : ''}
                                                                required={!s.cama_id}
                                                                className="rounded-lg border border-slate-300 bg-white px-2 py-1.5 text-xs"
                                                            >
                                                                <option value="">Asignar cama...</option>
                                                                {availableBeds.map((b) => (
                                                                    <option key={b.id} value={b.id}>
                                                                        {b.codigo} ({b.area})
                                                                    </option>
                                                                ))}
                                                            </select>
                                                            <button
                                                                type="submit"
                                                                className="rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700"
                                                            >
                                                                Confirmar ingreso
                                                            </button>
                                                        </Form>
                                                        <Form
                                                            action={`/hospital/agenda-admisiones/${s.id}/cancelar`}
                                                            method="post"
                                                        >
                                                            <button
                                                                type="submit"
                                                                className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs text-slate-600 hover:bg-slate-50"
                                                            >
                                                                Cancelar
                                                            </button>
                                                        </Form>
                                                    </>
                                                )}
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin ingresos programados todavía en la Agenda de Admisión." />
                            )}
                        </SectionCard>

                        <SectionCard
                            title="Ingreso Inmediato (Imprevisto) y Estancias Activas"
                            subtitle="Admite directamente si el paciente llega sin programación previa; carga automáticamente Día 1 de habitación/cama"
                        >
                            <Form action="/hospital/admisiones" method="post" className="mb-4 grid gap-2 sm:grid-cols-3">
                                <select
                                    name="paciente_id"
                                    required
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                                >
                                    <option value="">Paciente...</option>
                                    {safePatients.map((p) => (
                                        <option key={p.id} value={p.id}>
                                            #{p.id} {p.nombres} {p.apellidos ?? ''}
                                        </option>
                                    ))}
                                </select>
                                <select
                                    name="cama_id"
                                    required
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                                >
                                    <option value="">Cama disponible...</option>
                                    {availableBeds.map((b) => (
                                        <option key={b.id} value={b.id}>
                                            {b.codigo} ({b.area})
                                        </option>
                                    ))}
                                </select>
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700"
                                >
                                    Admitir paciente ahora
                                </button>
                            </Form>

                            {admissionRows.length > 0 ? (
                                <div className="space-y-2">
                                    {admissionRows.map((adm) => (
                                        <div
                                            key={adm.id}
                                            className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 p-3"
                                        >
                                            <div>
                                                <div className="text-sm font-medium text-slate-900">
                                                    Admisión #{adm.id} ·{' '}
                                                    <Link
                                                        href={`/expediente/pacientes/${adm.paciente_id}`}
                                                        className="text-clinical-700 hover:underline"
                                                    >
                                                        {patientNameById.get(adm.paciente_id) ?? `Paciente #${adm.paciente_id}`}
                                                    </Link>{' '}
                                                    · Cama:{' '}
                                                    {adm.cama_id ? bedLabelById.get(adm.cama_id) ?? `#${adm.cama_id}` : '—'}
                                                </div>
                                                <div className="text-xs text-slate-500">
                                                    {adm.resumen_alta ?? 'En estancia hospitalaria'}
                                                </div>
                                            </div>
                                            <div className="flex items-center gap-2">
                                                <a
                                                    href={`/hospital/admisiones/${adm.id}/epicrisis`}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                >
                                                    Epicrisis
                                                </a>
                                                {adm.estado === 'activa' ? (
                                                    <Form action={`/hospital/admisiones/${adm.id}/alta`} method="post">
                                                        <button
                                                            type="submit"
                                                            className="rounded-lg border border-emerald-300 bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100"
                                                        >
                                                            Dar de alta
                                                        </button>
                                                    </Form>
                                                ) : (
                                                    <StatusPill label={adm.estado} variant="slate" />
                                                )}
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin admisiones hospitalarias registradas." />
                            )}
                        </SectionCard>
                    </div>
                )}

                {/* ==================== TAB 2: HABITACIONES, CAMAS Y TARIFAS ==================== */}
                {activeTab === 'habitaciones_camas' && (
                    <div className="space-y-6">
                        <SectionCard
                            title="Habitaciones Hospitalarias (Individuales, Suites, Compartidas y Tarifas)"
                            subtitle="Define cuántas camas caben en cada habitación y el precio diario de habitación y cama"
                        >
                            <Form
                                action="/hospital/habitaciones"
                                method="post"
                                className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-4"
                            >
                                <input
                                    name="codigo"
                                    required
                                    placeholder="Código (ej. HAB-201)"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-sm uppercase"
                                />
                                <input
                                    name="nombre"
                                    required
                                    placeholder="Nombre (ej. Habitación 201 Norte)"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                />
                                <input
                                    name="piso_area"
                                    defaultValue="Piso 1"
                                    placeholder="Piso / Área"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                />
                                <select
                                    name="tipo"
                                    defaultValue="individual"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    {Object.entries(ROOM_TYPE_LABELS).map(([k, label]) => (
                                        <option key={k} value={k}>
                                            {label}
                                        </option>
                                    ))}
                                </select>
                                <input
                                    name="capacidad_camas"
                                    type="number"
                                    min={1}
                                    max={20}
                                    defaultValue={1}
                                    placeholder="Camas en habitación"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                />
                                <input
                                    name="precio_habitacion_dia"
                                    type="number"
                                    step="0.01"
                                    min={0}
                                    placeholder="Precio habitación / día (MXN)"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                />
                                <input
                                    name="precio_cama_dia"
                                    type="number"
                                    step="0.01"
                                    min={0}
                                    placeholder="Precio cama / día (MXN)"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                />
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                                >
                                    + Registrar habitación
                                </button>
                            </Form>

                            {safeRooms.length > 0 ? (
                                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                    {safeRooms.map((r) => (
                                        <div key={r.id} className="rounded-xl border border-slate-200 p-3.5 text-xs">
                                            <div className="flex items-center justify-between gap-2">
                                                <span className="font-mono font-bold text-slate-900">{r.codigo}</span>
                                                <StatusPill label={r.tipo} variant="sky" />
                                            </div>
                                            <div className="mt-1 font-semibold text-slate-800">{r.nombre}</div>
                                            <div className="text-slate-500">
                                                {r.piso_area} · Camas: {r.camas_asignadas} / {r.capacidad_camas}
                                            </div>
                                            <div className="mt-2 flex flex-wrap gap-2 text-[11px] font-medium text-emerald-800">
                                                <span>Hab/día: {money(r.precio_habitacion_dia)}</span>
                                                <span>· Cama/día: {money(r.precio_cama_dia)}</span>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin habitaciones configuradas todavía." />
                            )}
                        </SectionCard>

                        <SectionCard
                            title="Mapa de Camas Hospitalarias"
                            subtitle="Alta de camas vinculadas a su habitación y disponibilidad bajo bloqueo transaccional"
                        >
                            <Form action="/hospital/camas" method="post" className="mb-4 grid gap-2 sm:grid-cols-3 lg:grid-cols-6">
                                <select
                                    name="tipo_cama"
                                    defaultValue="hospitalizacion"
                                    className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm"
                                >
                                    <option value="hospitalizacion">Hospitalización</option>
                                    <option value="urgencias_adultos">Urgencias Adultos</option>
                                    <option value="urgencias_pediatria">Urgencias Pediatría</option>
                                    <option value="uci">UCI</option>
                                </select>
                                <select
                                    name="room_id"
                                    defaultValue=""
                                    className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm"
                                >
                                    <option value="">Habitación (opcional)</option>
                                    {safeRooms.map((r) => (
                                        <option key={r.id} value={r.id}>
                                            {r.codigo} ({r.camas_asignadas}/{r.capacidad_camas})
                                        </option>
                                    ))}
                                </select>
                                <input
                                    name="area"
                                    required
                                    placeholder="Área (ej. Piso 2)"
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                />
                                <input
                                    name="codigo"
                                    required
                                    placeholder="Código cama (ej. C-201A)"
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                />
                                <input
                                    name="precio_dia"
                                    type="number"
                                    step="0.01"
                                    min={0}
                                    placeholder="Precio/día (opcional)"
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                />
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700"
                                >
                                    + Cama
                                </button>
                            </Form>

                            {safeBeds.length > 0 ? (
                                <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                                    {safeBeds.map((bed) => (
                                        <div
                                            key={bed.id}
                                            className="flex items-center justify-between rounded-xl border border-slate-200 p-3"
                                        >
                                            <div>
                                                <div className="text-sm font-semibold text-slate-900">{bed.codigo}</div>
                                                <div className="text-xs text-slate-500">{bed.area}</div>
                                            </div>
                                            <StatusPill
                                                label={bed.estado}
                                                variant={bed.estado === 'disponible' ? 'emerald' : 'amber'}
                                            />
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="No hay camas hospitalarias registradas para esta clínica." />
                            )}
                        </SectionCard>
                    </div>
                )}

                {/* ==================== TAB 3: APARATOS Y EQUIPOS MÉDICOS ==================== */}
                {activeTab === 'equipos' && (
                    <div className="space-y-6">
                        <SectionCard
                            title="Catálogo de Aparatos y Equipos Médicos (Tarifas por hora / día)"
                            subtitle="Monitores, bombas de infusión, ventiladores, oxígeno, cunas térmicas con cargo automático a cuenta hospitalaria"
                        >
                            <Form
                                action="/hospital/equipos"
                                method="post"
                                className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-6"
                            >
                                <input
                                    name="codigo"
                                    required
                                    placeholder="Código (ej. MON-01)"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-sm uppercase"
                                />
                                <input
                                    name="nombre"
                                    required
                                    placeholder="Nombre (ej. Monitor Multiparámetro)"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm lg:col-span-2"
                                />
                                <select
                                    name="categoria"
                                    defaultValue="monitoreo"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="monitoreo">Monitoreo</option>
                                    <option value="soporte_vital">Soporte vital / Ventilador</option>
                                    <option value="infusion">Bomba de infusión</option>
                                    <option value="oxigenoterapia">Oxigenoterapia</option>
                                    <option value="neonatal">Cuna / Incubadora</option>
                                    <option value="diagnostico">Diagnóstico</option>
                                </select>
                                <input
                                    name="precio_hora"
                                    type="number"
                                    step="0.01"
                                    min={0}
                                    placeholder="MXN / hora"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                />
                                <input
                                    name="precio_dia"
                                    type="number"
                                    step="0.01"
                                    min={0}
                                    placeholder="MXN / día"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                />
                                <div className="sm:col-span-2 lg:col-span-6">
                                    <button
                                        type="submit"
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                                    >
                                        + Registrar equipo médico
                                    </button>
                                </div>
                            </Form>

                            {safeEquipment.length > 0 ? (
                                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                    {safeEquipment.map((eq) => (
                                        <div key={eq.id} className="rounded-xl border border-slate-200 p-3.5 text-xs">
                                            <div className="flex items-center justify-between">
                                                <span className="font-mono font-bold text-slate-900">{eq.codigo}</span>
                                                <StatusPill label={eq.estado} variant={eq.estado === 'disponible' ? 'emerald' : 'amber'} />
                                            </div>
                                            <div className="mt-1 font-semibold text-slate-800">{eq.nombre}</div>
                                            <div className="text-slate-500">Categoría: {eq.categoria}</div>
                                            <div className="mt-1.5 font-medium text-emerald-800">
                                                Hora: {money(eq.precio_hora)} · Día: {money(eq.precio_dia)}
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin equipos médicos registrados todavía." />
                            )}
                        </SectionCard>

                        <SectionCard
                            title="Registrar Uso de Aparato en Admisión Activa (Cargo Automático a Cuenta)"
                            subtitle="Selecciona la admisión activa y el aparato utilizado para cargar el importe directo a la cuenta del paciente"
                        >
                            {selectedAdmission && safeEquipment.length > 0 ? (
                                <Form
                                    action={`/hospital/admisiones/${selectedAdmission.id}/equipos`}
                                    method="post"
                                    className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-5"
                                >
                                    <input type="hidden" name="paciente_id" value={selectedAdmission.paciente_id} />
                                    <select
                                        value={String(selectedAdmission.id)}
                                        onChange={(e) => setSelectedUsageAdmId(e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        {activeAdmissions.map((a) => (
                                            <option key={a.id} value={a.id}>
                                                Adm #{a.id} · {patientNameById.get(a.paciente_id) ?? `Pac #${a.paciente_id}`}
                                            </option>
                                        ))}
                                    </select>
                                    <select
                                        name="equipment_id"
                                        required
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        {safeEquipment.map((eq) => (
                                            <option key={eq.id} value={eq.id}>
                                                {eq.nombre} ({money(eq.precio_hora)}/h · {money(eq.precio_dia)}/d)
                                            </option>
                                        ))}
                                    </select>
                                    <select
                                        name="unidad_cobro"
                                        defaultValue="dia"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="dia">Por día</option>
                                        <option value="hora">Por hora</option>
                                    </select>
                                    <input
                                        name="cantidad"
                                        type="number"
                                        step="0.5"
                                        min="0.5"
                                        defaultValue="1"
                                        placeholder="Cantidad"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700"
                                    >
                                        Registrar y cargar a cuenta
                                    </button>
                                </Form>
                            ) : (
                                <p className="mb-4 text-xs text-slate-500">
                                    Requiere al menos una admisión activa y un equipo registrado para cargar usos.
                                </p>
                            )}

                            {safeUsages.length > 0 ? (
                                <div className="space-y-2 text-xs">
                                    {safeUsages.map((u) => (
                                        <div
                                            key={u.id}
                                            className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3"
                                        >
                                            <div>
                                                <span className="font-semibold text-slate-900">{u.equipment_nombre}</span>{' '}
                                                · Adm #{u.admision_id} ({patientNameById.get(u.paciente_id) ?? `Pac #${u.paciente_id}`}) ·{' '}
                                                {u.cantidad} {u.unidad_cobro}(s) × {money(u.tarifa_unitaria)}
                                            </div>
                                            <div className="flex items-center gap-2">
                                                <span className="font-bold text-slate-900">{money(u.importe_total)}</span>
                                                <StatusPill
                                                    label={u.cargado_en_cuenta ? 'cargado en cuenta' : 'sin cargo'}
                                                    variant={u.cargado_en_cuenta ? 'emerald' : 'slate'}
                                                />
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin usos de aparatos médicos registrados." />
                            )}
                        </SectionCard>
                    </div>
                )}

                {/* ==================== TAB 4: URGENCIAS Y LABORATORIO ==================== */}
                {activeTab === 'urgencias_lab' && (
                    <div className="grid gap-6 lg:grid-cols-2">
                        <SectionCard title="Urgencias y Triage" subtitle="Episodios clasificados por prioridad clínica">
                            {safeUrgencias.length > 0 ? (
                                <div className="space-y-2">
                                    {safeUrgencias.map((u) => (
                                        <div
                                            key={u.id}
                                            className="flex items-center justify-between rounded-xl border border-slate-200 p-3"
                                        >
                                            <div>
                                                <div className="text-sm font-medium text-slate-900">
                                                    {patientNameById.get(u.paciente_id) ?? `Paciente #${u.paciente_id}`}
                                                </div>
                                                <div className="text-xs text-slate-500">{u.motivo ?? 'Sin motivo registrado'}</div>
                                            </div>
                                            <StatusPill
                                                label={u.prioridad}
                                                variant={
                                                    u.prioridad === 'rojo' || u.prioridad === 'naranja'
                                                        ? 'rose'
                                                        : u.prioridad === 'amarillo'
                                                          ? 'amber'
                                                          : 'emerald'
                                                }
                                            />
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin episodios de urgencias activos." />
                            )}
                        </SectionCard>

                        <SectionCard title="Órdenes de Laboratorio" subtitle="Solicitudes clínicas y validación con hash SHA-256">
                            {safeLabOrders.length > 0 ? (
                                <div className="space-y-2">
                                    {safeLabOrders.map((o) => (
                                        <div
                                            key={o.id}
                                            className="flex items-center justify-between rounded-xl border border-slate-200 p-3"
                                        >
                                            <div>
                                                <div className="text-sm font-mono font-medium text-slate-900">
                                                    {o.folio ?? `LAB-${o.id}`}
                                                </div>
                                                <div className="text-xs text-slate-500">
                                                    Paciente #{o.paciente_id} · Prioridad: {o.prioridad ?? 'normal'}
                                                </div>
                                            </div>
                                            <StatusPill label={o.estado} variant={o.estado === 'completada' ? 'emerald' : 'sky'} />
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin órdenes de laboratorio registradas." />
                            )}
                        </SectionCard>
                    </div>
                )}
            </div>
        </ClinicalLayout>
    );
}
