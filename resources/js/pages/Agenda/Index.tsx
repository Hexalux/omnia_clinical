import { Form, Link, router } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { PageMeta } from '../../types/api';

type AgendaCita = {
    id: number;
    tenant_id: number;
    paciente_id: number | null;
    profesional_id: number | null;
    consultorio_id: number | null;
    tipo: string | null;
    estado: string;
    inicia_en: string;
    termina_en: string | null;
    motivo: string | null;
    prospecto_nombre: string | null;
    google_event_id?: string | null;
    google_meet_url?: string | null;
};

type BusySlot = {
    id: number;
    user_id: number;
    google_event_id: string;
    summary: string | null;
    starts_at: string;
    ends_at: string;
    all_day: boolean;
};

type DoctorOption = {
    id: number;
    name: string;
    email: string;
    role: string;
};

type ConsultorioOption = {
    id: number;
    nombre: string;
    especialidad: string | null;
};

type PatientSearchOption = {
    id: number;
    full_name: string;
    telefono?: string;
    sexo?: string;
};

type GoogleCalendarState = {
    connected: boolean;
    configured: boolean;
    needs_reauth?: boolean;
    google_email?: string;
    calendar_id?: string;
    privacy_mode: 'discreet' | 'full' | string;
    sync_enabled: boolean;
    create_meet_links: boolean;
    webhook_active: boolean;
    last_synced_at?: string | null;
    last_sync_error?: string;
};

type GoogleCalendarOption = {
    id: string;
    summary: string;
    primary: boolean;
    accessRole: string;
};

type Filters = {
    view: 'month' | 'week' | 'day' | 'list';
    date: string;
    doctor_id: number;
    consultorio_id: number;
};

const WEEKDAYS = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];
const HOURS = Array.from({ length: 15 }, (_, i) => i + 7); // 07:00 - 21:00

function statusBadge(estado: string): string {
    switch (estado) {
        case 'confirmada':
        case 'confirmed':
            return 'bg-emerald-50 text-emerald-700 border-emerald-200';
        case 'llego':
            return 'bg-amber-50 text-amber-800 border-amber-200';
        case 'en_consulta':
            return 'bg-clinical-50 text-clinical-800 border-clinical-200';
        case 'fin_consulta':
            return 'bg-indigo-50 text-indigo-700 border-indigo-200';
        case 'completada':
        case 'completed':
            return 'bg-slate-100 text-slate-600 border-slate-200';
        case 'reprogramada':
            return 'bg-violet-50 text-violet-700 border-violet-200';
        case 'no_asistio':
            return 'bg-orange-50 text-orange-800 border-orange-200';
        case 'cancelada':
        case 'cancelled':
            return 'bg-rose-50 text-rose-700 border-rose-200 line-through';
        default:
            return 'bg-sky-50 text-sky-700 border-sky-200';
    }
}

function toDateKey(d: Date): string {
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
}

function toLocalDateTimeInput(d: Date): string {
    const h = String(d.getHours()).padStart(2, '0');
    const min = String(d.getMinutes()).padStart(2, '0');
    return `${toDateKey(d)}T${h}:${min}`;
}

function formatTime(iso: string): string {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return iso;
    return d.toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit' });
}

function startOfWeekMonday(anchor: Date): Date {
    const d = new Date(anchor.getFullYear(), anchor.getMonth(), anchor.getDate());
    const day = d.getDay(); // 0=Sun..6=Sat
    const diff = day === 0 ? -6 : 1 - day;
    d.setDate(d.getDate() + diff);
    return d;
}

function splitProspectName(full: string | null | undefined): { nombres: string; apellidos: string } {
    const clean = (full ?? '').trim().replace(/\s+/g, ' ');
    if (!clean) return { nombres: '', apellidos: '' };
    const parts = clean.split(' ');
    if (parts.length === 1) return { nombres: parts[0], apellidos: '' };
    return { nombres: parts[0], apellidos: parts.slice(1).join(' ') };
}

export default function AgendaIndex({
    appointments = [],
    pagination,
    calendar_events = [],
    busy_slots = [],
    doctors = [],
    consultorios = [],
    google_calendar,
    google_calendars = [],
    filters,
}: {
    appointments?: AgendaCita[] | null;
    pagination?: PageMeta;
    calendar_events?: AgendaCita[] | null;
    busy_slots?: BusySlot[] | null;
    doctors?: DoctorOption[] | null;
    consultorios?: ConsultorioOption[] | null;
    google_calendar?: GoogleCalendarState;
    google_calendars?: GoogleCalendarOption[] | null;
    filters?: Filters;
}) {
    const safeAppointments = appointments ?? [];
    const safeEvents = calendar_events ?? safeAppointments;
    const safeBusy = busy_slots ?? [];
    const safeDoctors = doctors ?? [];
    const safeConsultorios = consultorios ?? [];
    const safeGoogleCalendars = google_calendars ?? [];

    const [view, setView] = useState<'month' | 'week' | 'day' | 'list'>(() => {
        if (filters?.view) return filters.view;
        if (typeof window !== 'undefined' && window.innerWidth < 768) return 'list';
        return 'month';
    });
    const [anchorDateStr, setAnchorDateStr] = useState<string>(filters?.date ?? toDateKey(new Date()));
    const [doctorFilter, setDoctorFilter] = useState<number>(filters?.doctor_id ?? 0);
    const [consultorioFilter, setConsultorioFilter] = useState<number>(filters?.consultorio_id ?? 0);

    const [createModalOpen, setCreateModalOpen] = useState(false);
    const [patientQuery, setPatientQuery] = useState('');
    const [patientPhoneDraft, setPatientPhoneDraft] = useState('');
    const [selectedPatient, setSelectedPatient] = useState<PatientSearchOption | null>(null);
    const [patientResults, setPatientResults] = useState<PatientSearchOption[]>([]);
    const [patientSearching, setPatientSearching] = useState(false);
    const [patientDropdownOpen, setPatientDropdownOpen] = useState(false);
    const patientBoxRef = useRef<HTMLDivElement | null>(null);

    const resetCreateDraft = () => {
        setPatientQuery('');
        setPatientPhoneDraft('');
        setSelectedPatient(null);
        setPatientDropdownOpen(false);
    };

    useEffect(() => {
        if (!createModalOpen) return;
        const controller = new AbortController();
        const timer = window.setTimeout(async () => {
            setPatientSearching(true);
            try {
                const res = await fetch(`/agenda/pacientes?q=${encodeURIComponent(patientQuery.trim())}`, {
                    headers: { Accept: 'application/json' },
                    signal: controller.signal,
                });
                if (res.ok) {
                    const data = (await res.json()) as { patients?: PatientSearchOption[] };
                    setPatientResults(data.patients ?? []);
                }
            } catch {
                // Ignore aborted requests
            } finally {
                setPatientSearching(false);
            }
        }, 200);
        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    }, [createModalOpen, patientQuery]);

    useEffect(() => {
        if (!patientDropdownOpen) return;
        const handleClickOutside = (ev: MouseEvent) => {
            if (patientBoxRef.current && !patientBoxRef.current.contains(ev.target as Node)) {
                setPatientDropdownOpen(false);
            }
        };
        document.addEventListener('mousedown', handleClickOutside);
        return () => document.removeEventListener('mousedown', handleClickOutside);
    }, [patientDropdownOpen]);
    const [draftStartsAt, setDraftStartsAt] = useState<string>(() => {
        const d = new Date();
        d.setMinutes(0, 0, 0);
        d.setHours(d.getHours() + 1);
        return toLocalDateTimeInput(d);
    });
    const [selectedCita, setSelectedCita] = useState<AgendaCita | null>(null);
    const [showConvertProspect, setShowConvertProspect] = useState(false);
    const [showGooglePrefs, setShowGooglePrefs] = useState(false);
    const [showMcpInfo, setShowMcpInfo] = useState(false);
    const [showGcalPopover, setShowGcalPopover] = useState(false);
    const gcalWrapRef = useRef<HTMLDivElement | null>(null);

    useEffect(() => {
        if (!showGcalPopover) return;
        const handleOutside = (ev: MouseEvent) => {
            if (gcalWrapRef.current && !gcalWrapRef.current.contains(ev.target as Node)) {
                setShowGcalPopover(false);
            }
        };
        document.addEventListener('mousedown', handleOutside);
        return () => document.removeEventListener('mousedown', handleOutside);
    }, [showGcalPopover]);
    const browserTimezone = useMemo(() => {
        try {
            return Intl.DateTimeFormat().resolvedOptions().timeZone || 'America/Mexico_City';
        } catch {
            return 'America/Mexico_City';
        }
    }, []);

    const anchorDate = useMemo(() => {
        const [y, m, d] = anchorDateStr.split('-').map(Number);
        if (!y || !m || !d) return new Date();
        return new Date(y, m - 1, d);
    }, [anchorDateStr]);

    const navigateCalendar = (
        nextView: 'month' | 'week' | 'day' | 'list',
        nextDate: Date,
        nextDoc = doctorFilter,
        nextCons = consultorioFilter,
    ) => {
        const dateKey = toDateKey(nextDate);
        setView(nextView);
        setAnchorDateStr(dateKey);
        setDoctorFilter(nextDoc);
        setConsultorioFilter(nextCons);
        router.get(
            '/agenda',
            {
                view: nextView,
                date: dateKey,
                ...(nextDoc > 0 ? { doctor_id: nextDoc } : {}),
                ...(nextCons > 0 ? { consultorio_id: nextCons } : {}),
            },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    };

    const shiftDate = (delta: number) => {
        const next = new Date(anchorDate);
        if (view === 'month') next.setMonth(next.getMonth() + delta);
        else if (view === 'week') next.setDate(next.getDate() + delta * 7);
        else next.setDate(next.getDate() + delta);
        navigateCalendar(view, next);
    };

    const openQuickCreate = (date: Date, hour = 9) => {
        const target = new Date(date.getFullYear(), date.getMonth(), date.getDate(), hour, 0);
        setDraftStartsAt(toLocalDateTimeInput(target));
        resetCreateDraft();
        setCreateModalOpen(true);
    };

    const eventsByDay = useMemo(() => {
        const map = new Map<string, AgendaCita[]>();
        for (const ev of safeEvents) {
            const d = new Date(ev.inicia_en);
            if (Number.isNaN(d.getTime())) continue;
            const key = toDateKey(d);
            const list = map.get(key) ?? [];
            list.push(ev);
            map.set(key, list);
        }
        return map;
    }, [safeEvents]);

    const busyByDay = useMemo(() => {
        const map = new Map<string, BusySlot[]>();
        for (const b of safeBusy) {
            const d = new Date(b.starts_at);
            if (Number.isNaN(d.getTime())) continue;
            const key = toDateKey(d);
            const list = map.get(key) ?? [];
            list.push(b);
            map.set(key, list);
        }
        return map;
    }, [safeBusy]);

    const monthDays = useMemo(() => {
        const firstOfMonth = new Date(anchorDate.getFullYear(), anchorDate.getMonth(), 1);
        const gridStart = startOfWeekMonday(firstOfMonth);
        return Array.from({ length: 42 }, (_, i) => {
            const d = new Date(gridStart);
            d.setDate(gridStart.getDate() + i);
            return d;
        });
    }, [anchorDate]);

    const weekDays = useMemo(() => {
        const start = startOfWeekMonday(anchorDate);
        return Array.from({ length: 7 }, (_, i) => {
            const d = new Date(start);
            d.setDate(start.getDate() + i);
            return d;
        });
    }, [anchorDate]);

    const todayKey = toDateKey(new Date());
    const headerTitle = useMemo(() => {
        if (view === 'day') {
            return anchorDate.toLocaleDateString('es-MX', {
                weekday: 'long',
                day: 'numeric',
                month: 'long',
                year: 'numeric',
            });
        }
        return anchorDate.toLocaleDateString('es-MX', { month: 'long', year: 'numeric' });
    }, [anchorDate, view]);

    const doctorName = (id: number | null) => {
        if (!id) return 'Sin asignar';
        return safeDoctors.find((d) => d.id === id)?.name ?? `Médico #${id}`;
    };

    const gcal = google_calendar ?? {
        connected: false,
        configured: false,
        privacy_mode: 'discreet',
        sync_enabled: false,
        create_meet_links: false,
        webhook_active: false,
    };

    return (
        <ClinicalLayout title="Agenda y Calendario Clínico">
            <div className="space-y-4">
                {/* Calendar Toolbar (Google Calendar icon integrated right here to save ~160px) */}
                <section className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-wrap items-center gap-2">
                            <button
                                type="button"
                                onClick={() => navigateCalendar(view, new Date())}
                                className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
                            >
                                Hoy
                            </button>
                            <div className="flex items-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50">
                                <button
                                    type="button"
                                    onClick={() => shiftDate(-1)}
                                    className="px-2.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
                                >
                                    ‹
                                </button>
                                <button
                                    type="button"
                                    onClick={() => shiftDate(1)}
                                    className="border-l border-slate-200 px-2.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
                                >
                                    ›
                                </button>
                            </div>
                            <h2 className="ml-1 text-base font-bold capitalize text-slate-900">{headerTitle}</h2>
                        </div>

                        <div className="flex flex-wrap items-center gap-2">
                            <select
                                value={doctorFilter}
                                onChange={(e) =>
                                    navigateCalendar(view, anchorDate, Number(e.target.value), consultorioFilter)
                                }
                                className="rounded-xl border border-slate-200 bg-white px-2.5 py-1.5 text-xs text-slate-700"
                            >
                                <option value={0}>Todos los médicos</option>
                                {safeDoctors.map((doc) => (
                                    <option key={doc.id} value={doc.id}>
                                        {doc.name}
                                    </option>
                                ))}
                            </select>

                            {safeConsultorios.length > 0 && (
                                <select
                                    value={consultorioFilter}
                                    onChange={(e) =>
                                        navigateCalendar(view, anchorDate, doctorFilter, Number(e.target.value))
                                    }
                                    className="rounded-xl border border-slate-200 bg-white px-2.5 py-1.5 text-xs text-slate-700"
                                >
                                    <option value={0}>Todos los consultorios</option>
                                    {safeConsultorios.map((c) => (
                                        <option key={c.id} value={c.id}>
                                            {c.nombre}
                                        </option>
                                    ))}
                                </select>
                            )}

                            <div className="flex overflow-hidden rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold">
                                {(['month', 'week', 'day', 'list'] as const).map((v) => (
                                    <button
                                        key={v}
                                        type="button"
                                        onClick={() => navigateCalendar(v, anchorDate)}
                                        className={`px-3 py-1.5 capitalize transition ${
                                            view === v
                                                ? 'bg-clinical-600 text-white'
                                                : 'text-slate-700 hover:bg-slate-100'
                                        }`}
                                    >
                                        {v === 'month'
                                            ? 'Mes'
                                            : v === 'week'
                                              ? 'Semana'
                                              : v === 'day'
                                                ? 'Día'
                                                : 'Lista'}
                                    </button>
                                ))}
                            </div>

                            {/* Dynamic Google Calendar Icon (Vivid color = connected, Amber = reauth, Gray = click to OAuth) */}
                            <div className="relative" ref={gcalWrapRef}>
                                {gcal.connected ? (
                                    <button
                                        type="button"
                                        onClick={() => setShowGcalPopover((v) => !v)}
                                        title={
                                            gcal.needs_reauth
                                                ? `Google Calendar requiere reconexión · ${gcal.google_email ?? ''}`
                                                : `Google Calendar conectado · ${gcal.google_email ?? ''}`
                                        }
                                        aria-label="Opciones de Google Calendar"
                                        className={`relative flex h-9 w-9 items-center justify-center rounded-xl border bg-white shadow-2xs transition hover:-translate-y-0.5 hover:shadow-xs ${
                                            gcal.needs_reauth
                                                ? 'border-amber-300 bg-amber-50'
                                                : 'border-slate-200 hover:border-clinical-300'
                                        }`}
                                    >
                                        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                                            <rect x="3" y="4" width="18" height="17" rx="3" fill="#ffffff" stroke="#cbd5e1" strokeWidth="1" />
                                            <path d="M3 7a3 3 0 0 1 3-3h12a3 3 0 0 1 3 3v2H3V7z" fill="#4285F4" />
                                            <rect x="3" y="9" width="5" height="6" fill="#FBBC05" fillOpacity="0.25" />
                                            <rect x="16" y="9" width="5" height="6" fill="#34A853" fillOpacity="0.25" />
                                            <path d="M16 21h2a3 3 0 0 0 3-3v-3h-5v6z" fill="#EA4335" />
                                            <path d="M3 15v3a3 3 0 0 0 3 3h2v-6H3z" fill="#34A853" />
                                            <text x="12" y="16.5" textAnchor="middle" fontSize="8.5" fontWeight="800" fill="#1a73e8" fontFamily="Arial,sans-serif">
                                                31
                                            </text>
                                        </svg>
                                        <span
                                            className={`absolute -right-0.5 -bottom-0.5 h-2.5 w-2.5 rounded-full border-2 border-white ${
                                                gcal.needs_reauth ? 'bg-amber-500' : 'bg-emerald-500'
                                            }`}
                                        />
                                    </button>
                                ) : (
                                    <a
                                        href={gcal.configured ? '/agenda/google/connect' : '#'}
                                        onClick={(e) => {
                                            if (!gcal.configured) e.preventDefault();
                                        }}
                                        title={
                                            gcal.configured
                                                ? 'Google Calendar no conectado · Clic para iniciar sesión y sincronizar'
                                                : 'Configura GOOGLE_CLIENT_ID y GOOGLE_CLIENT_SECRET en .env'
                                        }
                                        aria-label="Conectar Google Calendar"
                                        className={`relative flex h-9 w-9 items-center justify-center rounded-xl border border-slate-200 bg-slate-50 transition ${
                                            gcal.configured
                                                ? 'hover:border-clinical-400 hover:bg-white'
                                                : 'cursor-not-allowed opacity-60'
                                        }`}
                                    >
                                        <svg
                                            width="20"
                                            height="20"
                                            viewBox="0 0 24 24"
                                            fill="none"
                                            aria-hidden="true"
                                            className="grayscale opacity-60"
                                        >
                                            <rect x="3" y="4" width="18" height="17" rx="3" fill="#ffffff" stroke="#cbd5e1" strokeWidth="1" />
                                            <path d="M3 7a3 3 0 0 1 3-3h12a3 3 0 0 1 3 3v2H3V7z" fill="#4285F4" />
                                            <path d="M16 21h2a3 3 0 0 0 3-3v-3h-5v6z" fill="#EA4335" />
                                            <path d="M3 15v3a3 3 0 0 0 3 3h2v-6H3z" fill="#34A853" />
                                            <text x="12" y="16.5" textAnchor="middle" fontSize="8.5" fontWeight="800" fill="#475569" fontFamily="Arial,sans-serif">
                                                31
                                            </text>
                                        </svg>
                                        <span className="absolute -right-0.5 -bottom-0.5 h-2.5 w-2.5 rounded-full border-2 border-white bg-slate-400" />
                                    </a>
                                )}

                                {showGcalPopover && gcal.connected && (
                                    <div className="absolute right-0 top-11 z-40 w-72 rounded-2xl border border-slate-200 bg-white p-3.5 shadow-xl">
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="text-xs font-bold text-slate-900">Google Calendar</span>
                                            <span
                                                className={`rounded-full px-2 py-0.5 text-xs font-bold ${
                                                    gcal.needs_reauth
                                                        ? 'bg-amber-50 text-amber-800 border border-amber-200'
                                                        : 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                                                }`}
                                            >
                                                {gcal.needs_reauth ? 'Reconexión' : 'Conectado'}
                                            </span>
                                        </div>
                                        <div className="mt-2 space-y-0.5 text-xs text-slate-500">
                                            {gcal.google_email && (
                                                <div className="truncate font-medium text-slate-700">
                                                    {gcal.google_email}
                                                </div>
                                            )}
                                            <div>
                                                Privacidad:{' '}
                                                {gcal.privacy_mode === 'full' ? 'Completo' : 'Discreto'}
                                                {gcal.webhook_active ? ' · Webhook activo' : ''}
                                            </div>
                                            {gcal.last_synced_at && (
                                                <div>
                                                    Última sync: {new Date(gcal.last_synced_at).toLocaleString('es-MX')}
                                                </div>
                                            )}
                                            {gcal.last_sync_error && (
                                                <div className="pt-1 text-rose-600">{gcal.last_sync_error}</div>
                                            )}
                                        </div>

                                        <div className="mt-3 grid grid-cols-2 gap-1.5">
                                            {gcal.needs_reauth ? (
                                                <a
                                                    href="/agenda/google/connect"
                                                    className="col-span-2 rounded-lg bg-amber-600 px-2.5 py-1.5 text-center text-xs font-semibold text-white hover:bg-amber-700"
                                                >
                                                    Reconectar cuenta Google
                                                </a>
                                            ) : (
                                                <Form action="/agenda/google/sync" method="post">
                                                    {({ processing }) => (
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="w-full rounded-lg bg-clinical-600 px-2.5 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                                        >
                                                            {processing ? 'Sincronizando...' : '↻ Sincronizar'}
                                                        </button>
                                                    )}
                                                </Form>
                                            )}
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setShowGooglePrefs((v) => !v);
                                                    setShowGcalPopover(false);
                                                }}
                                                className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                            >
                                                Preferencias
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setShowMcpInfo((v) => !v);
                                                    setShowGcalPopover(false);
                                                }}
                                                className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                            >
                                                MCP IA
                                            </button>
                                            <Form action="/agenda/google" method="delete">
                                                {({ processing }) => (
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        className="w-full rounded-lg border border-rose-200 px-2.5 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-50 disabled:opacity-50"
                                                    >
                                                        Desconectar
                                                    </button>
                                                )}
                                            </Form>
                                        </div>
                                    </div>
                                )}
                            </div>

                            <button
                                type="button"
                                onClick={() => openQuickCreate(anchorDate, 9)}
                                className="rounded-xl bg-clinical-600 px-3.5 py-1.5 text-xs font-bold text-white shadow-xs transition hover:bg-clinical-700"
                            >
                                + Nueva cita
                            </button>
                        </div>
                    </div>

                    {showGooglePrefs && gcal.connected && (
                        <Form
                            action="/agenda/google/settings"
                            method="post"
                            className="mt-4 grid gap-3 border-t border-slate-100 pt-4 sm:grid-cols-5 items-end"
                        >
                            {({ processing }) => (
                                <>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Calendario de Google
                                        </label>
                                        <select
                                            name="calendar_id"
                                            defaultValue={gcal.calendar_id || 'primary'}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                                        >
                                            <option value="primary">Calendario principal (primary)</option>
                                            {safeGoogleCalendars
                                                .filter((c) => !c.primary && c.id !== 'primary')
                                                .map((c) => (
                                                    <option key={c.id} value={c.id}>
                                                        {c.summary || c.id}
                                                    </option>
                                                ))}
                                        </select>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Privacidad en Google Calendar
                                        </label>
                                        <select
                                            name="privacy_mode"
                                            defaultValue={gcal.privacy_mode}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                                        >
                                            <option value="discreet">Discreto (solo "Consulta médica #ID")</option>
                                            <option value="full">Completo (nombre del paciente y motivo)</option>
                                        </select>
                                    </div>
                                    <label className="flex items-center gap-2 text-xs text-slate-700">
                                        <input
                                            type="checkbox"
                                            name="sync_enabled"
                                            value="true"
                                            defaultChecked={gcal.sync_enabled}
                                            className="rounded border-slate-300"
                                        />
                                        Sincronización automática activa
                                    </label>
                                    <label className="flex items-center gap-2 text-xs text-slate-700">
                                        <input
                                            type="checkbox"
                                            name="create_meet_links"
                                            value="true"
                                            defaultChecked={gcal.create_meet_links}
                                            className="rounded border-slate-300"
                                        />
                                        Generar enlace Google Meet
                                    </label>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
                                    >
                                        Guardar preferencias
                                    </button>
                                </>
                            )}
                        </Form>
                    )}

                    {showMcpInfo && (
                        <div className="mt-4 rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs text-slate-700">
                            <p className="font-semibold text-slate-900">
                                Servidor MCP de Agenda activo (Protocolo 2025-03-26)
                            </p>
                            <p className="mt-1">
                                Endpoint Streamable HTTP:{' '}
                                <code className="rounded bg-white px-1.5 py-0.5 font-mono text-clinical-700">
                                    POST /api/mcp
                                </code>{' '}
                                (requiere <code className="font-mono">Authorization: Bearer &lt;token&gt;</code> con
                                permisos de clínica y RLS).
                            </p>
                            <p className="mt-1 text-slate-600">
                                Herramientas expuestas: <code className="font-mono">agenda_list_appointments</code>,{' '}
                                <code className="font-mono">agenda_check_availability</code>,{' '}
                                <code className="font-mono">agenda_create_appointment</code>,{' '}
                                <code className="font-mono">agenda_reschedule_appointment</code>,{' '}
                                <code className="font-mono">agenda_update_appointment_status</code>.
                            </p>
                        </div>
                    )}

                    {/* MONTH VIEW */}
                    {view === 'month' && (
                        <div className="mt-4">
                            <div className="grid grid-cols-7 border-b border-slate-200 pb-2 text-center text-xs font-semibold text-slate-500">
                                {WEEKDAYS.map((day) => (
                                    <div key={day}>{day}</div>
                                ))}
                            </div>
                            <div className="grid grid-cols-7 divide-x divide-y divide-slate-200 border-x border-b border-slate-200">
                                {monthDays.map((day) => {
                                    const key = toDateKey(day);
                                    const isCurrentMonth = day.getMonth() === anchorDate.getMonth();
                                    const isToday = key === todayKey;
                                    const dayEvents = eventsByDay.get(key) ?? [];
                                    const dayBusy = busyByDay.get(key) ?? [];
                                    return (
                                        <div
                                            key={key}
                                            onClick={() => openQuickCreate(day, 9)}
                                            className={`min-h-[112px] p-1.5 cursor-pointer transition hover:bg-slate-50/80 ${
                                                isCurrentMonth ? 'bg-white' : 'bg-slate-50/60 text-slate-400'
                                            }`}
                                        >
                                            <div className="flex items-center justify-between">
                                                <span
                                                    className={`inline-flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold ${
                                                        isToday
                                                            ? 'bg-clinical-600 text-white'
                                                            : isCurrentMonth
                                                              ? 'text-slate-700'
                                                              : 'text-slate-400'
                                                    }`}
                                                >
                                                    {day.getDate()}
                                                </span>
                                                {dayEvents.length > 0 && (
                                                    <span className="text-xs text-slate-400">
                                                        {dayEvents.length}
                                                    </span>
                                                )}
                                            </div>
                                            <div className="mt-1 space-y-1">
                                                {dayEvents.slice(0, 3).map((ev) => (
                                                    <button
                                                        key={ev.id}
                                                        type="button"
                                                        onClick={(e) => {
                                                            e.stopPropagation();
                                                            setSelectedCita(ev);
                                                        }}
                                                        className={`block w-full truncate rounded border px-1.5 py-0.5 text-left text-xs font-medium ${statusBadge(ev.estado)}`}
                                                    >
                                                        {formatTime(ev.inicia_en)}{' '}
                                                        {ev.prospecto_nombre || `Cita #${ev.id}`}
                                                    </button>
                                                ))}
                                                {dayBusy.slice(0, 2).map((b) => (
                                                    <div
                                                        key={`busy-${b.id}`}
                                                        onClick={(e) => e.stopPropagation()}
                                                        className="truncate rounded border border-amber-200 bg-amber-50 px-1.5 py-0.5 text-xs font-medium text-amber-800"
                                                    >
                                                        {b.all_day ? 'Todo el día' : formatTime(b.starts_at)}{' '}
                                                        {b.summary || 'Ocupado (Google)'}
                                                    </div>
                                                ))}
                                                {dayEvents.length > 3 && (
                                                    <p className="text-xs font-medium text-clinical-600 pl-1">
                                                        +{dayEvents.length - 3} más
                                                    </p>
                                                )}
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        </div>
                    )}

                    {/* WEEK VIEW */}
                    {view === 'week' && (
                        <div className="mt-4 overflow-x-auto">
                            <div className="min-w-[760px]">
                                <div className="grid grid-cols-8 border-b border-slate-200 pb-2 text-xs font-semibold text-slate-600">
                                    <div className="text-slate-400">Hora</div>
                                    {weekDays.map((d) => {
                                        const key = toDateKey(d);
                                        return (
                                            <div
                                                key={key}
                                                className={`text-center ${key === todayKey ? 'text-clinical-600' : ''}`}
                                            >
                                                {d.toLocaleDateString('es-MX', { weekday: 'short', day: 'numeric' })}
                                            </div>
                                        );
                                    })}
                                </div>
                                <div className="divide-y divide-slate-100">
                                    {HOURS.map((hour) => (
                                        <div key={hour} className="grid grid-cols-8 min-h-[54px]">
                                            <div className="pr-2 py-2 text-right text-xs font-medium text-slate-400">
                                                {String(hour).padStart(2, '0')}:00
                                            </div>
                                            {weekDays.map((d) => {
                                                const key = toDateKey(d);
                                                const slotEvents = (eventsByDay.get(key) ?? []).filter(
                                                    (ev) => new Date(ev.inicia_en).getHours() === hour,
                                                );
                                                const slotBusy = (busyByDay.get(key) ?? []).filter(
                                                    (b) => new Date(b.starts_at).getHours() === hour,
                                                );
                                                return (
                                                    <div
                                                        key={`${key}-${hour}`}
                                                        onClick={() => openQuickCreate(d, hour)}
                                                        className="border-l border-slate-100 p-1 cursor-pointer hover:bg-sky-50/40 space-y-1"
                                                    >
                                                        {slotEvents.map((ev) => (
                                                            <button
                                                                key={ev.id}
                                                                type="button"
                                                                onClick={(e) => {
                                                                    e.stopPropagation();
                                                                    setSelectedCita(ev);
                                                                }}
                                                                className={`block w-full truncate rounded border px-1.5 py-0.5 text-left text-xs font-medium ${statusBadge(ev.estado)}`}
                                                            >
                                                                {formatTime(ev.inicia_en)}{' '}
                                                                {ev.prospecto_nombre || `Cita #${ev.id}`}
                                                            </button>
                                                        ))}
                                                        {slotBusy.map((b) => (
                                                            <div
                                                                key={`wb-${b.id}`}
                                                                onClick={(e) => e.stopPropagation()}
                                                                className="truncate rounded border border-amber-200 bg-amber-50 px-1.5 py-0.5 text-xs text-amber-800"
                                                            >
                                                                {b.summary || 'Ocupado (Google)'}
                                                            </div>
                                                        ))}
                                                    </div>
                                                );
                                            })}
                                        </div>
                                    ))}
                                </div>
                            </div>
                        </div>
                    )}

                    {/* DAY VIEW */}
                    {view === 'day' && (
                        <div className="mt-4 divide-y divide-slate-100 border rounded-xl border-slate-200">
                            {HOURS.map((hour) => {
                                const key = toDateKey(anchorDate);
                                const slotEvents = (eventsByDay.get(key) ?? []).filter(
                                    (ev) => new Date(ev.inicia_en).getHours() === hour,
                                );
                                const slotBusy = (busyByDay.get(key) ?? []).filter(
                                    (b) => new Date(b.starts_at).getHours() === hour,
                                );
                                return (
                                    <div
                                        key={hour}
                                        onClick={() => openQuickCreate(anchorDate, hour)}
                                        className="flex gap-4 p-2.5 cursor-pointer hover:bg-slate-50"
                                    >
                                        <div className="w-16 shrink-0 text-xs font-semibold text-slate-400">
                                            {String(hour).padStart(2, '0')}:00
                                        </div>
                                        <div className="flex-1 space-y-1.5">
                                            {slotEvents.map((ev) => (
                                                <div
                                                    key={ev.id}
                                                    onClick={(e) => {
                                                        e.stopPropagation();
                                                        setSelectedCita(ev);
                                                    }}
                                                    className={`flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2 text-xs ${statusBadge(ev.estado)}`}
                                                >
                                                    <div>
                                                        <p className="font-semibold">
                                                            {formatTime(ev.inicia_en)} ·{' '}
                                                            {ev.prospecto_nombre || `Cita #${ev.id}`}
                                                        </p>
                                                        <p className="opacity-80">
                                                            {doctorName(ev.profesional_id)}
                                                            {ev.motivo ? ` · ${ev.motivo}` : ''}
                                                        </p>
                                                    </div>
                                                    <span className="capitalize font-semibold">{ev.estado}</span>
                                                </div>
                                            ))}
                                            {slotBusy.map((b) => (
                                                <div
                                                    key={`db-${b.id}`}
                                                    onClick={(e) => e.stopPropagation()}
                                                    className="rounded-lg border border-amber-200 bg-amber-50 px-3 py-1.5 text-xs font-medium text-amber-800"
                                                >
                                                    {formatTime(b.starts_at)} – {formatTime(b.ends_at)} ·{' '}
                                                    {b.summary || 'Ocupado (Google Calendar)'}
                                                </div>
                                            ))}
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    )}

                    {/* LIST VIEW */}
                    {view === 'list' && (
                        <div className="mt-4">
                            <div className="flex items-center justify-between pb-2 border-b border-slate-100">
                                <span className="text-xs font-semibold text-slate-600">
                                    Total: {pagination?.total ?? safeAppointments.length} citas
                                </span>
                                {pagination && pagination.last_page > 1 && (
                                    <div className="flex items-center gap-2 text-xs text-slate-600">
                                        {pagination.page > 1 && (
                                            <Link
                                                href={`/agenda?view=list&page=${pagination.page - 1}&per_page=${pagination.per_page}`}
                                                className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                            >
                                                Anterior
                                            </Link>
                                        )}
                                        <span>
                                            Página {pagination.page} de {pagination.last_page}
                                        </span>
                                        {pagination.page < pagination.last_page && (
                                            <Link
                                                href={`/agenda?view=list&page=${pagination.page + 1}&per_page=${pagination.per_page}`}
                                                className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                            >
                                                Siguiente
                                            </Link>
                                        )}
                                    </div>
                                )}
                            </div>
                            <div className="divide-y divide-slate-100">
                                {safeAppointments.length === 0 ? (
                                    <p className="py-8 text-center text-sm text-slate-400">
                                        No hay citas registradas en esta clínica.
                                    </p>
                                ) : (
                                    safeAppointments.map((appt) => {
                                        const displayName =
                                            appt.prospecto_nombre ||
                                            (appt.paciente_id ? `Paciente #${appt.paciente_id}` : `Cita #${appt.id}`);
                                        const canConfirm =
                                            appt.estado === 'programada' || appt.estado === 'scheduled';
                                        return (
                                            <div
                                                key={appt.id}
                                                className="flex flex-wrap items-center justify-between gap-3 py-3"
                                            >
                                                <div>
                                                    <p className="text-sm font-semibold text-slate-900">
                                                        {displayName}
                                                    </p>
                                                    <p className="text-xs text-slate-500">
                                                        {new Date(appt.inicia_en).toLocaleString('es-MX')}
                                                        {appt.motivo ? ` · ${appt.motivo}` : ''}
                                                        {appt.google_event_id ? ' · Sincronizada con Google' : ''}
                                                    </p>
                                                </div>
                                                <div className="flex items-center gap-2">
                                                    <span
                                                        className={`rounded-full border px-2.5 py-0.5 text-xs font-medium ${statusBadge(appt.estado)}`}
                                                    >
                                                        {appt.estado}
                                                    </span>
                                                    {canConfirm && (
                                                        <Form action={`/agenda/${appt.id}`} method="patch">
                                                            {({ processing }) => (
                                                                <>
                                                                    <input
                                                                        type="hidden"
                                                                        name="status"
                                                                        value="confirmada"
                                                                    />
                                                                    <button
                                                                        type="submit"
                                                                        disabled={processing}
                                                                        className="rounded-lg border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700 hover:bg-emerald-100"
                                                                    >
                                                                        Confirmar
                                                                    </button>
                                                                </>
                                                            )}
                                                        </Form>
                                                    )}
                                                    <button
                                                        type="button"
                                                        onClick={() => setSelectedCita(appt)}
                                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Gestionar
                                                    </button>
                                                </div>
                                            </div>
                                        );
                                    })
                                )}
                            </div>
                        </div>
                    )}
                </section>
            </div>

            {/* CREATE APPOINTMENT MODAL */}
            {createModalOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4">
                    <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
                        <div className="flex items-center justify-between">
                            <h3 className="text-base font-semibold text-slate-900">Nueva cita clínica</h3>
                            <button
                                type="button"
                                onClick={() => setCreateModalOpen(false)}
                                className="text-slate-400 hover:text-slate-600 text-sm"
                            >
                                ✕
                            </button>
                        </div>
                        <Form
                            action="/agenda"
                            method="post"
                            onSuccess={() => {
                                resetCreateDraft();
                                setCreateModalOpen(false);
                            }}
                            className="mt-4 space-y-3"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <input type="hidden" name="timezone" value={browserTimezone} />
                                    {selectedPatient && (
                                        <input type="hidden" name="patient_id" value={String(selectedPatient.id)} />
                                    )}
                                    <div ref={patientBoxRef} className="relative">
                                        <div className="flex items-center justify-between gap-2">
                                            <label className="block text-xs font-medium text-slate-700">
                                                Paciente (busca registrado o escribe uno nuevo)
                                            </label>
                                            {selectedPatient && (
                                                <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 border border-emerald-200 px-2 py-0.5 text-xs font-medium text-emerald-700">
                                                    Expediente #{selectedPatient.id}
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            setSelectedPatient(null);
                                                            setPatientQuery('');
                                                            setPatientPhoneDraft('');
                                                            setPatientDropdownOpen(true);
                                                        }}
                                                        className="text-emerald-700 hover:text-emerald-900 font-bold"
                                                        title="Quitar paciente seleccionado"
                                                    >
                                                        ×
                                                    </button>
                                                </span>
                                            )}
                                        </div>
                                        <input
                                            name="patient_name"
                                            value={patientQuery}
                                            onFocus={() => setPatientDropdownOpen(true)}
                                            onChange={(e) => {
                                                setPatientQuery(e.target.value);
                                                if (selectedPatient) setSelectedPatient(null);
                                                setPatientDropdownOpen(true);
                                            }}
                                            autoComplete="off"
                                            required
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            placeholder="Escribe nombre, apellidos o teléfono..."
                                        />
                                        {patientDropdownOpen && (
                                            <div className="absolute left-0 right-0 z-30 mt-1 max-h-56 overflow-y-auto rounded-xl border border-slate-200 bg-white shadow-lg">
                                                {patientSearching ? (
                                                    <div className="px-3 py-2.5 text-xs text-slate-500">
                                                        Buscando pacientes...
                                                    </div>
                                                ) : patientResults.length > 0 ? (
                                                    <ul className="divide-y divide-slate-100">
                                                        {patientResults.map((p) => (
                                                            <li key={p.id}>
                                                                <button
                                                                    type="button"
                                                                    onClick={() => {
                                                                        setSelectedPatient(p);
                                                                        setPatientQuery(p.full_name);
                                                                        if (p.telefono) {
                                                                            setPatientPhoneDraft(p.telefono);
                                                                        }
                                                                        setPatientDropdownOpen(false);
                                                                    }}
                                                                    className="flex w-full items-center justify-between gap-2 px-3 py-2 text-left hover:bg-sky-50"
                                                                >
                                                                    <div className="min-w-0">
                                                                        <p className="truncate text-xs font-semibold text-slate-900">
                                                                            {p.full_name}
                                                                        </p>
                                                                        <p className="text-xs text-slate-500">
                                                                            Expediente #{p.id}
                                                                            {p.telefono ? ` · ${p.telefono}` : ''}
                                                                        </p>
                                                                    </div>
                                                                    <span className="shrink-0 rounded bg-slate-100 px-1.5 py-0.5 text-xs font-medium text-slate-600">
                                                                        Seleccionar
                                                                    </span>
                                                                </button>
                                                            </li>
                                                        ))}
                                                    </ul>
                                                ) : (
                                                    <div className="px-3 py-2.5 text-xs text-slate-500">
                                                        {patientQuery.trim()
                                                            ? 'Sin coincidencias en expedientes — se agendará como paciente nuevo/prospecto.'
                                                            : 'Aún no hay pacientes registrados.'}
                                                    </div>
                                                )}
                                            </div>
                                        )}
                                        {errors.patient_name && (
                                            <p className="mt-1 text-xs text-rose-600">{errors.patient_name}</p>
                                        )}
                                    </div>
                                    <div className="grid grid-cols-2 gap-3">
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">Teléfono</label>
                                            <input
                                                name="patient_phone"
                                                value={patientPhoneDraft}
                                                onChange={(e) => setPatientPhoneDraft(e.target.value)}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                placeholder="55 1234 5678"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">Tipo</label>
                                            <select
                                                name="tipo"
                                                defaultValue="consulta"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            >
                                                <option value="consulta">Consulta</option>
                                                <option value="seguimiento">Seguimiento</option>
                                                <option value="teleconsulta">Teleconsulta</option>
                                                <option value="procedimiento">Procedimiento</option>
                                            </select>
                                        </div>
                                    </div>
                                    <div className="space-y-2 rounded-lg border border-emerald-200 bg-emerald-50/40 p-2.5">
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Correo del paciente (opcional, recordatorio 24h)
                                            </label>
                                            <input
                                                name="patient_email"
                                                type="email"
                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                                                placeholder="paciente@correo.com"
                                            />
                                        </div>
                                        <label className="flex items-start gap-2 text-xs text-slate-700">
                                            <input
                                                type="checkbox"
                                                name="whatsapp_optin"
                                                value="true"
                                                className="mt-0.5"
                                            />
                                            <span>
                                                El paciente acepta recibir por <strong>WhatsApp</strong> la confirmación
                                                de su cita, el recordatorio 24 horas antes, recetas y resultados (puede
                                                darse de baja respondiendo <strong>BAJA</strong>).
                                            </span>
                                        </label>
                                    </div>
                                    {safeDoctors.length > 0 && (
                                        <div className="grid grid-cols-2 gap-3">
                                            <div>
                                                <label className="block text-xs font-medium text-slate-700">
                                                    Médico
                                                </label>
                                                <select
                                                    name="doctor_id"
                                                    defaultValue={doctorFilter > 0 ? doctorFilter : ''}
                                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                >
                                                    <option value="">Mi agenda</option>
                                                    {safeDoctors.map((doc) => (
                                                        <option key={doc.id} value={doc.id}>
                                                            {doc.name}
                                                        </option>
                                                    ))}
                                                </select>
                                            </div>
                                            {safeConsultorios.length > 0 && (
                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Consultorio
                                                    </label>
                                                    <select
                                                        name="consultorio_id"
                                                        defaultValue={consultorioFilter > 0 ? consultorioFilter : ''}
                                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                    >
                                                        <option value="">Opcional</option>
                                                        {safeConsultorios.map((c) => (
                                                            <option key={c.id} value={c.id}>
                                                                {c.nombre}
                                                            </option>
                                                        ))}
                                                    </select>
                                                </div>
                                            )}
                                        </div>
                                    )}
                                    <div className="grid grid-cols-3 gap-3">
                                        <div className="col-span-2">
                                            <label className="block text-xs font-medium text-slate-700">
                                                Fecha y hora
                                            </label>
                                            <input
                                                name="starts_at"
                                                type="datetime-local"
                                                defaultValue={draftStartsAt}
                                                required
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            {errors.starts_at && (
                                                <p className="mt-1 text-xs text-rose-600">{errors.starts_at}</p>
                                            )}
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Duración (min)
                                            </label>
                                            <input
                                                name="duration_min"
                                                type="number"
                                                defaultValue={30}
                                                min={10}
                                                max={240}
                                                required
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">Motivo</label>
                                        <input
                                            name="reason"
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            placeholder="Consulta general"
                                        />
                                    </div>
                                    <div className="flex justify-end gap-2 pt-2">
                                        <button
                                            type="button"
                                            onClick={() => setCreateModalOpen(false)}
                                            className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-medium text-slate-700"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                        >
                                            {processing ? 'Agendando...' : 'Agendar cita'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}

            {/* APPOINTMENT DETAIL & ACTIONS MODAL */}
            {selectedCita && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4">
                    <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl space-y-4">
                        <div className="flex items-start justify-between gap-2">
                            <div>
                                <h3 className="text-base font-semibold text-slate-900">
                                    {selectedCita.prospecto_nombre ||
                                        (selectedCita.paciente_id
                                            ? `Paciente #${selectedCita.paciente_id}`
                                            : `Cita #${selectedCita.id}`)}
                                </h3>
                                <p className="text-xs text-slate-500 mt-0.5">
                                    {new Date(selectedCita.inicia_en).toLocaleString('es-MX')} ·{' '}
                                    {doctorName(selectedCita.profesional_id)}
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => {
                                    setSelectedCita(null);
                                    setShowConvertProspect(false);
                                }}
                                className="text-slate-400 hover:text-slate-600 text-sm"
                            >
                                ✕
                            </button>
                        </div>

                        <div className="flex flex-wrap items-center gap-2 text-xs">
                            <span
                                className={`rounded-full border px-2.5 py-0.5 font-medium capitalize ${statusBadge(selectedCita.estado)}`}
                            >
                                {selectedCita.estado}
                            </span>
                            {!selectedCita.paciente_id && (
                                <span className="rounded-full bg-amber-50 border border-amber-200 px-2.5 py-0.5 font-medium text-amber-800">
                                    Prospecto (sin expediente)
                                </span>
                            )}
                            {selectedCita.google_event_id && (
                                <span className="rounded-full bg-sky-50 border border-sky-200 px-2.5 py-0.5 font-medium text-sky-700">
                                    Sincronizada con Google Calendar
                                </span>
                            )}
                            {selectedCita.google_meet_url && (
                                <a
                                    href={selectedCita.google_meet_url}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="rounded-full bg-emerald-50 border border-emerald-200 px-2.5 py-0.5 font-semibold text-emerald-700 hover:bg-emerald-100"
                                >
                                    Abrir Google Meet
                                </a>
                            )}
                        </div>

                        {selectedCita.motivo && (
                            <p className="rounded-lg bg-slate-50 p-3 text-xs text-slate-700">
                                <span className="font-semibold">Motivo:</span> {selectedCita.motivo}
                            </p>
                        )}

                        {/* Status quick transitions */}
                        <div className="flex flex-wrap gap-2">
                            {selectedCita.estado !== 'confirmada' &&
                                selectedCita.estado !== 'completada' &&
                                selectedCita.estado !== 'cancelada' && (
                                    <Form
                                        action={`/agenda/${selectedCita.id}`}
                                        method="patch"
                                        onSuccess={() => setSelectedCita(null)}
                                    >
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="status" value="confirmada" />
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700"
                                                >
                                                    Confirmar
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                )}
                            {(selectedCita.estado === 'programada' ||
                                selectedCita.estado === 'confirmada' ||
                                selectedCita.estado === 'reprogramada') && (
                                <Form
                                    action={`/agenda/${selectedCita.id}`}
                                    method="patch"
                                    onSuccess={() => setSelectedCita(null)}
                                >
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="status" value="llego" />
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg bg-amber-500 px-3 py-1.5 text-xs font-semibold text-slate-950 hover:bg-amber-600"
                                            >
                                                Llegó (Sala de espera)
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            {selectedCita.estado !== 'completada' && selectedCita.estado !== 'cancelada' && (
                                <Form
                                    action={`/agenda/${selectedCita.id}`}
                                    method="patch"
                                    onSuccess={() => setSelectedCita(null)}
                                >
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="status" value="fin_consulta" />
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700"
                                            >
                                                Fin consulta
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            {selectedCita.estado !== 'completada' && selectedCita.estado !== 'cancelada' && (
                                <Form
                                    action={`/agenda/${selectedCita.id}`}
                                    method="patch"
                                    onSuccess={() => setSelectedCita(null)}
                                >
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="pago_estado" value="pagado" />
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg bg-slate-800 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-900"
                                            >
                                                Cobrar y completar
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            {selectedCita.estado !== 'completada' && selectedCita.estado !== 'cancelada' && (
                                <Form
                                    action={`/agenda/${selectedCita.id}`}
                                    method="patch"
                                    onSuccess={() => setSelectedCita(null)}
                                >
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="pago_estado" value="incluido_paquete" />
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg border border-clinical-200 bg-clinical-50 px-3 py-1.5 text-xs font-semibold text-clinical-800 hover:bg-clinical-100"
                                            >
                                                Paquete / Plan
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            {selectedCita.estado !== 'completada' &&
                                selectedCita.estado !== 'no_asistio' &&
                                selectedCita.estado !== 'cancelada' && (
                                    <Form
                                        action={`/agenda/${selectedCita.id}`}
                                        method="patch"
                                        onSuccess={() => setSelectedCita(null)}
                                    >
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="status" value="no_asistio" />
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded-lg border border-orange-200 bg-orange-50 px-3 py-1.5 text-xs font-semibold text-orange-800 hover:bg-orange-100"
                                                >
                                                    No asistió
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                )}
                            {selectedCita.estado !== 'cancelada' && (
                                <Form
                                    action={`/agenda/${selectedCita.id}`}
                                    method="patch"
                                    onSuccess={() => setSelectedCita(null)}
                                >
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="status" value="cancelada" />
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-100"
                                            >
                                                Cancelar cita
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            {selectedCita.paciente_id ? (
                                <Link
                                    href={`/expediente/citas/${selectedCita.id}/atender`}
                                    className="rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                >
                                    Atender en Expediente
                                </Link>
                            ) : (
                                <button
                                    type="button"
                                    onClick={() => setShowConvertProspect((v) => !v)}
                                    className="rounded-lg bg-amber-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-amber-700"
                                >
                                    {showConvertProspect ? 'Ocultar alta' : 'Convertir a paciente'}
                                </button>
                            )}
                        </div>

                        {!selectedCita.paciente_id && showConvertProspect && (
                            <Form
                                action={`/agenda/${selectedCita.id}/convertir-paciente`}
                                method="post"
                                onSuccess={() => {
                                    setShowConvertProspect(false);
                                    setSelectedCita(null);
                                }}
                                className="rounded-xl border border-amber-200 bg-amber-50/50 p-3 space-y-2.5"
                            >
                                {({ errors, processing }) => {
                                    const split = splitProspectName(selectedCita.prospecto_nombre);
                                    return (
                                        <>
                                            <p className="text-xs font-semibold text-amber-900">
                                                Convertir prospecto a paciente con expediente
                                            </p>
                                            <div className="grid grid-cols-2 gap-2">
                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Nombre(s)
                                                    </label>
                                                    <input
                                                        name="nombres"
                                                        defaultValue={split.nombres}
                                                        required
                                                        className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                                    />
                                                    {errors.nombres && (
                                                        <p className="mt-0.5 text-xs text-rose-600">
                                                            {errors.nombres}
                                                        </p>
                                                    )}
                                                </div>
                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Apellidos
                                                    </label>
                                                    <input
                                                        name="apellidos"
                                                        defaultValue={split.apellidos}
                                                        className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                                    />
                                                </div>
                                            </div>
                                            <div className="grid grid-cols-2 gap-2">
                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Fecha de nacimiento
                                                    </label>
                                                    <input
                                                        name="fecha_nacimiento"
                                                        type="date"
                                                        required
                                                        className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                                    />
                                                    {errors.fecha_nacimiento && (
                                                        <p className="mt-0.5 text-xs text-rose-600">
                                                            {errors.fecha_nacimiento}
                                                        </p>
                                                    )}
                                                </div>
                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Sexo
                                                    </label>
                                                    <select
                                                        name="sexo"
                                                        defaultValue="I"
                                                        className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                                    >
                                                        <option value="F">Femenino</option>
                                                        <option value="M">Masculino</option>
                                                        <option value="I">Indeterminado / Otro</option>
                                                    </select>
                                                </div>
                                            </div>
                                            <label className="flex items-center gap-2 text-xs text-slate-700">
                                                <input
                                                    type="checkbox"
                                                    name="open_consultation"
                                                    value="true"
                                                    defaultChecked
                                                />
                                                <span>Abrir consulta en Expediente al convertir</span>
                                            </label>
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="w-full rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                            >
                                                {processing ? 'Convirtiendo...' : 'Guardar paciente y vincular'}
                                            </button>
                                        </>
                                    );
                                }}
                            </Form>
                        )}

                        {/* Reschedule form */}
                        {selectedCita.estado !== 'cancelada' && (
                            <Form
                                action={`/agenda/${selectedCita.id}`}
                                method="patch"
                                onSuccess={() => setSelectedCita(null)}
                                className="border-t border-slate-100 pt-3 space-y-2"
                            >
                                {({ processing }) => (
                                    <>
                                        <input type="hidden" name="timezone" value={browserTimezone} />
                                        <p className="text-xs font-semibold text-slate-700">Reprogramar cita</p>
                                        <div className="grid grid-cols-3 gap-2">
                                            <input
                                                name="starts_at"
                                                type="datetime-local"
                                                defaultValue={toLocalDateTimeInput(new Date(selectedCita.inicia_en))}
                                                required
                                                className="col-span-2 rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                                            />
                                            <input
                                                name="duration_min"
                                                type="number"
                                                defaultValue={30}
                                                min={10}
                                                max={240}
                                                className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                                            />
                                        </div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="w-full rounded-lg border border-clinical-300 bg-clinical-50 px-3 py-1.5 text-xs font-semibold text-clinical-700 hover:bg-clinical-100"
                                        >
                                            {processing ? 'Reprogramando...' : 'Guardar nueva fecha'}
                                        </button>
                                    </>
                                )}
                            </Form>
                        )}
                    </div>
                </div>
            )}
        </ClinicalLayout>
    );
}
