import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import {
    ActivityIcon,
    BarChartIcon,
    CalendarIcon,
    FileTextIcon,
    HeartIcon,
    PillIcon,
    PinIcon,
    PrinterIcon,
    RulerIcon,
    ScaleIcon,
    SparklesIcon,
    ThermometerIcon,
} from '../../components/UiIcons';
import PatientClinicalExtras, {
    type ClinicalAttachmentItem,
    type EmergencyContactData,
    type PatientMedicationItem,
    type StorageQuotaData,
} from '../../components/PatientClinicalExtras';
import PatientPrescriptionsCard, { type ElectronicPrescriptionItem } from '../../components/PatientPrescriptionsCard';
import PatientHospitalERTab, {
    type DischargeNoteItem,
    type PatientAdmissionItem,
    type PatientUrgenciaItem,
} from '../../components/PatientHospitalERTab';
import SpecialtyTemplatesCard, {
    formatSpecialtyPayloadEntries,
    type SpecialtyRecordItem,
} from '../../components/SpecialtyTemplatesCard';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { ClinicalNoteRecord } from '../../types/api';

type ChartTab =
    | 'resumen'
    | 'especialidad'
    | 'signos_notas'
    | 'recetas'
    | 'estudios_firmas'
    | 'hospital_urgencias'
    | 'identificacion';

const SPECIALTY_LABELS: Record<string, string> = {
    nutricion: 'Nutrición (NOM-008)',
    odontologia: 'Odontología (NOM-013)',
    medicina_interna: 'Medicina Interna (NOM-015/030)',
    fisioterapia: 'Fisioterapia (NOM-015-SSA3)',
    obstetricia: 'Obstetricia (NOM-007-SSA2-2016)',
    planificacion_familiar: 'Planificación Familiar (NOM-005-SSA-2026)',
    pediatria: 'Pediatría (NOM-031)',
    medicina_estetica: 'Medicina Estética',
    psicologia: 'Psicología / Psiquiatría (NOM-025)',
    tricologia: 'Tricología',
    anestesiologia: 'Anestesiología (NOM-006)',
    oncologia: 'Oncología / Paliativos (NOM-011/041)',
    hemodialisis: 'Hemodiálisis / Nefro. (NOM-003)',
};

type PatientDetail = {
    id: number;
    tenant_id: number;
    nombres: string;
    apellidos: string | null;
    primer_apellido: string | null;
    segundo_apellido: string | null;
    fecha_nacimiento: string | null;
    sexo: string | null;
    tipo_sangre: string | null;
    telefono: string | null;
    email: string | null;
    has_curp: boolean;
    entidad_nacimiento_clave: string | null;
    entidad_residencia_clave: string | null;
    municipio_residencia_cvegeo: string | null;
    localidad_residencia_cvegeo: string | null;
    codigo_postal: string | null;
    nacionalidad_clave: string | null;
    derechohabiencia_clave: string | null;
    religion_clave: string | null;
    lengua_indigena_clave: string | null;
    formacion_academica_clave: string | null;
    habla_lengua_indigena: boolean | null;
    se_considera_indigena: boolean | null;
};

type AntecedentesRecord = {
    id: number;
    paciente_id: number;
    ahf: string | null;
    app: string | null;
    apnp: string | null;
    ago: string | null;
    alergias: string | null;
};

type EncuentroRecord = {
    id: number;
    tipo: string;
    estado: string;
    iniciado_en: string;
    agenda_cita_id?: number | null;
};

type ConsentimientoRecord = {
    id: number;
    tipo: string;
    contenido: string;
    estado: string;
    firma_hash: string | null;
};

type SignosVitalesRecord = {
    id: number;
    peso: number | null;
    talla: number | null;
    temperatura: number | null;
    tension_arterial: string | null;
    frecuencia_cardiaca: number | null;
    frecuencia_respiratoria: number | null;
    spo2: number | null;
    imc: number | null;
    created_at: string;
};

function calcAge(dob: string | null): string | null {
    if (!dob) return null;
    const d = new Date(dob);
    if (Number.isNaN(d.getTime())) return null;
    const today = new Date();
    let age = today.getFullYear() - d.getFullYear();
    const m = today.getMonth() - d.getMonth();
    if (m < 0 || (m === 0 && today.getDate() < d.getDate())) age--;
    return age >= 0 ? `${age} años` : null;
}

function imcBadgeMeta(imc: number | null | undefined): { label: string; cls: string } | null {
    if (imc == null || !Number.isFinite(imc) || imc <= 0) return null;
    if (imc < 18.5) return { label: 'Bajo peso', cls: 'bg-amber-100 text-amber-800' };
    if (imc < 25) return { label: 'Normal', cls: 'bg-emerald-100 text-emerald-800' };
    if (imc < 30) return { label: 'Sobrepeso', cls: 'bg-amber-100 text-amber-800' };
    return { label: 'Obesidad', cls: 'bg-rose-100 text-rose-800' };
}

function formatDayMonth(iso: string | null | undefined): { day: string; mon: string } {
    if (!iso) return { day: '--', mon: '---' };
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return { day: '--', mon: '---' };
    return {
        day: String(d.getDate()).padStart(2, '0'),
        mon: d.toLocaleDateString('es-MX', { month: 'short' }).replace('.', '').toUpperCase(),
    };
}

export default function PatientShow({
    patient,
    antecedentes = null,
    encuentros = [],
    notes = [],
    consentimientos = [],
    signos = [],
    emergency_contact,
    medications = [],
    attachments = [],
    prescriptions = [],
    specialty_records = [],
    hospital_admissions = [],
    urgencias_episodes = [],
    discharge_notes = [],
    default_specialty = 'nutricion',
    storage_used_bytes = 0,
    storage_quota,
    dgis_entidades = [],
    dgis_derechohabiencias = [],
}: {
    patient: PatientDetail;
    antecedentes?: AntecedentesRecord | null;
    encuentros?: EncuentroRecord[] | null;
    notes?: ClinicalNoteRecord[] | null;
    consentimientos?: ConsentimientoRecord[] | null;
    signos?: SignosVitalesRecord[] | null;
    emergency_contact?: EmergencyContactData;
    medications?: PatientMedicationItem[] | null;
    attachments?: ClinicalAttachmentItem[] | null;
    prescriptions?: ElectronicPrescriptionItem[] | null;
    specialty_records?: SpecialtyRecordItem[] | null;
    hospital_admissions?: PatientAdmissionItem[] | null;
    urgencias_episodes?: PatientUrgenciaItem[] | null;
    discharge_notes?: DischargeNoteItem[] | null;
    default_specialty?: string;
    storage_used_bytes?: number;
    storage_quota?: StorageQuotaData;
    dgis_entidades?: { clave: string; nombre: string }[] | null;
    dgis_derechohabiencias?: { clave: string; nombre: string }[] | null;
}) {
    const safeEntidades = dgis_entidades ?? [];
    const safeDerechohabiencias = dgis_derechohabiencias ?? [];
    const fullName = [patient.nombres, patient.apellidos].filter(Boolean).join(' ');
    const safeEncuentros = encuentros ?? [];
    const safeNotes = notes ?? [];
    const safeConsentimientos = consentimientos ?? [];
    const safeSignos = signos ?? [];
    const safeMeds = medications ?? [];
    const safeAttachments = attachments ?? [];
    const safePrescriptions = prescriptions ?? [];
    const safeSpecialtyRecords = specialty_records ?? [];
    const safeAdmissions = hospital_admissions ?? [];
    const safeUrgencias = urgencias_episodes ?? [];
    const safeDischargeNotes = discharge_notes ?? [];

    const [activeTab, setActiveTab] = useState<ChartTab>('resumen');
    const [vitalPeso, setVitalPeso] = useState('');
    const [vitalTalla, setVitalTalla] = useState('');
    const [consultsHovered, setConsultsHovered] = useState(false);
    const [consultsPinned, setConsultsPinned] = useState<boolean>(() => {
        if (typeof window === 'undefined') return false;
        try {
            return window.localStorage.getItem('omnia_patient_consults_pinned') === '1';
        } catch {
            return false;
        }
    });
    const toggleConsultsPinned = () => {
        setConsultsPinned((prev) => {
            const next = !prev;
            try {
                window.localStorage.setItem('omnia_patient_consults_pinned', next ? '1' : '0');
            } catch {
                // ignore storage errors
            }
            return next;
        });
    };
    const isConsultsExpanded = consultsPinned || consultsHovered;

    const liveImc = (() => {
        const w = parseFloat(vitalPeso);
        const h = parseFloat(vitalTalla);
        if (!w || !h || h <= 0) return null;
        const meters = h > 3 ? h / 100 : h;
        return w / (meters * meters);
    })();
    const liveImcBadge = imcBadgeMeta(liveImc);
    const latestImcBadge = imcBadgeMeta(safeSignos[0]?.imc);
    const openLinkedEncounter = safeEncuentros.find(
        (e) => e.agenda_cita_id != null && e.agenda_cita_id > 0 && e.estado === 'borrador',
    );
    const openLinkedCitaId = openLinkedEncounter?.agenda_cita_id ?? null;
    const ageLabel = calcAge(patient.fecha_nacimiento);
    const patientInitials =
        fullName
            .trim()
            .split(/\s+/)
            .slice(0, 2)
            .map((w) => w[0]?.toUpperCase() ?? '')
            .join('') || 'P';

    const activeMeds = safeMeds.filter((m) => m.activo);
    const latestSignos = safeSignos[0] ?? null;
    const latestSpecialty = safeSpecialtyRecords[0] ?? null;
    const latestSpecialtyEntries = latestSpecialty
        ? formatSpecialtyPayloadEntries(latestSpecialty.payload_json)
        : [];
    const hasAlergias = Boolean(antecedentes?.alergias && antecedentes.alergias.trim() !== '');
    const defaultSpecialtyLabel = SPECIALTY_LABELS[default_specialty] ?? default_specialty;

    const tabs: { key: ChartTab; label: string; badge?: number }[] = [
        { key: 'resumen', label: 'Resumen y Próxima Cita' },
        { key: 'especialidad', label: 'Especialidad (Plantillas NOM)', badge: safeSpecialtyRecords.length },
        { key: 'signos_notas', label: 'Signos, Encuentros y Notas', badge: safeNotes.length + safeSignos.length },
        { key: 'recetas', label: 'Recetas QR', badge: safePrescriptions.length },
        {
            key: 'estudios_firmas',
            label: 'Fotos, Estudios y Consentimientos',
            badge: safeAttachments.length + safeConsentimientos.length,
        },
        {
            key: 'hospital_urgencias',
            label: 'Hospitalización y Urgencias',
            badge: safeAdmissions.length + safeUrgencias.length + safeDischargeNotes.length,
        },
        { key: 'identificacion', label: 'Identificación y Antecedentes' },
    ];

    return (
        <ClinicalLayout title={`Expediente · ${fullName}`}>
            {/* Semantic breadcrumb navigation */}
            <nav
                aria-label="Ruta de navegación"
                className={`mb-2.5 flex items-center gap-1.5 text-xs text-slate-500 transition-[margin] duration-200 ${
                    consultsPinned ? 'lg:mr-[300px]' : 'lg:mr-12'
                }`}
            >
                <Link href="/expediente" className="font-medium text-clinical-700 hover:underline">
                    Expediente Clínico
                </Link>
                <span aria-hidden="true" className="text-slate-400">
                    /
                </span>
                <span className="truncate font-semibold text-slate-700">
                    #{patient.id} · {fullName}
                </span>
            </nav>

            {/* Top patient header with quick actions right beside patient name */}
            <div
                className={`mb-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-xs transition-[margin] duration-200 ${
                    consultsPinned ? 'lg:mr-[300px]' : 'lg:mr-12'
                }`}
            >
                <div className="flex min-w-0 items-center gap-3">
                    <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-clinical-600 to-sky-600 text-sm font-bold text-white shadow-xs">
                        {patientInitials}
                    </div>
                    <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                            <h2 className="truncate text-base font-bold text-slate-900">
                                #{patient.id} · {fullName}
                            </h2>
                            <span className="rounded-full border border-teal-200 bg-teal-50 px-2 py-0.5 text-xs font-bold text-teal-800">
                                NOM-004
                            </span>
                            {hasAlergias && (
                                <span className="rounded-full border border-rose-200 bg-rose-50 px-2 py-0.5 text-xs font-bold text-rose-700">
                                    Alergias: {antecedentes?.alergias}
                                </span>
                            )}
                        </div>
                        <p className="mt-0.5 text-xs text-slate-500">
                            {ageLabel ?? 'Edad s/d'} · Sexo: {patient.sexo ?? 'O'} · Tel: {patient.telefono ?? 'N/A'} ·{' '}
                            Plantilla: <strong className="text-slate-700">{defaultSpecialtyLabel}</strong>
                        </p>
                    </div>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {openLinkedCitaId && (
                        <Form action={`/expediente/citas/${openLinkedCitaId}/finalizar`} method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex h-9 items-center justify-center rounded-xl bg-indigo-600 px-3.5 text-xs font-bold text-white shadow-xs transition hover:bg-indigo-700 disabled:opacity-60"
                                >
                                    {processing ? 'Finalizando...' : 'Finalizar consulta'}
                                </button>
                            )}
                        </Form>
                    )}
                    <button
                        type="button"
                        onClick={() => setActiveTab('signos_notas')}
                        className="inline-flex h-9 items-center justify-center rounded-xl bg-gradient-to-r from-clinical-600 to-teal-700 px-3.5 text-xs font-bold text-white shadow-xs transition hover:brightness-105"
                    >
                        + Nueva Consulta
                    </button>
                    <Link
                        href="/agenda"
                        className="inline-flex h-9 items-center justify-center gap-1.5 rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs font-semibold text-slate-700 transition hover:border-clinical-300 hover:bg-clinical-50 hover:text-clinical-800"
                    >
                        <CalendarIcon className="h-3.5 w-3.5" />
                        <span>Agenda</span>
                    </Link>
                    <button
                        type="button"
                        onClick={() => setActiveTab('recetas')}
                        className="inline-flex h-9 items-center justify-center gap-1.5 rounded-xl border border-indigo-200 bg-indigo-50 px-3 text-xs font-semibold text-indigo-700 transition hover:bg-indigo-100"
                    >
                        <span>℞</span>
                        <span>Recetas QR</span>
                    </button>
                    <Link
                        href={`/consentimientos?paciente_id=${patient.id}`}
                        title="Cartas NOM-004"
                        aria-label="Cartas NOM-004"
                        className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-slate-200 bg-white text-sm transition hover:bg-slate-50"
                    >
                        <FileTextIcon className="h-4 w-4 text-slate-600" />
                    </Link>
                    <a
                        href={`/expediente/pacientes/${patient.id}/imprimir`}
                        target="_blank"
                        rel="noreferrer"
                        title="Imprimir resumen"
                        aria-label="Imprimir resumen"
                        className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-slate-200 bg-white text-sm transition hover:bg-slate-50"
                    >
                        <PrinterIcon className="h-4 w-4 text-slate-600" />
                    </a>
                    <Link
                        href="/consultas"
                        title="Volver a Consultas del Día"
                        aria-label="Volver a Consultas del Día"
                        className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-slate-200 bg-white text-sm font-bold text-slate-600 transition hover:bg-slate-50"
                    >
                        ←
                    </Link>
                </div>
            </div>

            <div
                className={`grid gap-5 transition-[margin] duration-200 lg:grid-cols-[260px_minmax(0,1fr)] lg:items-start ${
                    consultsPinned ? 'lg:mr-[300px]' : 'lg:mr-12'
                }`}
            >
                {/* ==================== COLUMNA IZQUIERDA: FICHA + SIGNOS VITALES ==================== */}
                <aside className="space-y-4 lg:sticky lg:top-4 lg:max-h-[calc(100dvh-2rem)] lg:overflow-y-auto">
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <div className="flex items-center gap-3">
                            <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-clinical-600 to-sky-600 text-lg font-bold text-white shadow-xs">
                                {patientInitials}
                            </div>
                            <div className="min-w-0">
                                <h2 className="truncate text-base font-bold text-slate-900">{fullName}</h2>
                                <p className="text-xs text-slate-500">
                                    #{patient.id} · {ageLabel ?? 'Edad s/d'} · Sexo: {patient.sexo ?? 'O'}
                                </p>
                                <p className="text-xs text-slate-400">
                                    Tel: {patient.telefono ?? 'N/A'} · CURP: {patient.has_curp ? 'Cifrada' : 'Pendiente'}
                                </p>
                            </div>
                        </div>

                        {patient.tipo_sangre && (
                            <div className="mt-2.5">
                                <span className="rounded-full bg-rose-50 px-2.5 py-0.5 text-xs font-bold text-rose-700">
                                    Grupo {patient.tipo_sangre}
                                </span>
                            </div>
                        )}

                        <div className="mt-3 flex flex-wrap items-center gap-x-2.5 gap-y-1 border-t border-slate-100 pt-2.5 text-xs font-semibold text-clinical-700">
                            <button
                                type="button"
                                onClick={() => setActiveTab('identificacion')}
                                className="hover:underline"
                            >
                                Demografía
                            </button>
                            <span className="text-slate-300">·</span>
                            <Link href={`/consentimientos?paciente_id=${patient.id}`} className="hover:underline">
                                Cartas NOM-004
                            </Link>
                            <span className="text-slate-300">·</span>
                            <a
                                href={`/expediente/pacientes/${patient.id}/imprimir`}
                                target="_blank"
                                rel="noreferrer"
                                className="hover:underline"
                            >
                                Imprimir
                            </a>
                        </div>

                        <div
                            className={`mt-3 rounded-xl border px-3 py-2 text-xs ${
                                hasAlergias
                                    ? 'border-rose-200 bg-rose-50 text-rose-900'
                                    : 'border-emerald-200 bg-emerald-50/70 text-emerald-900'
                            }`}
                        >
                            <div className="text-xs font-bold tracking-wide uppercase opacity-80">
                                Alergias (NOM-004)
                            </div>
                            <div className="mt-0.5 font-semibold">
                                {hasAlergias ? antecedentes?.alergias : 'Sin alergias registradas'}
                            </div>
                        </div>

                        <button
                            type="button"
                            onClick={() => setActiveTab('identificacion')}
                            className="mt-2.5 w-full rounded-xl border border-amber-200 bg-amber-50/80 px-3 py-2 text-left text-xs text-amber-950 transition hover:border-amber-400"
                        >
                            <div className="text-xs font-bold tracking-wide text-amber-800 uppercase">
                                Contacto de emergencia
                            </div>
                            <div className="mt-0.5 truncate font-medium">
                                {emergency_contact?.contacto_emergencia_nombre
                                    ? `${emergency_contact.contacto_emergencia_nombre}${emergency_contact.contacto_emergencia_parentesco ? ` (${emergency_contact.contacto_emergencia_parentesco})` : ''} · ${emergency_contact.contacto_emergencia_telefono ?? 'sin tel'}`
                                    : 'Pendiente de captura (clic para llenar)'}
                            </div>
                        </button>
                    </div>

                    {/* Panel lateral vertical de Signos Vitales */}
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <div className="flex items-center justify-between">
                            <span className="text-xs font-bold tracking-wide text-slate-500 uppercase">
                                Signos Vitales
                            </span>
                            <button
                                type="button"
                                onClick={() => setActiveTab('signos_notas')}
                                className="text-xs font-semibold text-clinical-700 hover:underline"
                            >
                                + Registrar
                            </button>
                        </div>
                        <div className="mt-2.5 divide-y divide-slate-100 text-xs">
                            {[
                                {
                                    icon: <HeartIcon className="h-3.5 w-3.5 text-rose-600" />,
                                    bg: 'bg-rose-50',
                                    label: 'PRESIÓN',
                                    val: latestSignos?.tension_arterial ?? '—',
                                    unit: latestSignos?.tension_arterial ? 'mmHg' : '',
                                },
                                {
                                    icon: <ScaleIcon className="h-3.5 w-3.5 text-sky-600" />,
                                    bg: 'bg-sky-50',
                                    label: 'PESO',
                                    val: latestSignos?.peso != null ? String(latestSignos.peso) : '—',
                                    unit: latestSignos?.peso != null ? 'kg' : '',
                                },
                                {
                                    icon: <RulerIcon className="h-3.5 w-3.5 text-violet-600" />,
                                    bg: 'bg-violet-50',
                                    label: 'TALLA',
                                    val: latestSignos?.talla != null ? String(latestSignos.talla) : '—',
                                    unit: latestSignos?.talla != null ? 'm' : '',
                                },
                                {
                                    icon: <ThermometerIcon className="h-3.5 w-3.5 text-teal-600" />,
                                    bg: 'bg-teal-50',
                                    label: 'TEMP.',
                                    val: latestSignos?.temperatura != null ? String(latestSignos.temperatura) : '—',
                                    unit: latestSignos?.temperatura != null ? '°C' : '',
                                },
                                {
                                    icon: <ActivityIcon className="h-3.5 w-3.5 text-indigo-600" />,
                                    bg: 'bg-indigo-50',
                                    label: 'SpO₂ / FC',
                                    val:
                                        latestSignos?.spo2 != null || latestSignos?.frecuencia_cardiaca != null
                                            ? `${latestSignos?.spo2 ?? '—'}% · ${latestSignos?.frecuencia_cardiaca ?? '—'}`
                                            : '—',
                                    unit: '',
                                },
                            ].map((v) => (
                                <div key={v.label} className="flex items-center justify-between py-2">
                                    <span className="flex items-center gap-2 text-xs font-semibold text-slate-600">
                                        <span
                                            className={`inline-flex h-6 w-6 items-center justify-center rounded-md text-xs ${v.bg}`}
                                        >
                                            {v.icon}
                                        </span>
                                        {v.label}
                                    </span>
                                    <span className="font-bold text-slate-900">
                                        {v.val}{' '}
                                        {v.unit && (
                                            <span className="text-xs font-normal text-slate-400">{v.unit}</span>
                                        )}
                                    </span>
                                </div>
                            ))}
                            <div className="flex items-center justify-between py-2">
                                <span className="flex items-center gap-2 text-xs font-semibold text-slate-600">
                                    <span className="inline-flex h-6 w-6 items-center justify-center rounded-md bg-emerald-50 text-xs">
                                        <BarChartIcon className="h-3.5 w-3.5 text-emerald-600" />
                                    </span>
                                    IMC
                                </span>
                                <span className="flex items-center gap-1.5 font-bold text-slate-900">
                                    {latestSignos?.imc != null ? latestSignos.imc.toFixed(1) : '—'}
                                    {latestImcBadge && (
                                        <span
                                            className={`rounded-full px-1.5 py-0.5 text-xs font-bold ${latestImcBadge.cls}`}
                                        >
                                            {latestImcBadge.label}
                                        </span>
                                    )}
                                </span>
                            </div>
                        </div>
                    </div>
                </aside>

                {/* ==================== COLUMNA CENTRAL: RESUMEN + PESTAÑAS + CONTENIDO ==================== */}
                <div className="min-w-0 space-y-4">
                    {/* Tarjeta de Resumen Clínico */}
                    <div className="rounded-2xl border border-teal-200 bg-gradient-to-br from-teal-50/70 via-white to-sky-50/60 p-4 shadow-xs">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <span className="inline-flex items-center gap-1.5 rounded-full bg-clinical-600 px-2.5 py-0.5 text-xs font-bold text-white">
                                <SparklesIcon className="h-3.5 w-3.5" />
                                <span>Resumen Clínico</span>
                            </span>
                            <span className="rounded-full border border-sky-200 bg-white/90 px-2.5 py-0.5 text-xs font-semibold text-sky-700">
                                Plantilla sugerida: {defaultSpecialtyLabel}
                            </span>
                        </div>
                        <p className="mt-2.5 text-xs leading-relaxed text-slate-700">
                            <strong>{fullName}</strong> cuenta con{' '}
                            <strong>{safeEncuentros.length}</strong> encuentro(s),{' '}
                            <strong>{safeNotes.length}</strong> nota(s) clínica(s) y{' '}
                            <strong>{safePrescriptions.length}</strong> receta(s) QR.
                            {latestSpecialty
                                ? ` Última evaluación: ${SPECIALTY_LABELS[latestSpecialty.specialty_key] ?? latestSpecialty.specialty_key}${latestSpecialty.diagnostico_cie10 ? ` (CIE-10: ${latestSpecialty.diagnostico_cie10})` : ''}.`
                                : ' Aún sin evaluaciones de especialidad registradas.'}{' '}
                            {activeMeds.length > 0
                                ? `Medicamentos activos: ${activeMeds.map((m) => m.nombre).join(', ')}.`
                                : 'Sin medicamentos crónicos activos.'}
                        </p>
                    </div>

                    {/* Navegación por pestañas clínicas NOM-004 */}
                    <div className="flex flex-nowrap gap-1.5 overflow-x-auto pb-1 sm:flex-wrap">
                        {tabs.map((tab) => {
                            const isActive = activeTab === tab.key;
                            return (
                                <button
                                    key={tab.key}
                                    type="button"
                                    onClick={() => setActiveTab(tab.key)}
                                    className={`inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-xl px-3 py-2 text-xs font-semibold transition sm:py-1.5 ${
                                        isActive
                                            ? 'bg-slate-900 text-white shadow-xs'
                                            : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                                    }`}
                                >
                                    <span>{tab.label}</span>
                                    {tab.badge !== undefined && (
                                        <span
                                            className={`rounded-full px-1.5 py-0.5 text-xs ${
                                                isActive ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'
                                            }`}
                                        >
                                            {tab.badge}
                                        </span>
                                    )}
                                </button>
                            );
                        })}
                    </div>

                {/* ==================== TAB 1: RESUMEN Y PRÓXIMA CITA ==================== */}
                <div className={activeTab === 'resumen' ? 'space-y-5' : 'hidden'}>
                    <div className="grid gap-5 xl:grid-cols-2 2xl:grid-cols-1">
                        {/* Última evaluación de especialidad */}
                        <section className="rounded-2xl border border-slate-200 bg-white p-5">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <h3 className="text-base font-semibold text-slate-900">
                                        Última evaluación de especialidad
                                    </h3>
                                    <p className="text-xs text-slate-500">
                                        Hallazgos clave para dar continuidad en la cita de hoy
                                    </p>
                                </div>
                                    <button
                                        type="button"
                                        onClick={() => setActiveTab('especialidad')}
                                        className="rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                    >
                                        Nueva evaluación NOM
                                    </button>
                                </div>

                                {latestSpecialty ? (
                                    <div className="mt-4 space-y-3">
                                        <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                                            <span className="font-semibold text-slate-900">
                                                {SPECIALTY_LABELS[latestSpecialty.specialty_key] ??
                                                    latestSpecialty.specialty_key}
                                            </span>
                                            <span className="rounded-full bg-sky-50 px-2 py-0.5 font-mono text-xs text-sky-700">
                                                {latestSpecialty.norma_ref}
                                            </span>
                                        </div>
                                        {latestSpecialty.diagnostico_cie10 && (
                                            <div className="text-xs text-slate-700">
                                                <span className="font-semibold">Diagnóstico CIE-10:</span>{' '}
                                                <span className="rounded bg-amber-50 px-1.5 py-0.5 font-mono text-amber-800">
                                                    {latestSpecialty.diagnostico_cie10}
                                                </span>
                                            </div>
                                        )}
                                        {latestSpecialty.summary && (
                                            <p className="rounded-lg bg-slate-50 p-3 text-xs text-slate-700">
                                                {latestSpecialty.summary}
                                            </p>
                                        )}
                                        {latestSpecialtyEntries.length > 0 && (
                                            <div className="flex flex-wrap gap-1.5">
                                                {latestSpecialtyEntries.map((entry) => (
                                                    <span
                                                        key={entry.label}
                                                        className="rounded-md border border-slate-200 bg-slate-50 px-2 py-1 text-xs text-slate-700"
                                                    >
                                                        <strong className="font-semibold text-slate-900">
                                                            {entry.label}:
                                                        </strong>{' '}
                                                        {entry.value}
                                                    </span>
                                                ))}
                                            </div>
                                        )}
                                        <div className="text-xs text-slate-400">
                                            Registrado: {latestSpecialty.created_at} · Total de evaluaciones:{' '}
                                            {safeSpecialtyRecords.length}
                                        </div>
                                    </div>
                                ) : (
                                    <p className="mt-4 text-xs text-slate-500">
                                        Aún no hay evaluaciones de especialidad registradas para este paciente. Usa{' '}
                                        <strong>Nueva evaluación NOM</strong> para abrir la plantilla preseleccionada (
                                        {defaultSpecialtyLabel}).
                                    </p>
                                )}
                            </section>

                            {/* Últimos signos vitales y antecedentes clave */}
                            <section className="rounded-2xl border border-slate-200 bg-white p-5">
                                <div className="flex items-center justify-between gap-2">
                                    <h3 className="text-base font-semibold text-slate-900">
                                        Últimos signos vitales y evolución
                                    </h3>
                                    <button
                                        type="button"
                                        onClick={() => setActiveTab('signos_notas')}
                                        className="text-xs font-semibold text-clinical-700 hover:underline"
                                    >
                                        Capturar signos →
                                    </button>
                                </div>
                                {latestSignos ? (
                                    <div className="mt-4 grid grid-cols-2 gap-2.5 sm:grid-cols-3">
                                        {[
                                            { label: 'Tensión Arterial', val: latestSignos.tension_arterial ?? '—' },
                                            {
                                                label: 'Frec. Cardíaca',
                                                val: latestSignos.frecuencia_cardiaca
                                                    ? `${latestSignos.frecuencia_cardiaca} lpm`
                                                    : '—',
                                            },
                                            {
                                                label: 'Temperatura',
                                                val: latestSignos.temperatura ? `${latestSignos.temperatura} °C` : '—',
                                            },
                                            {
                                                label: 'Peso',
                                                val: latestSignos.peso ? `${latestSignos.peso} kg` : '—',
                                            },
                                            {
                                                label: 'Talla',
                                                val: latestSignos.talla ? `${latestSignos.talla} m` : '—',
                                            },
                                            {
                                                label: 'Frec. Respiratoria',
                                                val: latestSignos.frecuencia_respiratoria
                                                    ? `${latestSignos.frecuencia_respiratoria} rpm`
                                                    : '—',
                                            },
                                        ].map((item) => (
                                            <div
                                                key={item.label}
                                                className="rounded-xl border border-slate-100 bg-slate-50/80 p-2.5"
                                            >
                                                <div className="text-xs font-medium text-slate-500 uppercase">
                                                    {item.label}
                                                </div>
                                                <div className="mt-0.5 text-sm font-semibold text-slate-900">
                                                    {item.val}
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <p className="mt-4 text-xs text-slate-500">Sin signos vitales registrados.</p>
                                )}

                                <div className="mt-5 border-t border-slate-100 pt-4">
                                    <div className="flex items-center justify-between">
                                        <h4 className="text-xs font-semibold tracking-wide text-slate-600 uppercase">
                                            Últimas notas clínicas ({safeNotes.length})
                                        </h4>
                                        <button
                                            type="button"
                                            onClick={() => setActiveTab('recetas')}
                                            className="text-xs font-semibold text-clinical-700 hover:underline"
                                        >
                                            Recetas QR ({safePrescriptions.length}) →
                                        </button>
                                    </div>
                                    <div className="mt-2.5 space-y-2 text-xs">
                                        {safeNotes.slice(0, 3).length === 0 ? (
                                            <p className="text-slate-400">Sin notas clínicas registradas.</p>
                                        ) : (
                                            safeNotes.slice(0, 3).map((n) => (
                                                <div
                                                    key={n.id}
                                                    className="flex items-center justify-between rounded-lg border border-slate-100 px-3 py-2"
                                                >
                                                    <span>
                                                        {n.tipo_nota} (v{n.version}) · {n.estado}
                                                    </span>
                                                    <a
                                                        href={`/expediente/notas/${n.id}/imprimir`}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                        className="font-semibold text-clinical-700 hover:underline"
                                                    >
                                                        Imprimir
                                                    </a>
                                                </div>
                                            ))
                                        )}
                                    </div>
                                </div>
                            </section>
                        </div>
                    </div>

                {/* ==================== TAB 2: ESPECIALIDAD (PLANTILLAS NOM) ==================== */}
                <div className={activeTab === 'especialidad' ? '' : 'hidden'}>
                    <SpecialtyTemplatesCard
                        patientId={patient.id}
                        defaultSpecialty={default_specialty}
                        records={safeSpecialtyRecords}
                    />
                </div>

                {/* ==================== TAB 3: SIGNOS, ENCUENTROS Y NOTAS ==================== */}
                <div className={activeTab === 'signos_notas' ? 'space-y-6' : 'hidden'}>
                        <section className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div className="flex items-center gap-3">
                                    <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-50 text-clinical-700">
                                        <HeartIcon className="h-4 w-4" />
                                    </div>
                                    <div>
                                        <h3 className="text-base font-semibold text-slate-900">
                                            Signos vitales ({safeSignos.length})
                                        </h3>
                                        <p className="text-xs text-slate-500">
                                            Presión arterial, temperatura, FC, FR, SpO₂, peso, talla e IMC automático
                                        </p>
                                    </div>
                                </div>
                                {liveImc != null && liveImcBadge && (
                                    <span className={`rounded-full px-3 py-1 text-xs font-bold ${liveImcBadge.cls}`}>
                                        IMC: {liveImc.toFixed(2)} · {liveImcBadge.label}
                                    </span>
                                )}
                            </div>
                            <Form
                                action={`/expediente/pacientes/${patient.id}/signos-vitales`}
                                method="post"
                                className="mt-4 grid gap-3 sm:grid-cols-4"
                            >
                                {({ processing }) => (
                                    <>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-500">
                                                Presión Arterial
                                            </label>
                                            <input
                                                name="tension_arterial"
                                                placeholder="120/80"
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-900 focus:border-clinical-500 focus:bg-white"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-500">
                                                Temperatura (°C)
                                            </label>
                                            <input
                                                name="temperatura"
                                                type="number"
                                                step="0.1"
                                                placeholder="36.6"
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-900 focus:border-clinical-500 focus:bg-white"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-500">
                                                FC (lpm)
                                            </label>
                                            <input
                                                name="frecuencia_cardiaca"
                                                type="number"
                                                placeholder="72"
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-900 focus:border-clinical-500 focus:bg-white"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-500">
                                                FR (rpm)
                                            </label>
                                            <input
                                                name="frecuencia_respiratoria"
                                                type="number"
                                                placeholder="18"
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-900 focus:border-clinical-500 focus:bg-white"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-500">
                                                SpO₂ (%)
                                            </label>
                                            <input
                                                name="spo2"
                                                type="number"
                                                min={50}
                                                max={100}
                                                placeholder="98"
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-900 focus:border-clinical-500 focus:bg-white"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-500">
                                                Peso (kg)
                                            </label>
                                            <input
                                                name="peso"
                                                type="number"
                                                step="0.1"
                                                value={vitalPeso}
                                                onChange={(e) => setVitalPeso(e.target.value)}
                                                placeholder="76.0"
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-900 focus:border-clinical-500 focus:bg-white"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-500">
                                                Talla (m)
                                            </label>
                                            <input
                                                name="talla"
                                                type="number"
                                                step="0.01"
                                                value={vitalTalla}
                                                onChange={(e) => setVitalTalla(e.target.value)}
                                                placeholder="1.75"
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-900 focus:border-clinical-500 focus:bg-white"
                                            />
                                        </div>
                                        <div className="flex items-end">
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="w-full rounded-xl bg-clinical-600 px-4 py-2.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                            >
                                                Registrar signos
                                            </button>
                                        </div>
                                    </>
                                )}
                            </Form>
                            <div className="mt-4 space-y-2 text-xs">
                                {safeSignos.map((s) => (
                                    <div key={s.id} className="rounded-lg border border-slate-100 p-2.5">
                                        TA: {s.tension_arterial ?? '-'} · FC: {s.frecuencia_cardiaca ?? '-'} · Temp:{' '}
                                        {s.temperatura ?? '-'}°C · Peso: {s.peso ?? '-'} kg · SpO2:{' '}
                                        {s.spo2 != null ? `${s.spo2}%` : '-'} · IMC:{' '}
                                        {s.imc != null ? s.imc.toFixed(1) : '-'}
                                    </div>
                                ))}
                            </div>
                        </section>

                        <div className="grid gap-6 lg:grid-cols-2">
                            <section className="rounded-2xl border border-slate-200 bg-white p-6">
                                <h3 className="text-base font-semibold text-slate-900">
                                    Encuentros clínicos ({safeEncuentros.length})
                                </h3>
                                <div className="mt-3 space-y-2 text-xs">
                                    {safeEncuentros.length === 0 ? (
                                        <p className="text-slate-400">Sin encuentros registrados.</p>
                                    ) : (
                                        safeEncuentros.map((e) => (
                                            <div key={e.id} className="rounded-lg border border-slate-100 p-2.5">
                                                #{e.id} · {e.tipo} ({e.estado}) · {e.iniciado_en}
                                            </div>
                                        ))
                                    )}
                                </div>
                            </section>

                            <section className="rounded-2xl border border-slate-200 bg-white p-6">
                                <h3 className="text-base font-semibold text-slate-900">
                                    Notas del paciente ({safeNotes.length})
                                </h3>
                                <div className="mt-3 space-y-2 text-xs">
                                    {safeNotes.length === 0 ? (
                                        <p className="text-slate-400">Sin notas registradas.</p>
                                    ) : (
                                        safeNotes.map((n) => (
                                            <div
                                                key={n.id}
                                                className="flex items-center justify-between rounded-lg border border-slate-100 p-2.5"
                                            >
                                                <span>
                                                    {n.tipo_nota} (v{n.version}) · {n.estado}
                                                </span>
                                                <a
                                                    href={`/expediente/notas/${n.id}/imprimir`}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="font-semibold text-clinical-700 hover:underline"
                                                >
                                                    Imprimir
                                                </a>
                                            </div>
                                        ))
                                    )}
                                </div>
                            </section>
                        </div>
                    </div>

                {/* ==================== TAB 4: RECETAS QR ==================== */}
                <div className={activeTab === 'recetas' ? '' : 'hidden'}>
                    <PatientPrescriptionsCard
                        patientId={patient.id}
                        patientPhone={patient.telefono}
                        prescriptions={safePrescriptions}
                    />
                </div>

                {/* ==================== TAB 5: FOTOS, ESTUDIOS Y CONSENTIMIENTOS ==================== */}
                <div className={activeTab === 'estudios_firmas' ? 'space-y-6' : 'hidden'}>
                        <section className="rounded-2xl border border-slate-200 bg-white p-6">
                            <h3 className="text-base font-semibold text-slate-900">
                                Consentimientos informados ({safeConsentimientos.length})
                            </h3>
                            <Form
                                action={`/expediente/pacientes/${patient.id}/consentimientos`}
                                method="post"
                                className="mt-4 space-y-3"
                            >
                                {({ processing }) => (
                                    <>
                                        <input
                                            name="tipo"
                                            required
                                            defaultValue="consentimiento_informado"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <textarea
                                            name="contenido"
                                            required
                                            rows={2}
                                            placeholder="Texto del consentimiento informado..."
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <label className="flex items-center gap-2 text-xs text-slate-600">
                                            <input type="checkbox" name="firmar" value="1" defaultChecked />
                                            Firmar inmediatamente con sello SHA-256
                                        </label>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                        >
                                            Registrar consentimiento
                                        </button>
                                    </>
                                )}
                            </Form>
                            <div className="mt-4 space-y-2 text-xs">
                                {safeConsentimientos.map((c) => (
                                    <div key={c.id} className="rounded-lg border border-slate-100 p-2.5">
                                        <span className="font-semibold">{c.tipo}</span> ({c.estado})
                                    </div>
                                ))}
                            </div>
                        </section>

                        <PatientClinicalExtras
                            patientId={patient.id}
                            patientName={fullName}
                            emergencyContact={emergency_contact}
                            medications={safeMeds}
                            attachments={safeAttachments}
                            consentimientos={safeConsentimientos}
                            storageUsedBytes={storage_used_bytes}
                            storageQuota={storage_quota}
                        />
                    </div>

                {/* ==================== TAB 7: HOSPITALIZACIÓN, URGENCIAS Y EGRESO (NOM-004 8.9) ==================== */}
                <div className={activeTab === 'hospital_urgencias' ? '' : 'hidden'}>
                    <PatientHospitalERTab
                        patientId={patient.id}
                        admissions={safeAdmissions}
                        urgencias={safeUrgencias}
                        dischargeNotes={safeDischargeNotes}
                    />
                </div>

                {/* ==================== TAB 6: IDENTIFICACIÓN Y ANTECEDENTES ==================== */}
                <div className={activeTab === 'identificacion' ? 'grid gap-6 lg:grid-cols-2' : 'hidden'}>
                        <section className="rounded-2xl border border-slate-200 bg-white p-6">
                            <h3 className="text-base font-semibold text-slate-900">Antecedentes clínicos (NOM-004)</h3>
                            <Form
                                action={`/expediente/pacientes/${patient.id}/antecedentes`}
                                method="put"
                                className="mt-4 space-y-3"
                            >
                                {({ processing }) => (
                                    <>
                                        <textarea
                                            name="ahf"
                                            rows={2}
                                            defaultValue={antecedentes?.ahf ?? ''}
                                            placeholder="AHF (Heredofamiliares)"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <textarea
                                            name="app"
                                            rows={2}
                                            defaultValue={antecedentes?.app ?? ''}
                                            placeholder="APP (Personales patológicos)"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <textarea
                                            name="apnp"
                                            rows={2}
                                            defaultValue={antecedentes?.apnp ?? ''}
                                            placeholder="APNP (Personales no patológicos)"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="alergias"
                                            defaultValue={antecedentes?.alergias ?? ''}
                                            placeholder="Alergias conocidas"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                        >
                                            Guardar antecedentes
                                        </button>
                                    </>
                                )}
                            </Form>
                        </section>

                        <section className="rounded-2xl border border-slate-200 bg-white p-6">
                            <h3 className="text-base font-semibold text-slate-900">Demografía NOM-024 / DGIS</h3>
                            <Form
                                action={`/expediente/pacientes/${patient.id}/demografia-nom024`}
                                method="put"
                                className="mt-4 space-y-3"
                            >
                                {({ processing }) => (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-2">
                                            <input
                                                name="primer_apellido"
                                                defaultValue={patient.primer_apellido ?? ''}
                                                placeholder="Primer apellido"
                                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            <input
                                                name="segundo_apellido"
                                                defaultValue={patient.segundo_apellido ?? ''}
                                                placeholder="Segundo apellido"
                                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div className="grid gap-3 sm:grid-cols-3">
                                            <div>
                                                <label className="mb-1 block text-xs font-medium text-slate-600">
                                                    Entidad federativa (DGIS)
                                                </label>
                                                {safeEntidades.length > 0 ? (
                                                    <select
                                                        name="entidad_residencia_clave"
                                                        defaultValue={patient.entidad_residencia_clave ?? ''}
                                                        className="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-2 text-sm"
                                                    >
                                                        <option value="">Seleccionar entidad...</option>
                                                        {patient.entidad_residencia_clave &&
                                                            !safeEntidades.some(
                                                                (e) => e.clave === patient.entidad_residencia_clave,
                                                            ) && (
                                                                <option value={patient.entidad_residencia_clave}>
                                                                    {patient.entidad_residencia_clave} (actual)
                                                                </option>
                                                            )}
                                                        {safeEntidades.map((e) => (
                                                            <option key={e.clave} value={e.clave}>
                                                                {e.clave} · {e.nombre}
                                                            </option>
                                                        ))}
                                                    </select>
                                                ) : (
                                                    <input
                                                        name="entidad_residencia_clave"
                                                        defaultValue={patient.entidad_residencia_clave ?? ''}
                                                        placeholder="Entidad (ej. 31)"
                                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                                    />
                                                )}
                                            </div>
                                            <div>
                                                <label className="mb-1 block text-xs font-medium text-slate-600">
                                                    Código postal
                                                </label>
                                                <input
                                                    name="codigo_postal"
                                                    defaultValue={patient.codigo_postal ?? ''}
                                                    placeholder="CP (5 dígitos)"
                                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                                />
                                            </div>
                                            <div>
                                                <label className="mb-1 block text-xs font-medium text-slate-600">
                                                    Derechohabiencia (GIIS)
                                                </label>
                                                {safeDerechohabiencias.length > 0 ? (
                                                    <select
                                                        name="derechohabiencia_clave"
                                                        defaultValue={patient.derechohabiencia_clave ?? ''}
                                                        className="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-2 text-sm"
                                                    >
                                                        <option value="">Seleccionar...</option>
                                                        {patient.derechohabiencia_clave &&
                                                            !safeDerechohabiencias.some(
                                                                (d) => d.clave === patient.derechohabiencia_clave,
                                                            ) && (
                                                                <option value={patient.derechohabiencia_clave}>
                                                                    {patient.derechohabiencia_clave} (actual)
                                                                </option>
                                                            )}
                                                        {safeDerechohabiencias.map((d) => (
                                                            <option key={d.clave} value={d.clave}>
                                                                {d.clave} · {d.nombre}
                                                            </option>
                                                        ))}
                                                    </select>
                                                ) : (
                                                    <input
                                                        name="derechohabiencia_clave"
                                                        defaultValue={patient.derechohabiencia_clave ?? ''}
                                                        placeholder="Derechohabiencia"
                                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                                    />
                                                )}
                                            </div>
                                        </div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                        >
                                            Guardar demografía NOM-024
                                        </button>
                                    </>
                                )}
                            </Form>

                            <div className="mt-6 border-t border-slate-200 pt-5">
                                <h4 className="text-sm font-semibold text-slate-900">
                                    Contacto de emergencia (NOM-004)
                                </h4>
                                <p className="mt-0.5 text-xs text-slate-500">
                                    Familiar o persona responsable en caso de urgencia médica.
                                </p>
                                <Form
                                    action={`/expediente/pacientes/${patient.id}/contacto-emergencia`}
                                    method="post"
                                    className="mt-3 space-y-3"
                                >
                                    {({ processing }) => (
                                        <>
                                            <div className="grid gap-3 sm:grid-cols-3">
                                                <input
                                                    name="contacto_emergencia_nombre"
                                                    defaultValue={emergency_contact?.contacto_emergencia_nombre ?? ''}
                                                    placeholder="Nombre completo"
                                                    required
                                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                />
                                                <input
                                                    name="contacto_emergencia_parentesco"
                                                    defaultValue={
                                                        emergency_contact?.contacto_emergencia_parentesco ?? ''
                                                    }
                                                    placeholder="Parentesco (ej. Esposa, Madre)"
                                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                />
                                                <input
                                                    name="contacto_emergencia_telefono"
                                                    defaultValue={emergency_contact?.contacto_emergencia_telefono ?? ''}
                                                    placeholder="Teléfono (10 dígitos)"
                                                    required
                                                    className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                                />
                                            </div>
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
                                            >
                                                Guardar contacto de emergencia
                                            </button>
                                        </>
                                    )}
                                </Form>
                            </div>
                        </section>
                    </div>
                </div>

                {/* ==================== RESUMEN RÁPIDO MÓVIL/TABLET (lg:hidden) ==================== */}
                <div className="grid gap-4 md:grid-cols-2 lg:hidden">
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <div className="flex items-center justify-between">
                            <span className="text-xs font-bold tracking-wide text-slate-500 uppercase">
                                Consultas recientes ({safeEncuentros.length})
                            </span>
                            <button
                                type="button"
                                onClick={() => setActiveTab('especialidad')}
                                className="text-xs font-semibold text-clinical-700 hover:underline"
                            >
                                Plantilla →
                            </button>
                        </div>
                        <div className="mt-3 space-y-2">
                            {safeEncuentros.length === 0 ? (
                                <p className="text-xs text-slate-400">Sin consultas iniciadas todavía.</p>
                            ) : (
                                safeEncuentros.slice(0, 5).map((enc) => {
                                    const dm = formatDayMonth(enc.iniciado_en);
                                    return (
                                        <button
                                            key={enc.id}
                                            type="button"
                                            onClick={() => setActiveTab('signos_notas')}
                                            className="flex w-full items-start gap-2.5 rounded-xl border border-slate-200 p-2.5 text-left transition hover:border-clinical-400"
                                        >
                                            <div className="w-11 shrink-0 rounded-lg border-l-2 border-clinical-600 bg-slate-50 py-1 text-center">
                                                <div className="text-sm font-extrabold leading-tight text-slate-900">
                                                    {dm.day}
                                                </div>
                                                <div className="text-xs font-bold text-slate-500">{dm.mon}</div>
                                            </div>
                                            <div className="min-w-0 flex-1">
                                                <div className="truncate text-xs font-bold capitalize text-slate-900">
                                                    {enc.tipo || 'Consulta'}
                                                </div>
                                                <div className="text-xs text-slate-500 capitalize">
                                                    Estado: {enc.estado}
                                                </div>
                                            </div>
                                        </button>
                                    );
                                })
                            )}
                        </div>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <div className="flex items-center justify-between">
                            <span className="text-xs font-bold tracking-wide text-slate-500 uppercase">
                                Medicamentos activos ({activeMeds.length})
                            </span>
                            <button
                                type="button"
                                onClick={() => setActiveTab('recetas')}
                                className="text-xs font-semibold text-clinical-700 hover:underline"
                            >
                                Recetas QR
                            </button>
                        </div>
                        <div className="mt-2.5 space-y-1.5 text-xs">
                            {activeMeds.length === 0 ? (
                                <p className="text-slate-400">Sin medicamentos crónicos activos.</p>
                            ) : (
                                activeMeds.slice(0, 5).map((m) => (
                                    <div
                                        key={m.id}
                                        className="flex items-center gap-1.5 rounded-lg border border-slate-100 bg-slate-50/80 px-2.5 py-1.5 font-medium text-slate-800"
                                    >
                                        <PillIcon className="h-3.5 w-3.5 shrink-0 text-clinical-700" />
                                        <span>{m.nombre}</span>
                                    </div>
                                ))
                            )}
                        </div>
                    </div>
                </div>
            </div>

            {/* ==================== BARRA LATERAL DERECHA AUTO-OCULTABLE: CONSULTAS ==================== */}
            <aside
                className={`fixed inset-y-0 right-0 z-30 hidden flex-col border-l border-slate-200 bg-white transition-[width,box-shadow] duration-200 lg:flex ${
                    isConsultsExpanded ? 'w-[296px] shadow-2xl' : 'w-11 shadow-xs'
                } ${consultsPinned ? 'shadow-none' : ''}`}
                onMouseEnter={() => setConsultsHovered(true)}
                onMouseLeave={() => setConsultsHovered(false)}
            >
                {!isConsultsExpanded ? (
                    <button
                        type="button"
                        onClick={() => setConsultsHovered(true)}
                        title="Pasa el ratón o haz clic para ver consultas"
                        className="flex h-full w-full flex-col items-center gap-3 pt-5 text-slate-600 hover:text-clinical-700"
                    >
                        <CalendarIcon className="h-4 w-4" />
                        <span className="rounded-full bg-clinical-600 px-1.5 py-0.5 text-xs font-extrabold text-white">
                            {safeEncuentros.length}
                        </span>
                        <span
                            className="text-xs font-bold tracking-[0.12em] uppercase"
                            style={{ writingMode: 'vertical-rl', transform: 'rotate(180deg)' }}
                        >
                            Consultas
                        </span>
                    </button>
                ) : (
                    <div className="flex h-full flex-col">
                        <div className="flex h-14 shrink-0 items-center justify-between border-b border-slate-200 px-3.5">
                            <div>
                                <div className="text-xs font-bold text-slate-900">Consultas del paciente</div>
                                <div className="text-xs text-slate-500">
                                    {safeEncuentros.length} consulta(s) · {activeMeds.length} med. activo(s)
                                </div>
                            </div>
                            <button
                                type="button"
                                onClick={toggleConsultsPinned}
                                title={
                                    consultsPinned
                                        ? 'Desfijar panel de consultas (auto-ocultar)'
                                        : 'Fijar panel de consultas'
                                }
                                aria-label={consultsPinned ? 'Desfijar consultas' : 'Fijar consultas'}
                                className={`inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border text-xs transition ${
                                    consultsPinned
                                        ? 'border-clinical-300 bg-clinical-50 text-clinical-700'
                                        : 'border-slate-200 bg-slate-50 text-slate-500 hover:bg-slate-100'
                                }`}
                            >
                                <PinIcon className="h-3.5 w-3.5" />
                            </button>
                        </div>

                        <div className="flex-1 space-y-4 overflow-y-auto p-3">
                            <div>
                                <div className="mb-2 flex items-center justify-between">
                                    <span className="text-xs font-bold tracking-wider text-slate-500 uppercase">
                                        Consultas recientes ({safeEncuentros.length})
                                    </span>
                                    <button
                                        type="button"
                                        onClick={() => setActiveTab('especialidad')}
                                        className="text-xs font-semibold text-clinical-700 hover:underline"
                                    >
                                        Plantilla →
                                    </button>
                                </div>
                                <div className="space-y-2">
                                    {safeEncuentros.length === 0 ? (
                                        <p className="rounded-xl border border-dashed border-slate-200 p-3 text-center text-xs text-slate-400">
                                            Sin consultas iniciadas todavía.
                                        </p>
                                    ) : (
                                        safeEncuentros.slice(0, 8).map((enc) => {
                                            const dm = formatDayMonth(enc.iniciado_en);
                                            return (
                                                <button
                                                    key={enc.id}
                                                    type="button"
                                                    onClick={() => setActiveTab('signos_notas')}
                                                    className="flex w-full items-start gap-2.5 rounded-xl border border-slate-200 bg-slate-50/60 p-2.5 text-left transition hover:border-clinical-400 hover:bg-white"
                                                >
                                                    <div className="w-10 shrink-0 rounded-lg border-l-2 border-clinical-600 bg-white py-1 text-center shadow-2xs">
                                                        <div className="text-sm font-extrabold leading-tight text-slate-900">
                                                            {dm.day}
                                                        </div>
                                                        <div className="text-xs font-bold text-slate-500">
                                                            {dm.mon}
                                                        </div>
                                                    </div>
                                                    <div className="min-w-0 flex-1">
                                                        <div className="truncate text-xs font-bold capitalize text-slate-900">
                                                            {enc.tipo || 'Consulta'}
                                                        </div>
                                                        <div className="text-xs text-slate-500 capitalize">
                                                            Estado: {enc.estado}
                                                        </div>
                                                    </div>
                                                </button>
                                            );
                                        })
                                    )}
                                </div>
                            </div>

                            <div className="border-t border-slate-100 pt-3">
                                <div className="mb-2 flex items-center justify-between">
                                    <span className="text-xs font-bold tracking-wider text-slate-500 uppercase">
                                        Medicamentos activos ({activeMeds.length})
                                    </span>
                                    <button
                                        type="button"
                                        onClick={() => setActiveTab('recetas')}
                                        className="text-xs font-semibold text-clinical-700 hover:underline"
                                    >
                                        Recetas QR
                                    </button>
                                </div>
                                <div className="space-y-1.5 text-xs">
                                    {activeMeds.length === 0 ? (
                                        <p className="rounded-xl border border-dashed border-slate-200 p-3 text-center text-xs text-slate-400">
                                            Sin medicamentos crónicos activos.
                                        </p>
                                    ) : (
                                        activeMeds.slice(0, 6).map((m) => (
                                            <div
                                                key={m.id}
                                                className="flex items-center gap-1.5 rounded-lg border border-slate-100 bg-slate-50/80 px-2.5 py-1.5 font-medium text-slate-800"
                                            >
                                                <PillIcon className="h-3.5 w-3.5 shrink-0 text-clinical-700" />
                                                <span>{m.nombre}</span>
                                            </div>
                                        ))
                                    )}
                                </div>
                            </div>
                        </div>
                    </div>
                )}
            </aside>
        </ClinicalLayout>
    );
}
