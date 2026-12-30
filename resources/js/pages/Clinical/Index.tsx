import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { ClinicalNoteRecord, PageMeta, PatientSummary } from '../../types/api';

type LabOrderRecord = {
    id: number;
    tenant_id: number;
    folio: string | null;
    paciente_id: number;
    prioridad: string | null;
    estado: string;
    solicitada_en: string | null;
    completada_en: string | null;
};

type HospitalAdmission = {
    id: number;
    tenant_id: number;
    paciente_id: number;
    cama_id: number | null;
    estado: string;
    ingreso_en: string | null;
    alta_en: string | null;
    resumen_alta: string | null;
};

type ClinicalPagination = {
    patients?: PageMeta;
    notes?: PageMeta;
};

type AgendaQueueItem = {
    id: number;
    paciente_id: number | null;
    profesional_id: number | null;
    tipo: string | null;
    estado: string;
    inicia_en: string;
    motivo: string | null;
    prospecto_nombre: string | null;
};

function formatPatientName(p: PatientSummary): string {
    return [p.nombres, p.apellidos].filter(Boolean).join(' ');
}

function formatQueueTime(iso: string): { dayLabel: string; timeLabel: string; isToday: boolean } {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return { dayLabel: '', timeLabel: iso, isToday: false };
    const now = new Date();
    const isToday =
        d.getFullYear() === now.getFullYear() &&
        d.getMonth() === now.getMonth() &&
        d.getDate() === now.getDate();
    return {
        dayLabel: isToday
            ? 'Hoy'
            : d.toLocaleDateString('es-MX', { weekday: 'short', day: 'numeric', month: 'short' }),
        timeLabel: d.toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit' }),
        isToday,
    };
}

export default function ClinicalIndex({
    patients = [],
    notes = [],
    labOrders = [],
    admissions = [],
    agenda_queue = [],
    pagination,
}: {
    patients?: PatientSummary[] | null;
    notes?: ClinicalNoteRecord[] | null;
    labOrders?: LabOrderRecord[] | null;
    admissions?: HospitalAdmission[] | null;
    agenda_queue?: AgendaQueueItem[] | null;
    pagination?: ClinicalPagination;
}) {
    const safePatients = patients ?? [];
    const safeNotes = notes ?? [];
    const safeLabOrders = labOrders ?? [];
    const safeAdmissions = admissions ?? [];
    const safeQueue = agenda_queue ?? [];
    const notesMeta = pagination?.notes;
    const [showPatientForm, setShowPatientForm] = useState(false);
    const [showNoteForm, setShowNoteForm] = useState(false);

    return (
        <ClinicalLayout title="Expediente Clínico, Laboratorio y Hospital">
            <div className="space-y-5">
                {/* Compact top KPI strip + on-demand form actions */}
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="grid flex-1 grid-cols-2 gap-3 sm:grid-cols-4">
                        <div className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
                            <div className="text-[10px] font-bold uppercase tracking-wide text-slate-500">
                                Por atender
                            </div>
                            <div className="mt-1 text-xl font-extrabold tabular-nums text-clinical-700">
                                {safeQueue.length}
                            </div>
                        </div>
                        <div className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
                            <div className="text-[10px] font-bold uppercase tracking-wide text-slate-500">
                                Pacientes
                            </div>
                            <div className="mt-1 text-xl font-extrabold tabular-nums text-slate-900">
                                {safePatients.length}
                            </div>
                        </div>
                        <Link
                            href="/laboratorio"
                            className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-xs transition hover:border-clinical-300"
                        >
                            <div className="text-[10px] font-bold uppercase tracking-wide text-slate-500">
                                Órdenes Lab →
                            </div>
                            <div className="mt-1 text-xl font-extrabold tabular-nums text-sky-700">
                                {safeLabOrders.length}
                            </div>
                        </Link>
                        <Link
                            href="/hospital"
                            className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-xs transition hover:border-clinical-300"
                        >
                            <div className="text-[10px] font-bold uppercase tracking-wide text-slate-500">
                                Ingresos →
                            </div>
                            <div className="mt-1 text-xl font-extrabold tabular-nums text-amber-700">
                                {safeAdmissions.length}
                            </div>
                        </Link>
                    </div>
                </div>

                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex flex-wrap items-center gap-2">
                        <button
                            type="button"
                            onClick={() => setShowPatientForm((v) => !v)}
                            className="rounded-xl bg-clinical-600 px-3.5 py-2 text-xs font-bold text-white shadow-xs transition hover:bg-clinical-700"
                        >
                            {showPatientForm ? 'Cerrar alta paciente' : '+ Registrar paciente'}
                        </button>
                        <button
                            type="button"
                            onClick={() => setShowNoteForm((v) => !v)}
                            className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-50"
                        >
                            {showNoteForm ? 'Cerrar nota' : '+ Nueva nota clínica'}
                        </button>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Link
                            href="/consentimientos"
                            className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Cartas NOM-004
                        </Link>
                        <Link
                            href="/expediente/firma-avanzada"
                            className="rounded-xl border border-clinical-600 px-3 py-2 text-xs font-semibold text-clinical-700 hover:bg-clinical-50"
                        >
                            Firma avanzada y jurídica
                        </Link>
                    </div>
                </div>

                {/* Cola de pacientes por atender según Agenda */}
                <section className="rounded-2xl border border-slate-200 bg-white p-5">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">
                                Pacientes por atender (Agenda · Hoy y próximos 7 días)
                            </h2>
                            <p className="text-xs text-slate-500">
                                Haz clic en un paciente para abrir directamente su consulta y anexar notas, signos
                                vitales, recetas y plantillas al expediente.
                            </p>
                        </div>
                        <Link
                            href="/agenda"
                            className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Ir a Agenda completa
                        </Link>
                    </div>

                    {safeQueue.length === 0 ? (
                        <p className="mt-4 rounded-xl border border-dashed border-slate-200 bg-slate-50/70 px-4 py-6 text-center text-xs text-slate-500">
                            Sin citas pendientes para hoy ni los próximos 7 días.
                        </p>
                    ) : (
                        <div className="mt-4 divide-y divide-slate-100 rounded-xl border border-slate-200">
                            {safeQueue.map((c) => {
                                const when = formatQueueTime(c.inicia_en);
                                const label =
                                    c.prospecto_nombre ||
                                    (c.paciente_id ? `Paciente #${c.paciente_id}` : `Cita #${c.id}`);
                                const isCompleted = c.estado === 'completada' || c.estado === 'completed';
                                return (
                                    <div
                                        key={c.id}
                                        className="flex flex-wrap items-center justify-between gap-3 px-4 py-3 hover:bg-slate-50/80"
                                    >
                                        <div className="flex items-center gap-3 min-w-0">
                                            <div
                                                className={`shrink-0 rounded-lg px-2.5 py-1.5 text-center ${
                                                    when.isToday
                                                        ? 'bg-clinical-50 text-clinical-800 border border-clinical-200'
                                                        : 'bg-slate-100 text-slate-700'
                                                }`}
                                            >
                                                <div className="text-[10px] font-bold uppercase">{when.dayLabel}</div>
                                                <div className="font-mono text-xs font-bold">{when.timeLabel}</div>
                                            </div>
                                            <div className="min-w-0">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="truncate text-sm font-semibold text-slate-900">
                                                        {label}
                                                    </span>
                                                    <span
                                                        className={`rounded-full px-2 py-0.5 text-[10px] font-semibold capitalize ${
                                                            isCompleted
                                                                ? 'bg-slate-100 text-slate-600'
                                                                : c.estado === 'confirmada' || c.estado === 'confirmed'
                                                                  ? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                                                                  : 'bg-sky-50 text-sky-700 border border-sky-200'
                                                        }`}
                                                    >
                                                        {c.estado}
                                                    </span>
                                                    {!c.paciente_id && (
                                                        <span className="rounded-full bg-amber-50 border border-amber-200 px-2 py-0.5 text-[10px] font-semibold text-amber-800">
                                                            Prospecto
                                                        </span>
                                                    )}
                                                </div>
                                                <p className="truncate text-xs text-slate-500">
                                                    {c.motivo || 'Consulta clínica'}
                                                    {c.tipo ? ` · ${c.tipo}` : ''}
                                                </p>
                                            </div>
                                        </div>

                                        <div className="flex items-center gap-2">
                                            {c.paciente_id ? (
                                                <Link
                                                    href={`/expediente/citas/${c.id}/atender`}
                                                    className="rounded-lg bg-clinical-600 px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                                >
                                                    {isCompleted ? 'Ver expediente' : 'Abrir consulta'}
                                                </Link>
                                            ) : (
                                                <Link
                                                    href="/agenda"
                                                    className="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-semibold text-amber-900 hover:bg-amber-100"
                                                >
                                                    Convertir a paciente
                                                </Link>
                                            )}
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </section>

                <div className="flex flex-wrap gap-2">
                    {safePatients.slice(0, 8).map((p) => (
                        <Link
                            key={p.id}
                            href={`/expediente/pacientes/${p.id}`}
                            className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:border-clinical-600 hover:text-clinical-700"
                        >
                            Expediente #{p.id} · {formatPatientName(p)}
                        </Link>
                    ))}
                </div>
                {(showPatientForm || showNoteForm) && (
                <div className="grid gap-6 lg:grid-cols-2">
                    {/* Register patient */}
                    {showPatientForm && (
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Registrar paciente</h2>
                        <Form action="/expediente/pacientes" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <input
                                        name="full_name"
                                        required
                                        placeholder="Nombre completo del paciente"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-1 xl:grid-cols-2">
                                        <input
                                            name="curp"
                                            placeholder="CURP (se cifra en BD)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-base sm:text-sm"
                                        />
                                        <input
                                            name="phone"
                                            placeholder="Teléfono"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-base sm:text-sm"
                                        />
                                    </div>
                                    <input
                                        name="allergies"
                                        placeholder="Alergias conocidas"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        Registrar paciente
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                    )}

                    {/* New clinical note */}
                    {showNoteForm && (
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Nueva nota clínica</h2>
                        <Form action="/expediente/notas" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-1 xl:grid-cols-2">
                                        <select
                                            name="patient_id"
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-base sm:text-sm"
                                        >
                                            <option value="">Selecciona paciente</option>
                                            {safePatients.map((p) => (
                                                <option key={p.id} value={p.id}>
                                                    #{p.id} · {formatPatientName(p)}
                                                </option>
                                            ))}
                                        </select>
                                        <select
                                            name="note_type"
                                            defaultValue="evolucion"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        >
                                            <option value="evolucion">Nota de evolución</option>
                                            <option value="historia_clinica">Historia clínica</option>
                                            <option value="receta">Receta médica</option>
                                            <option value="egreso">Nota de egreso</option>
                                        </select>
                                    </div>
                                    <textarea
                                        name="content"
                                        required
                                        rows={3}
                                        placeholder="Exploración física, diagnóstico y plan terapéutico..."
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        Guardar borrador
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                    )}
                </div>
                )}

                {/* Notes list */}
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <h2 className="text-base font-semibold text-slate-900">
                            Notas clínicas ({notesMeta?.total ?? safeNotes.length})
                        </h2>
                        {notesMeta && notesMeta.last_page > 1 && (
                            <div className="flex items-center gap-2 text-xs text-slate-600">
                                {notesMeta.page > 1 && (
                                    <Link
                                        href={`/expediente?page=${notesMeta.page - 1}&per_page=${notesMeta.per_page}`}
                                        className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                    >
                                        Anterior
                                    </Link>
                                )}
                                <span>
                                    Página {notesMeta.page} de {notesMeta.last_page}
                                </span>
                                {notesMeta.page < notesMeta.last_page && (
                                    <Link
                                        href={`/expediente?page=${notesMeta.page + 1}&per_page=${notesMeta.per_page}`}
                                        className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                    >
                                        Siguiente
                                    </Link>
                                )}
                            </div>
                        )}
                    </div>
                    <div className="mt-4 divide-y divide-slate-100">
                        {safeNotes.length === 0 ? (
                            <p className="py-6 text-sm text-slate-400">Sin notas registradas.</p>
                        ) : (
                            safeNotes.map((n) => {
                                const isSigned = Boolean(n.firmada_en) || n.estado === 'firmada';
                                return (
                                    <div key={n.id} className="flex flex-wrap items-start justify-between gap-3 py-3">
                                        <div>
                                            <div className="flex items-center gap-2">
                                                <span className="text-sm font-semibold text-slate-900">
                                                    Paciente #{n.paciente_id} · {n.tipo_nota} (v{n.version})
                                                </span>
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                                                        isSigned
                                                            ? 'bg-emerald-100 text-emerald-800'
                                                            : 'bg-amber-100 text-amber-800'
                                                    }`}
                                                >
                                                    {isSigned ? 'Firmada (inmutable)' : 'Borrador'}
                                                </span>
                                            </div>
                                            <p className="mt-1 text-sm text-slate-700">{n.contenido}</p>
                                        </div>
                                        {!isSigned && (
                                            <Form action={`/expediente/notas/${n.id}/firmar`} method="post">
                                                {() => (
                                                    <button
                                                        type="submit"
                                                        className="rounded-md bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700"
                                                    >
                                                        Firmar nota
                                                    </button>
                                                )}
                                            </Form>
                                        )}
                                    </div>
                                );
                            })
                        )}
                    </div>
                </section>

                {/* Lab & Hospital summary */}
                <div className="grid gap-6 md:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Órdenes de laboratorio ({safeLabOrders.length})
                        </h2>
                        <div className="mt-3 space-y-2">
                            {safeLabOrders.length === 0 ? (
                                <p className="text-sm text-slate-400">Sin órdenes activas.</p>
                            ) : (
                                safeLabOrders.map((l) => (
                                    <div key={l.id} className="rounded-lg border border-slate-100 p-3 text-sm">
                                        <span className="font-mono text-xs text-slate-500">
                                            {l.folio ?? `LAB-${l.id}`}
                                        </span>{' '}
                                        · Paciente #{l.paciente_id} · {l.prioridad ?? 'normal'} ({l.estado})
                                    </div>
                                ))
                            )}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Ingresos hospitalarios ({safeAdmissions.length})
                        </h2>
                        <div className="mt-3 space-y-2">
                            {safeAdmissions.length === 0 ? (
                                <p className="text-sm text-slate-400">Sin pacientes hospitalizados.</p>
                            ) : (
                                safeAdmissions.map((a) => (
                                    <div key={a.id} className="rounded-lg border border-slate-100 p-3 text-sm">
                                        Cama{' '}
                                        <span className="font-mono font-semibold">
                                            {a.cama_id ? `#${a.cama_id}` : 'Sin asignar'}
                                        </span>{' '}
                                        · Paciente #{a.paciente_id} ({a.estado})
                                    </div>
                                ))
                            )}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
