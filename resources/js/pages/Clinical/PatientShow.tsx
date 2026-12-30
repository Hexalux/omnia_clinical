import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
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
            <div className="space-y-5">
                {/* Encabezado permanente del paciente + barra de alertas clínicas NOM-004 */}
                <div className="rounded-2xl border border-slate-200 bg-white p-5">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <div className="flex flex-wrap items-center gap-2">
                                <h2 className="text-lg font-semibold text-slate-900">
                                    #{patient.id} · {fullName}
                                </h2>
                                {patient.tipo_sangre && (
                                    <span className="rounded-full bg-rose-50 px-2.5 py-0.5 text-xs font-bold text-rose-700">
                                        Grupo {patient.tipo_sangre}
                                    </span>
                                )}
                                <span className="rounded-full bg-sky-50 px-2.5 py-0.5 text-xs font-semibold text-sky-700">
                                    Plantilla sugerida: {defaultSpecialtyLabel}
                                </span>
                            </div>
                            <p className="mt-1 text-xs text-slate-500">
                                Sexo: {patient.sexo ?? 'O'} · Nacimiento: {patient.fecha_nacimiento ?? 'N/A'} · Tel:{' '}
                                {patient.telefono ?? 'N/A'} · CURP:{' '}
                                {patient.has_curp ? 'Cifrada (OK)' : 'Pendiente'}
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <Link
                                href={`/consentimientos?paciente_id=${patient.id}`}
                                className="rounded-lg border border-indigo-300 bg-indigo-50 px-3 py-1.5 text-xs font-semibold text-indigo-800 hover:bg-indigo-100"
                            >
                                Cartas NOM-004
                            </Link>
                            <a
                                href={`/expediente/pacientes/${patient.id}/imprimir`}
                                target="_blank"
                                rel="noreferrer"
                                className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                            >
                                Imprimir resumen
                            </a>
                            <Link
                                href="/expediente"
                                className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white"
                            >
                                Volver al expediente
                            </Link>
                        </div>
                    </div>

                    {/* Barra de seguridad clínica siempre visible */}
                    <div className="mt-4 grid gap-2.5 border-t border-slate-100 pt-3.5 sm:grid-cols-3">
                        <div
                            className={`rounded-xl border px-3 py-2 text-xs ${
                                hasAlergias
                                    ? 'border-rose-200 bg-rose-50 text-rose-900'
                                    : 'border-emerald-200 bg-emerald-50/70 text-emerald-900'
                            }`}
                        >
                            <div className="text-[10px] font-bold tracking-wide uppercase opacity-75">
                                Alergias (NOM-004)
                            </div>
                            <div className="mt-0.5 font-semibold">
                                {hasAlergias ? antecedentes?.alergias : 'Sin alergias registradas'}
                            </div>
                        </div>

                        <div className="rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2 text-xs text-slate-800">
                            <div className="text-[10px] font-bold tracking-wide text-slate-500 uppercase">
                                Medicamentos activos ({activeMeds.length})
                            </div>
                            <div className="mt-0.5 truncate font-medium">
                                {activeMeds.length > 0
                                    ? activeMeds.map((m) => m.nombre).join(', ')
                                    : 'Sin medicamentos crónicos activos'}
                            </div>
                        </div>

                        <button
                            type="button"
                            onClick={() => setActiveTab('identificacion')}
                            className="rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2 text-left text-xs text-slate-800 transition hover:border-clinical-400 hover:bg-clinical-50/40"
                        >
                            <div className="text-[10px] font-bold tracking-wide text-slate-500 uppercase">
                                Contacto de emergencia
                            </div>
                            <div className="mt-0.5 truncate font-medium">
                                {emergency_contact?.contacto_emergencia_nombre
                                    ? `${emergency_contact.contacto_emergencia_nombre}${emergency_contact.contacto_emergencia_parentesco ? ` (${emergency_contact.contacto_emergencia_parentesco})` : ''} · ${emergency_contact.contacto_emergencia_telefono ?? 'sin tel'}`
                                    : 'Pendiente de captura (clic para llenar)'}
                            </div>
                        </button>
                    </div>
                </div>

                {/* Navegación por pestañas clínicas NOM-004 */}
                <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-3">
                    {tabs.map((tab) => {
                        const isActive = activeTab === tab.key;
                        return (
                            <button
                                key={tab.key}
                                type="button"
                                onClick={() => setActiveTab(tab.key)}
                                className={`inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-semibold transition ${
                                    isActive
                                        ? 'bg-slate-900 text-white shadow-xs'
                                        : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                                }`}
                            >
                                <span>{tab.label}</span>
                                {tab.badge !== undefined && (
                                    <span
                                        className={`rounded-full px-1.5 py-0.5 text-[10px] ${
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
                    <div className="grid gap-5 lg:grid-cols-2">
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
                                            <span className="rounded-full bg-sky-50 px-2 py-0.5 font-mono text-[11px] text-sky-700">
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
                                                        className="rounded-md border border-slate-200 bg-slate-50 px-2 py-1 text-[11px] text-slate-700"
                                                    >
                                                        <strong className="font-semibold text-slate-900">
                                                            {entry.label}:
                                                        </strong>{' '}
                                                        {entry.value}
                                                    </span>
                                                ))}
                                            </div>
                                        )}
                                        <div className="text-[11px] text-slate-400">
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
                                                <div className="text-[10px] font-medium text-slate-500 uppercase">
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
                        <section className="rounded-2xl border border-slate-200 bg-white p-6">
                            <h3 className="text-base font-semibold text-slate-900">
                                Signos vitales ({safeSignos.length})
                            </h3>
                            <Form
                                action={`/expediente/pacientes/${patient.id}/signos-vitales`}
                                method="post"
                                className="mt-4 grid gap-3 sm:grid-cols-3"
                            >
                                {({ processing }) => (
                                    <>
                                        <input
                                            name="peso"
                                            type="number"
                                            step="0.1"
                                            placeholder="Peso (kg)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="talla"
                                            type="number"
                                            step="0.01"
                                            placeholder="Talla (m)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="temperatura"
                                            type="number"
                                            step="0.1"
                                            placeholder="Temp (°C)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="tension_arterial"
                                            placeholder="TA (120/80)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="frecuencia_cardiaca"
                                            type="number"
                                            placeholder="FC (lpm)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="frecuencia_respiratoria"
                                            type="number"
                                            placeholder="FR (rpm)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="spo2"
                                            type="number"
                                            min={50}
                                            max={100}
                                            placeholder="SpO2 (%)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white sm:col-span-3"
                                        >
                                            Registrar signos vitales
                                        </button>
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
                                                <label className="mb-1 block text-[11px] font-medium text-slate-600">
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
                                                <label className="mb-1 block text-[11px] font-medium text-slate-600">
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
                                                <label className="mb-1 block text-[11px] font-medium text-slate-600">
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
        </ClinicalLayout>
    );
}
