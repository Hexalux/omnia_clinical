import { Form, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import { EmptyState, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import { enqueueOfflineMutation } from '../../lib/offlineQueue';

type AgendaQueueItem = {
    id: number;
    paciente_id: number | null;
    profesional_id: number | null;
    tipo: string | null;
    estado: string;
    pago_estado?: string;
    inicia_en: string;
    termina_en: string | null;
    motivo: string | null;
    prospecto_nombre: string | null;
    google_meet_url?: string | null;
};

function parseQueueDate(iso: string) {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) {
        return { isToday: false, dayLabel: '', timeLabel: iso, shortDay: '--', shortMonth: '---' };
    }
    const now = new Date();
    const isToday =
        d.getFullYear() === now.getFullYear() &&
        d.getMonth() === now.getMonth() &&
        d.getDate() === now.getDate();
    return {
        isToday,
        dayLabel: isToday
            ? 'Hoy'
            : d.toLocaleDateString('es-MX', { weekday: 'short', day: 'numeric', month: 'short' }),
        timeLabel: d.toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit' }),
        shortDay: String(d.getDate()).padStart(2, '0'),
        shortMonth: d.toLocaleDateString('es-MX', { month: 'short' }).replace('.', '').toUpperCase(),
    };
}

function estadoVariant(estado: string): 'emerald' | 'amber' | 'rose' | 'sky' | 'slate' | 'clinical' | 'violet' {
    switch (estado.toLowerCase()) {
        case 'confirmada':
        case 'confirmed':
            return 'emerald';
        case 'llego':
            return 'amber';
        case 'en_consulta':
            return 'clinical';
        case 'fin_consulta':
            return 'violet';
        case 'completada':
        case 'completed':
            return 'slate';
        case 'reprogramada':
            return 'sky';
        case 'cancelada':
        case 'cancelled':
        case 'no_asistio':
            return 'rose';
        default:
            return 'sky';
    }
}

function estadoLabel(estado: string, pagoEstado?: string): string {
    switch (estado.toLowerCase()) {
        case 'llego':
            return 'En espera (Llegó)';
        case 'en_consulta':
            return 'En consulta';
        case 'fin_consulta':
            return pagoEstado === 'pendiente' || !pagoEstado ? 'Fin consulta · Por cobrar' : 'Fin consulta';
        case 'completada':
        case 'completed':
            return pagoEstado === 'incluido_paquete' ? 'Completada · Paquete' : 'Completada';
        case 'reprogramada':
            return 'Reprogramada';
        case 'no_asistio':
            return 'No asistió';
        default:
            return estado;
    }
}

export default function Consultations({ agenda_queue = [] }: { agenda_queue?: AgendaQueueItem[] | null }) {
    const queue = agenda_queue ?? [];
    const [filter, setFilter] = useState<'hoy' | 'todas' | 'prospectos'>('hoy');

    const enriched = useMemo(
        () => queue.map((c) => ({ ...c, when: parseQueueDate(c.inicia_en) })),
        [queue],
    );

    const todayCount = enriched.filter((c) => c.when.isToday).length;
    const waitingCount = enriched.filter((c) => c.estado.toLowerCase() === 'llego').length;
    const toChargeCount = enriched.filter(
        (c) => c.estado.toLowerCase() === 'fin_consulta' && (c.pago_estado ?? 'pendiente') === 'pendiente',
    ).length;
    const prospectsCount = enriched.filter((c) => !c.paciente_id).length;

    const visible = useMemo(() => {
        if (filter === 'hoy') return enriched.filter((c) => c.when.isToday);
        if (filter === 'prospectos') return enriched.filter((c) => !c.paciente_id);
        return enriched;
    }, [enriched, filter]);

    return (
        <ClinicalLayout title="Consultas del Día">
            <div className="space-y-6">
                <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                    <StatCard label="Citas hoy" value={todayCount} sub="Agenda activa" tone="clinical" />
                    <StatCard label="En sala (Llegó)" value={waitingCount} sub="Ordenados por llegada" tone={waitingCount > 0 ? 'amber' : 'default'} />
                    <StatCard
                        label="Por cobrar"
                        value={toChargeCount}
                        sub="Fin de consulta pendiente"
                        tone={toChargeCount > 0 ? 'rose' : 'default'}
                    />
                    <StatCard label="Prospectos" value={prospectsCount} sub="Por convertir" tone={prospectsCount > 0 ? 'amber' : 'default'} />
                </section>

                <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs sm:p-6">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">Sala de espera y consultas</h2>
                            <p className="mt-0.5 text-xs text-slate-500">
                                Selecciona un paciente para abrir su consulta y anexar signos vitales, notas, plantillas
                                NOM y recetas.
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <Link
                                href="/agenda"
                                className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-50"
                            >
                                Ver Agenda completa
                            </Link>
                            <Link
                                href="/expediente"
                                className="rounded-xl bg-clinical-600 px-3.5 py-2 text-xs font-semibold text-white transition hover:bg-clinical-700"
                            >
                                Ir a Expedientes
                            </Link>
                        </div>
                    </div>

                    <div className="mt-4 flex flex-wrap gap-2">
                        {[
                            { key: 'hoy' as const, label: `Hoy (${todayCount})` },
                            { key: 'todas' as const, label: `Próximos 7 días (${enriched.length})` },
                            { key: 'prospectos' as const, label: `Prospectos (${prospectsCount})` },
                        ].map((tab) => (
                            <button
                                key={tab.key}
                                type="button"
                                onClick={() => setFilter(tab.key)}
                                className={`rounded-xl px-3.5 py-1.5 text-xs font-semibold transition ${
                                    filter === tab.key
                                        ? 'bg-slate-900 text-white shadow-xs'
                                        : 'border border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100'
                                }`}
                            >
                                {tab.label}
                            </button>
                        ))}
                    </div>

                    <div className="mt-5">
                        {visible.length === 0 ? (
                            <EmptyState
                                message={
                                    filter === 'hoy'
                                        ? 'No tienes citas pendientes programadas para hoy. Puedes cambiar a "Próximos 7 días" o agendar desde Agenda.'
                                        : 'No hay citas que coincidan con este filtro.'
                                }
                            />
                        ) : (
                            <div className="grid gap-3 md:grid-cols-2">
                                {visible.map((c) => {
                                    const label =
                                        c.prospecto_nombre ||
                                        (c.paciente_id ? `Paciente #${c.paciente_id}` : `Cita #${c.id}`);
                                    const isDone =
                                        c.estado.toLowerCase() === 'completada' ||
                                        c.estado.toLowerCase() === 'completed';

                                    return (
                                        <div
                                            key={c.id}
                                            className="flex flex-col justify-between gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs transition hover:border-clinical-200"
                                        >
                                            <div className="flex items-start gap-3">
                                                <div
                                                    className={`w-14 shrink-0 rounded-xl border-l-3 py-2 text-center ${
                                                        c.when.isToday
                                                            ? 'border-clinical-600 bg-clinical-50 text-clinical-900'
                                                            : 'border-slate-300 bg-slate-50 text-slate-700'
                                                    }`}
                                                >
                                                    <div className="text-xs font-bold">{c.when.shortMonth}</div>
                                                    <div className="text-lg font-extrabold leading-tight">
                                                        {c.when.shortDay}
                                                    </div>
                                                </div>
                                                <div className="min-w-0 flex-1">
                                                    <div className="flex flex-wrap items-center gap-2">
                                                        <h3 className="truncate text-sm font-bold text-slate-900">
                                                            {label}
                                                        </h3>
                                                        <StatusPill
                                                            label={estadoLabel(c.estado, c.pago_estado)}
                                                            variant={estadoVariant(c.estado)}
                                                        />
                                                        {!c.paciente_id && (
                                                            <StatusPill label="Prospecto" variant="amber" />
                                                        )}
                                                    </div>
                                                    <p className="mt-1 text-xs font-semibold text-clinical-700">
                                                        {c.when.dayLabel} · {c.when.timeLabel}
                                                        {c.tipo ? ` · ${c.tipo}` : ''}
                                                    </p>
                                                    <p className="mt-1 line-clamp-2 text-xs text-slate-500">
                                                        {c.motivo || 'Consulta clínica general'}
                                                    </p>
                                                </div>
                                            </div>

                                            <div className="flex flex-wrap items-center justify-end gap-2 border-t border-slate-100 pt-3">
                                                {(c.estado === 'programada' ||
                                                    c.estado === 'confirmada' ||
                                                    c.estado === 'reprogramada') && (
                                                    <Form action={`/agenda/${c.id}`} method="patch">
                                                        {({ processing }) => (
                                                            <>
                                                                <input type="hidden" name="status" value="llego" />
                                                                <button
                                                                    type="submit"
                                                                    disabled={processing}
                                                                    onClick={(e) => {
                                                                        if (typeof navigator !== 'undefined' && !navigator.onLine) {
                                                                            e.preventDefault();
                                                                            enqueueOfflineMutation('cita_estado', 'update', {
                                                                                cita_id: c.id,
                                                                                estado: 'llego',
                                                                            });
                                                                        }
                                                                    }}
                                                                    className="rounded-xl border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-semibold text-amber-900 hover:bg-amber-100 disabled:opacity-60"
                                                                >
                                                                    Llegó
                                                                </button>
                                                            </>
                                                        )}
                                                    </Form>
                                                )}
                                                {c.estado === 'fin_consulta' && (
                                                    <Form action={`/agenda/${c.id}`} method="patch">
                                                        {({ processing }) => (
                                                            <>
                                                                <input type="hidden" name="pago_estado" value="pagado" />
                                                                <button
                                                                    type="submit"
                                                                    disabled={processing}
                                                                    className="rounded-xl bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700 disabled:opacity-60"
                                                                >
                                                                    Cobrar y completar
                                                                </button>
                                                            </>
                                                        )}
                                                    </Form>
                                                )}
                                                {c.google_meet_url && (
                                                    <a
                                                        href={c.google_meet_url}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                        className="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-700 hover:bg-emerald-100"
                                                    >
                                                        Google Meet
                                                    </a>
                                                )}
                                                {c.paciente_id ? (
                                                    <Link
                                                        href={`/expediente/citas/${c.id}/atender`}
                                                        className="rounded-xl bg-clinical-600 px-4 py-1.5 text-xs font-semibold text-white transition hover:bg-clinical-700"
                                                    >
                                                        {isDone ? 'Ver expediente →' : 'Abrir consulta →'}
                                                    </Link>
                                                ) : (
                                                    <Link
                                                        href="/agenda"
                                                        className="rounded-xl border border-amber-300 bg-amber-50 px-3.5 py-1.5 text-xs font-semibold text-amber-900 hover:bg-amber-100"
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
                    </div>
                </section>
            </div>
        </ClinicalLayout>
    );
}
