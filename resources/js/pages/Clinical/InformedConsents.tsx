import { Form, Link, router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import SignaturePad from '../../components/SignaturePad';
import { EmptyState, SectionCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type ConsentTemplate = {
    key: string;
    title: string;
    mandatory_nom004: boolean;
    norma_ref: string;
    default_acto: string;
    default_beneficios: string;
    default_riesgos: string;
    default_alternativas: string;
    contingencias_clause: string;
};

type PatientOption = {
    id: number;
    nombres: string;
    apellidos: string | null;
    fecha_nacimiento: string | null;
    sexo: string | null;
};

type InformedConsentItem = {
    id: number;
    paciente_id: number;
    folio: string;
    template_key: string;
    titulo: string;
    norma_ref: string;
    clinica_nombre: string;
    clues: string | null;
    lugar_emision: string;
    paciente_nombre: string;
    medico_nombre: string;
    medico_cedula: string | null;
    acto_autorizado: string;
    representante_legal_nombre: string | null;
    testigo_1_nombre: string;
    testigo_2_nombre: string;
    estado: 'borrador' | 'firma_paciente' | 'firmado' | 'revocado' | string;
    signed_by_name: string | null;
    signature_hash: string | null;
    firmado_en: string | null;
    revocado_en: string | null;
    revocado_por_nombre: string | null;
    revocacion_motivo: string | null;
    created_at: string;
};

type Props = {
    templates?: ConsentTemplate[] | null;
    patients?: PatientOption[] | null;
    consents?: InformedConsentItem[] | null;
    selected_paciente_id?: number;
    filter_template?: string;
    search_query?: string;
    patient_search?: string;
    page?: number;
    per_page?: number;
    total_consents?: number;
    consents_error?: string;
    total_pages?: number;
    can_sign?: boolean;
    can_write?: boolean;
    can_print?: boolean;
    support_restricted?: boolean;
    clinic_name?: string;
    default_clues?: string;
    default_lugar?: string;
    default_medico?: string;
};

function estadoLabel(estado: string): string {
    switch (estado) {
        case 'borrador':
            return 'Borrador';
        case 'firma_paciente':
            return 'Firma paciente (pendiente médico/testigos)';
        case 'firmado':
            return 'Firmado completo';
        case 'revocado':
            return 'Revocado';
        default:
            return estado;
    }
}

function estadoVariant(estado: string): 'emerald' | 'rose' | 'amber' | 'sky' {
    switch (estado) {
        case 'firmado':
            return 'emerald';
        case 'firma_paciente':
            return 'sky';
        case 'revocado':
            return 'rose';
        default:
            return 'amber';
    }
}

// Las plantillas que piden "especificar" el procedimiento muestran su texto como guía, no como valor,
// para que la carta no se emita sin nombrar el acto médico.
function actoInicial(defaultActo?: string): string {
    if (!defaultActo || /especificar/i.test(defaultActo)) {
        return '';
    }
    return defaultActo;
}

export default function InformedConsents({
    templates = [],
    patients = [],
    consents = [],
    selected_paciente_id = 0,
    filter_template = '',
    search_query = '',
    patient_search = '',
    page: currentPage = 1,
    total_consents = 0,
    consents_error = '',
    total_pages = 1,
    can_sign = false,
    can_write = false,
    can_print = true,
    support_restricted = false,
    clinic_name = 'Omnia Clinical',
    default_clues = '',
    default_lugar = '',
    default_medico = '',
}: Props) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast =
        (typeof flash?.toast === 'string' && flash.toast) ||
        (typeof page.props.status === 'string' && page.props.status) ||
        null;

    const safeTemplates = templates ?? [];
    const safePatients = patients ?? [];
    const safeConsents = consents ?? [];

    const initialTpl = safeTemplates[0] ?? null;
    const [templateKey, setTemplateKey] = useState<string>(initialTpl?.key ?? 'ingreso_hospitalario');
    const [pacienteId, setPacienteId] = useState<string>(
        selected_paciente_id > 0 ? String(selected_paciente_id) : safePatients[0] ? String(safePatients[0].id) : '',
    );

    const [acto, setActo] = useState<string>(actoInicial(initialTpl?.default_acto));
    const [beneficios, setBeneficios] = useState<string>(initialTpl?.default_beneficios ?? '');
    const [riesgos, setRiesgos] = useState<string>(initialTpl?.default_riesgos ?? '');
    const [alternativas, setAlternativas] = useState<string>(initialTpl?.default_alternativas ?? '');
    const [clausula, setClausula] = useState<string>(initialTpl?.contingencias_clause ?? '');
    const [repLegalNombre, setRepLegalNombre] = useState<string>('');
    const [testigo1, setTestigo1] = useState<string>('');
    const [testigo2, setTestigo2] = useState<string>('');

    const [captureSigNow, setCaptureSigNow] = useState<boolean>(false);
    const [createSigDataUrl, setCreateSigDataUrl] = useState<string>('');
    const [createSigPadKey, setCreateSigPadKey] = useState<number>(0);
    const [createSignerName, setCreateSignerName] = useState<string>('');
    const [createSignerTouched, setCreateSignerTouched] = useState<boolean>(false);

    const [signingRecord, setSigningRecord] = useState<InformedConsentItem | null>(null);
    const [modalSignerName, setModalSignerName] = useState<string>('');
    const [modalSigDataUrl, setModalSigDataUrl] = useState<string>('');
    const [modalSigPadKey, setModalSigPadKey] = useState<number>(0);
    const [revokingRecord, setRevokingRecord] = useState<InformedConsentItem | null>(null);

    const [patientQueryInput, setPatientQueryInput] = useState<string>(patient_search);
    const [historySearchInput, setHistorySearchInput] = useState<string>(search_query);
    const [historyTemplateInput, setHistoryTemplateInput] = useState<string>(filter_template);
    const [showNomDetails, setShowNomDetails] = useState<boolean>(false);

    const selectedTemplate = useMemo(
        () => safeTemplates.find((t) => t.key === templateKey) ?? initialTpl,
        [safeTemplates, templateKey, initialTpl],
    );
    const selectedPatient = useMemo(
        () => safePatients.find((p) => String(p.id) === pacienteId) ?? null,
        [safePatients, pacienteId],
    );
    const selectedPatientFullName = selectedPatient
        ? [selectedPatient.nombres, selectedPatient.apellidos].filter(Boolean).join(' ')
        : '';

    const defaultCreateSigner = repLegalNombre.trim() || selectedPatientFullName;
    const effectiveCreateSigner = createSignerTouched ? createSignerName : defaultCreateSigner;

    const invalidateCreateSignature = (resetSigner = false) => {
        // Remount the pad on every change so an unfinished stroke is discarded too.
        setCreateSigDataUrl('');
        setCreateSigPadKey((k) => k + 1);
        if (resetSigner) {
            setCreateSignerName('');
            setCreateSignerTouched(false);
        }
    };

    const handleSelectTemplate = (key: string) => {
        setTemplateKey(key);
        const tpl = safeTemplates.find((t) => t.key === key);
        if (tpl) {
            setActo(actoInicial(tpl.default_acto));
            setBeneficios(tpl.default_beneficios);
            setRiesgos(tpl.default_riesgos);
            setAlternativas(tpl.default_alternativas);
            setClausula(tpl.contingencias_clause);
        }
        invalidateCreateSignature(false);
    };

    const handleChangePatient = (nextPacienteId: string) => {
        setPacienteId(nextPacienteId);
        invalidateCreateSignature(true);
    };

    const navigateFilters = (overrides: Record<string, string | number | undefined>) => {
        const params: Record<string, string | number> = {};
        const nextPaciente =
            overrides.paciente_id !== undefined ? overrides.paciente_id : selected_paciente_id || undefined;
        const nextTemplate =
            overrides.template_key !== undefined ? overrides.template_key : historyTemplateInput || undefined;
        const nextSearch = overrides.q !== undefined ? overrides.q : historySearchInput || undefined;
        const nextPatientQ =
            overrides.patient_q !== undefined ? overrides.patient_q : patientQueryInput || undefined;
        const nextPage = overrides.page !== undefined ? overrides.page : 1;

        if (nextPaciente && Number(nextPaciente) > 0) params.paciente_id = Number(nextPaciente);
        if (nextTemplate) params.template_key = String(nextTemplate);
        if (nextSearch) params.q = String(nextSearch);
        if (nextPatientQ) params.patient_q = String(nextPatientQ);
        if (nextPage && Number(nextPage) > 1) params.page = Number(nextPage);

        router.get('/consentimientos', params, { preserveScroll: true, preserveState: true });
    };

    return (
        <ClinicalLayout title="Cartas de Consentimiento Informado (NOM-004)">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}

                {support_restricted && (
                    <div className="rounded-2xl border border-amber-300 bg-amber-50 p-4 text-xs text-amber-950">
                        <div className="font-semibold text-sm text-amber-900">
                            Sesión de soporte activa — Acceso a datos clínicos protegido
                        </div>
                        <p className="mt-1">
                            Para consultar cartas de consentimiento informado en modo soporte debes desbloquear
                            previamente el expediente del paciente específico y abrir sus cartas desde su ficha.
                        </p>
                    </div>
                )}

                <div className="rounded-xl border border-sky-200 bg-sky-50/70 px-4 py-2.5 text-xs text-sky-950">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <strong className="text-sky-900">NOM-004-SSA3-2012 (Numeral 10.1):</strong>{' '}
                            <span className="text-sky-900/80">
                                9 escenarios obligatorios + formato universal, dos testigos y firma digital.
                            </span>
                        </div>
                        <button
                            type="button"
                            onClick={() => setShowNomDetails((v) => !v)}
                            className="shrink-0 rounded-lg border border-sky-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-sky-800 hover:bg-sky-100"
                        >
                            {showNomDetails ? 'Ocultar requisitos ▴' : 'Ver requisitos ▾'}
                        </button>
                    </div>
                    {showNomDetails && (
                        <p className="mt-2 border-t border-sky-200/80 pt-2 text-sky-900/85 leading-relaxed">
                            Disponible para todo el personal clínico en cualquier plan. Incluye los{' '}
                            <strong>9 escenarios obligatorios</strong> del numeral 10.1.2 (ingreso hospitalario, cirugía
                            mayor, anestesia, salpingoclasia/vasectomía, donación/trasplantes, investigación clínica,
                            necropsia, alto riesgo y mutilación) más formato universal, autollenado con datos del
                            paciente/clínica, <strong>dos testigos obligatorios</strong>, firma autógrafa digitalizada,
                            impresión oficial y constancia de revocación por escrito.
                        </p>
                    )}
                </div>

                {/* ==================== GENERADOR DE CARTA ==================== */}
                {!support_restricted && can_write && (
                    <SectionCard
                        title="Emitir Carta de Consentimiento Informado"
                        subtitle={`Establecimiento: ${clinic_name}${default_clues ? ` · CLUES ${default_clues}` : ''}`}
                    >
                        <div className="mb-4 grid gap-3 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end">
                            <div>
                                <label
                                    htmlFor="consent_template_select"
                                    className="block text-[11px] font-semibold uppercase tracking-wide text-slate-600"
                                >
                                    Tipo de carta de consentimiento
                                </label>
                                <select
                                    id="consent_template_select"
                                    value={templateKey}
                                    onChange={(e) => handleSelectTemplate(e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-900 shadow-2xs focus:border-clinical-500 focus:outline-none focus:ring-2 focus:ring-clinical-100"
                                >
                                    <optgroup label="9 Obligatorias · NOM-004 (Numeral 10.1.2)">
                                        {safeTemplates
                                            .filter((tpl) => tpl.mandatory_nom004)
                                            .map((tpl) => (
                                                <option key={tpl.key} value={tpl.key}>
                                                    {tpl.title.replace('Carta de Consentimiento Informado para ', '')}
                                                </option>
                                            ))}
                                    </optgroup>
                                    {safeTemplates.some((tpl) => !tpl.mandatory_nom004) && (
                                        <optgroup label="Uso general / Consultorio">
                                            {safeTemplates
                                                .filter((tpl) => !tpl.mandatory_nom004)
                                                .map((tpl) => (
                                                    <option key={tpl.key} value={tpl.key}>
                                                        {tpl.title.replace('Carta de Consentimiento Informado para ', '')}
                                                    </option>
                                                ))}
                                        </optgroup>
                                    )}
                                </select>
                            </div>
                            {selectedTemplate && (
                                <div className="flex h-[38px] items-center rounded-xl border border-indigo-200 bg-indigo-50 px-3 font-mono text-xs font-semibold text-indigo-800 whitespace-nowrap">
                                    {selectedTemplate.norma_ref}
                                </div>
                            )}
                        </div>

                        <div className="mb-4 flex flex-wrap items-end gap-2 rounded-xl border border-slate-200 bg-slate-50/70 p-3">
                            <div className="min-w-[220px] flex-1">
                                <label className="block text-[11px] font-semibold text-slate-600">
                                    Buscar paciente en expediente (si no aparece en los recientes)
                                </label>
                                <input
                                    type="text"
                                    value={patientQueryInput}
                                    onChange={(e) => setPatientQueryInput(e.target.value)}
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter') {
                                            e.preventDefault();
                                            navigateFilters({ patient_q: patientQueryInput });
                                        }
                                    }}
                                    placeholder="Nombre, apellidos o teléfono..."
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                            <button
                                type="button"
                                onClick={() => navigateFilters({ patient_q: patientQueryInput })}
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
                            >
                                Buscar paciente
                            </button>
                            {patient_search && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        setPatientQueryInput('');
                                        navigateFilters({ patient_q: '' });
                                    }}
                                    className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs text-slate-500 hover:bg-slate-100"
                                >
                                    Limpiar
                                </button>
                            )}
                        </div>

                        <Form
                            action="/consentimientos"
                            method="post"
                            onSuccess={() => {
                                setCaptureSigNow(false);
                                setCreateSigDataUrl('');
                                setCreateSigPadKey((k) => k + 1);
                                setCreateSignerName('');
                                setCreateSignerTouched(false);
                            }}
                            className="space-y-4"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input type="hidden" name="template_key" value={templateKey} />
                                    <input
                                        type="hidden"
                                        name="signature_data_url"
                                        value={can_sign && captureSigNow ? createSigDataUrl : ''}
                                    />

                                    {/* Autollenado Paciente + Establecimiento + Médico */}
                                    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                                        <div className="lg:col-span-2">
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Paciente (autollenado desde expediente) *
                                            </label>
                                            <select
                                                name="paciente_id"
                                                required
                                                value={pacienteId}
                                                onChange={(e) => handleChangePatient(e.target.value)}
                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            >
                                                <option value="">Selecciona un paciente...</option>
                                                {safePatients.map((p) => (
                                                    <option key={p.id} value={p.id}>
                                                        #{p.id} · {[p.nombres, p.apellidos].filter(Boolean).join(' ')}
                                                        {p.fecha_nacimiento ? ` (${p.fecha_nacimiento})` : ''}
                                                    </option>
                                                ))}
                                            </select>
                                            {errors.paciente_id && (
                                                <p className="mt-1 text-xs text-rose-600">{errors.paciente_id}</p>
                                            )}
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Lugar de emisión *
                                            </label>
                                            <input
                                                name="lugar_emision"
                                                onChange={() => invalidateCreateSignature(false)}
                                                required
                                                defaultValue={default_lugar || 'México'}
                                                placeholder="Ciudad, Estado"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Clave CLUES
                                            </label>
                                            <input
                                                name="clues"
                                                onChange={() => invalidateCreateSignature(false)}
                                                defaultValue={default_clues}
                                                placeholder="Opcional"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm uppercase"
                                            />
                                        </div>
                                    </div>

                                    {selectedPatient && (
                                        <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-200 bg-emerald-50/60 px-3.5 py-2 text-xs text-emerald-950">
                                            <div>
                                                <strong>Datos autollenados:</strong> {selectedPatientFullName} · Exp. #
                                                {selectedPatient.id} · Nacimiento:{' '}
                                                {selectedPatient.fecha_nacimiento ?? 'N/A'} · Sexo:{' '}
                                                {selectedPatient.sexo ?? 'N/A'}
                                            </div>
                                            <Link
                                                href={`/expediente/pacientes/${selectedPatient.id}`}
                                                className="font-semibold text-emerald-800 hover:underline"
                                            >
                                                Ver expediente →
                                            </Link>
                                        </div>
                                    )}

                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Médico que proporciona la información *
                                            </label>
                                            <input
                                                name="medico_nombre"
                                                onChange={() => invalidateCreateSignature(false)}
                                                required
                                                defaultValue={default_medico}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Cédula profesional del médico
                                            </label>
                                            <input
                                                name="medico_cedula"
                                                onChange={() => invalidateCreateSignature(false)}
                                                placeholder="Ej. 12345678"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                            />
                                        </div>
                                    </div>

                                    {/* Contenido NOM-004 10.1.1 */}
                                    <div className="grid gap-3 lg:grid-cols-2">
                                        <div className="lg:col-span-2">
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Acto médico autorizado (sin abreviaturas) *
                                            </label>
                                            <textarea
                                                name="acto_autorizado"
                                                required
                                                rows={2}
                                                value={acto}
                                                placeholder={safeTemplates.find((t) => t.key === templateKey)?.default_acto ?? ''}
                                                onChange={(e) => {
                                                    setActo(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Beneficios esperados *
                                            </label>
                                            <textarea
                                                name="beneficios_esperados"
                                                required
                                                rows={3}
                                                value={beneficios}
                                                onChange={(e) => {
                                                    setBeneficios(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Riesgos esperados y posibles complicaciones *
                                            </label>
                                            <textarea
                                                name="riesgos_esperados"
                                                required
                                                rows={3}
                                                value={riesgos}
                                                onChange={(e) => {
                                                    setRiesgos(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Alternativas terapéuticas / diagnósticas
                                            </label>
                                            <textarea
                                                name="alternativas"
                                                rows={2}
                                                value={alternativas}
                                                onChange={(e) => {
                                                    setAlternativas(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Cláusula de contingencias y urgencias (NOM-004 10.1.1.7) *
                                            </label>
                                            <textarea
                                                name="clausula_contingencias"
                                                required
                                                rows={2}
                                                value={clausula}
                                                onChange={(e) => {
                                                    setClausula(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>

                                    {/* Representante legal y 2 Testigos obligatorios */}
                                    <div className="grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-4">
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Familiar / Representante legal (si aplica)
                                            </label>
                                            <input
                                                name="representante_legal_nombre"
                                                value={repLegalNombre}
                                                onChange={(e) => {
                                                    setRepLegalNombre(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                placeholder="Opcional si firma el paciente"
                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Parentesco / Calidad
                                            </label>
                                            <input
                                                name="representante_legal_parentesco"
                                                onChange={() => invalidateCreateSignature(false)}
                                                placeholder="Ej. Cónyuge, Madre, Tutor"
                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Testigo 1 (Nombre completo) *
                                            </label>
                                            <input
                                                name="testigo_1_nombre"
                                                required
                                                value={testigo1}
                                                onChange={(e) => {
                                                    setTestigo1(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                placeholder="Obligatorio NOM-004 10.1.1.10"
                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Testigo 2 (Nombre completo) *
                                            </label>
                                            <input
                                                name="testigo_2_nombre"
                                                required
                                                value={testigo2}
                                                onChange={(e) => {
                                                    setTestigo2(e.target.value);
                                                    invalidateCreateSignature(false);
                                                }}
                                                placeholder="Obligatorio NOM-004 10.1.1.10"
                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>

                                    {/* Opción de firma autógrafa inmediata (solo personal con permiso expediente.sign) */}
                                    {can_sign && (
                                        <div className="rounded-xl border border-slate-200 p-4">
                                            <label className="flex items-center gap-2 text-xs font-semibold text-slate-800">
                                                <input
                                                    type="checkbox"
                                                    checked={captureSigNow}
                                                    onChange={(e) => {
                                                        const checked = e.target.checked;
                                                        setCaptureSigNow(checked);
                                                        if (!checked) {
                                                            invalidateCreateSignature(true);
                                                        }
                                                    }}
                                                />
                                                Recabar firma autógrafa digitalizada del paciente / representante ahora
                                                (quedará pendiente recabar firmas físicas del médico y dos testigos)
                                            </label>
                                            {captureSigNow && (
                                                <div className="mt-3 space-y-2">
                                                    <label className="block text-[11px] font-semibold text-slate-600">
                                                        Confirma el nombre completo de quien firma *
                                                    </label>
                                                    <input
                                                        name="signed_by_name"
                                                        required
                                                        value={effectiveCreateSigner}
                                                        onChange={(e) => {
                                                            setCreateSignerTouched(true);
                                                            setCreateSignerName(e.target.value);
                                                            invalidateCreateSignature(false);
                                                        }}
                                                        placeholder="Nombre completo de quien firma"
                                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                                    />
                                                    <SignaturePad key={createSigPadKey} onChange={setCreateSigDataUrl} />
                                                </div>
                                            )}
                                        </div>
                                    )}

                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <span className="text-[11px] text-slate-500">
                                            {errors.template_key && (
                                                <span className="font-semibold text-rose-600">{errors.template_key}</span>
                                            )}
                                        </span>
                                        <button
                                            type="submit"
                                            disabled={processing || (can_sign && captureSigNow && !createSigDataUrl)}
                                            className="rounded-lg bg-clinical-600 px-5 py-2.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                        >
                                            {processing
                                                ? 'Guardando...'
                                                : can_sign && captureSigNow
                                                  ? 'Emitir y registrar firma del paciente'
                                                  : 'Generar borrador de Carta NOM-004'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </SectionCard>
                )}

                {/* ==================== HISTORIAL DE CARTAS ==================== */}
                <SectionCard
                    title={`Cartas de Consentimiento Emitidas (${total_consents})`}
                    subtitle={
                        selected_paciente_id > 0
                            ? `Filtrado por expediente #${selected_paciente_id}${filter_template ? ` · plantilla ${filter_template}` : ''}`
                            : filter_template
                              ? `Filtrado por plantilla: ${filter_template}`
                              : 'Todas las cartas quedan ligadas al expediente del paciente y listas para impresión oficial NOM-004'
                    }
                >
                    {!support_restricted && (
                        <div className="mb-4 flex flex-wrap items-end gap-2 rounded-xl border border-slate-200 bg-slate-50/70 p-3">
                            <div className="min-w-[200px] flex-1">
                                <label className="block text-[11px] font-semibold text-slate-600">
                                    Buscar en historial (folio, paciente, acto, médico)
                                </label>
                                <input
                                    type="text"
                                    value={historySearchInput}
                                    onChange={(e) => setHistorySearchInput(e.target.value)}
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter') {
                                            e.preventDefault();
                                            navigateFilters({ q: historySearchInput, page: 1 });
                                        }
                                    }}
                                    placeholder="Ej. CI-2026..., cirugía, nombre..."
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                            <div>
                                <label className="block text-[11px] font-semibold text-slate-600">Plantilla</label>
                                <select
                                    value={historyTemplateInput}
                                    onChange={(e) => {
                                        setHistoryTemplateInput(e.target.value);
                                        navigateFilters({ template_key: e.target.value, page: 1 });
                                    }}
                                    className="mt-1 rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                >
                                    <option value="">Todas las plantillas</option>
                                    {safeTemplates.map((t) => (
                                        <option key={t.key} value={t.key}>
                                            {t.title.replace('Carta de Consentimiento Informado para ', '')}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <button
                                type="button"
                                onClick={() => navigateFilters({ q: historySearchInput, template_key: historyTemplateInput, page: 1 })}
                                className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
                            >
                                Filtrar
                            </button>
                            {(search_query || filter_template) && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        setHistorySearchInput('');
                                        setHistoryTemplateInput('');
                                        navigateFilters({ q: '', template_key: '', page: 1 });
                                    }}
                                    className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs text-slate-600 hover:bg-slate-100"
                                >
                                    Limpiar
                                </button>
                            )}
                        </div>
                    )}

                    {consents_error ? (
                        <div className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-800">
                            {consents_error}
                        </div>
                    ) : safeConsents.length === 0 ? (
                        <EmptyState message="No se encontraron cartas de consentimiento informado con los filtros actuales." />
                    ) : (
                        <div className="space-y-3">
                            {safeConsents.map((item) => (
                                <div
                                    key={item.id}
                                    className="flex flex-wrap items-start justify-between gap-3 rounded-xl border border-slate-200 p-4"
                                >
                                    <div className="space-y-1">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <span className="font-mono text-xs font-bold text-slate-900">
                                                {item.folio}
                                            </span>
                                            <span className="text-sm font-semibold text-slate-900">{item.titulo}</span>
                                            <StatusPill
                                                label={estadoLabel(item.estado)}
                                                variant={estadoVariant(item.estado)}
                                            />
                                        </div>
                                        <div className="text-xs text-slate-600">
                                            Paciente:{' '}
                                            <Link
                                                href={`/expediente/pacientes/${item.paciente_id}`}
                                                className="font-semibold text-clinical-700 hover:underline"
                                            >
                                                {item.paciente_nombre} (#{item.paciente_id})
                                            </Link>{' '}
                                            · Médico: {item.medico_nombre} · Testigos: {item.testigo_1_nombre},{' '}
                                            {item.testigo_2_nombre}
                                        </div>
                                        <div className="text-[11px] text-slate-500">
                                            {item.norma_ref} · Emitida:{' '}
                                            {new Date(item.created_at).toLocaleString('es-MX')}
                                            {item.signed_by_name && <> · Firmante: {item.signed_by_name}</>}
                                            {item.signature_hash && (
                                                <>
                                                    {' '}
                                                    · SHA-256:{' '}
                                                    <span className="font-mono">{item.signature_hash.slice(0, 12)}…</span>
                                                </>
                                            )}
                                        </div>
                                        {item.estado === 'revocado' && item.revocacion_motivo && (
                                            <div className="mt-1 rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-xs text-rose-900">
                                                <strong>Revocado por {item.revocado_por_nombre}:</strong>{' '}
                                                {item.revocacion_motivo}
                                            </div>
                                        )}
                                    </div>

                                    <div className="flex flex-wrap items-center gap-2">
                                        {can_print && (
                                            <a
                                                href={`/consentimientos/${item.id}/imprimir`}
                                                target="_blank"
                                                rel="noreferrer"
                                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                            >
                                                Imprimir NOM-004
                                            </a>
                                        )}
                                        {can_sign && item.estado === 'borrador' && (
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setSigningRecord(item);
                                                    setModalSignerName(
                                                        item.representante_legal_nombre?.trim() || item.paciente_nombre,
                                                    );
                                                    setModalSigDataUrl('');
                                                }}
                                                className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700"
                                            >
                                                Firma paciente
                                            </button>
                                        )}
                                        {can_sign && (item.estado === 'firma_paciente' || item.estado === 'borrador') && (
                                            <Form
                                                action={`/consentimientos/${item.id}/completar`}
                                                method="post"
                                                className="inline"
                                            >
                                                {({ processing }) => (
                                                    <>
                                                        <input
                                                            type="hidden"
                                                            name="filter_paciente_id"
                                                            value={selected_paciente_id || ''}
                                                        />
                                                        <label className="mr-2 inline-flex items-center gap-1 text-xs text-slate-700">
                                                            <input type="checkbox" name="firmas_confirmadas" value="1" required />
                                                            Paciente o representante, médico y dos testigos ya firmaron
                                                        </label>
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="rounded-lg border border-emerald-300 bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-800 hover:bg-emerald-100 disabled:opacity-50"
                                                        >
                                                            Confirmar firmas completas
                                                        </button>
                                                    </>
                                                )}
                                            </Form>
                                        )}
                                        {can_write && item.estado !== 'revocado' && (
                                            <button
                                                type="button"
                                                onClick={() => setRevokingRecord(item)}
                                                className="rounded-lg border border-rose-300 bg-rose-50 px-3 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-100"
                                            >
                                                Revocar por escrito
                                            </button>
                                        )}
                                    </div>
                                </div>
                            ))}

                            {total_pages > 1 && (
                                <div className="flex items-center justify-between border-t border-slate-200 pt-3 text-xs text-slate-600">
                                    <span>
                                        Página {currentPage} de {total_pages} ({total_consents} cartas)
                                    </span>
                                    <div className="flex items-center gap-2">
                                        <button
                                            type="button"
                                            disabled={currentPage <= 1}
                                            onClick={() => navigateFilters({ page: currentPage - 1 })}
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-1 font-semibold disabled:opacity-40"
                                        >
                                            ← Anterior
                                        </button>
                                        <button
                                            type="button"
                                            disabled={currentPage >= total_pages}
                                            onClick={() => navigateFilters({ page: currentPage + 1 })}
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-1 font-semibold disabled:opacity-40"
                                        >
                                            Siguiente →
                                        </button>
                                    </div>
                                </div>
                            )}
                        </div>
                    )}
                </SectionCard>
            </div>

            {/* Modal Firma Autógrafa */}
            {signingRecord && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4">
                    <div className="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl space-y-4">
                        <div className="flex items-center justify-between">
                            <div>
                                <h3 className="text-sm font-bold text-slate-900">
                                    Firma del Paciente / Representante — {signingRecord.folio}
                                </h3>
                                <p className="text-xs text-slate-500">
                                    Paciente: {signingRecord.paciente_nombre}
                                    {signingRecord.representante_legal_nombre
                                        ? ` · Representante: ${signingRecord.representante_legal_nombre}`
                                        : ''}
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setSigningRecord(null)}
                                className="text-xs text-slate-500 hover:text-slate-800"
                            >
                                ✕
                            </button>
                        </div>
                        <Form
                            action={`/consentimientos/${signingRecord.id}/firmar`}
                            method="post"
                            onSuccess={() => {
                                setSigningRecord(null);
                                setModalSigDataUrl('');
                            }}
                            className="space-y-3"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input
                                        type="hidden"
                                        name="filter_paciente_id"
                                        value={selected_paciente_id || ''}
                                    />
                                    <label className="block text-[11px] font-semibold text-slate-600">
                                        Confirma el nombre completo de quien firma *
                                    </label>
                                    <input
                                        name="signer_name"
                                        required
                                        value={modalSignerName}
                                        onChange={(e) => {
                                            setModalSignerName(e.target.value);
                                            if (modalSigDataUrl !== '') {
                                                setModalSigDataUrl('');
                                                setModalSigPadKey((k) => k + 1);
                                            }
                                        }}
                                        placeholder="Nombre completo del firmante"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input type="hidden" name="signature_data_url" value={modalSigDataUrl} />
                                    <SignaturePad
                                        key={`${signingRecord.id}-${modalSigPadKey}`}
                                        onChange={setModalSigDataUrl}
                                    />
                                    {errors.signature_data_url && (
                                        <p className="text-xs text-rose-600">{errors.signature_data_url}</p>
                                    )}
                                    <div className="flex justify-end gap-2">
                                        <button
                                            type="button"
                                            onClick={() => setSigningRecord(null)}
                                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing || !modalSigDataUrl || !modalSignerName.trim()}
                                            className="rounded-lg bg-indigo-600 px-4 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                                        >
                                            Sellar firma con SHA-256
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}

            {/* Modal Revocación por Escrito */}
            {revokingRecord && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4">
                    <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-2xl space-y-4">
                        <div className="flex items-center justify-between">
                            <div>
                                <h3 className="text-sm font-bold text-rose-900">
                                    Revocación por escrito — {revokingRecord.folio}
                                </h3>
                                <p className="text-xs text-slate-500">
                                    La constancia se anexa sin alterar el consentimiento original (NOM-004).
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setRevokingRecord(null)}
                                className="text-xs text-slate-500 hover:text-slate-800"
                            >
                                ✕
                            </button>
                        </div>
                        <Form
                            action={`/consentimientos/${revokingRecord.id}/revocar`}
                            method="post"
                            onSuccess={() => setRevokingRecord(null)}
                            className="space-y-3"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input
                                        type="hidden"
                                        name="filter_paciente_id"
                                        value={selected_paciente_id || ''}
                                    />
                                    <input
                                        name="revocado_por_nombre"
                                        required
                                        defaultValue={
                                            revokingRecord.representante_legal_nombre?.trim() ||
                                            revokingRecord.paciente_nombre
                                        }
                                        placeholder="Nombre completo de quien revoca"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <textarea
                                        name="revocacion_motivo"
                                        required
                                        rows={3}
                                        placeholder="Motivo de revocación o negativa informada..."
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    {errors.revocacion_motivo && (
                                        <p className="text-xs text-rose-600">{errors.revocacion_motivo}</p>
                                    )}
                                    <div className="flex justify-end gap-2">
                                        <button
                                            type="button"
                                            onClick={() => setRevokingRecord(null)}
                                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-rose-600 px-4 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                                        >
                                            Registrar revocación
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
        </ClinicalLayout>
    );
}
