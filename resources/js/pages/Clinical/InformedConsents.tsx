import { Form, Link, usePage } from '@inertiajs/react';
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
    testigo_1_nombre: string;
    testigo_2_nombre: string;
    estado: 'borrador' | 'firmado' | 'revocado' | string;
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
    clinic_name?: string;
    default_clues?: string;
    default_lugar?: string;
    default_medico?: string;
};

export default function InformedConsents({
    templates = [],
    patients = [],
    consents = [],
    selected_paciente_id = 0,
    filter_template = '',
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

    const [acto, setActo] = useState<string>(initialTpl?.default_acto ?? '');
    const [beneficios, setBeneficios] = useState<string>(initialTpl?.default_beneficios ?? '');
    const [riesgos, setRiesgos] = useState<string>(initialTpl?.default_riesgos ?? '');
    const [alternativas, setAlternativas] = useState<string>(initialTpl?.default_alternativas ?? '');
    const [clausula, setClausula] = useState<string>(initialTpl?.contingencias_clause ?? '');
    const [captureSigNow, setCaptureSigNow] = useState<boolean>(false);
    const [createSigDataUrl, setCreateSigDataUrl] = useState<string>('');

    const [signingRecord, setSigningRecord] = useState<InformedConsentItem | null>(null);
    const [modalSigDataUrl, setModalSigDataUrl] = useState<string>('');
    const [revokingRecord, setRevokingRecord] = useState<InformedConsentItem | null>(null);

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

    const handleSelectTemplate = (key: string) => {
        setTemplateKey(key);
        const tpl = safeTemplates.find((t) => t.key === key);
        if (tpl) {
            setActo(tpl.default_acto);
            setBeneficios(tpl.default_beneficios);
            setRiesgos(tpl.default_riesgos);
            setAlternativas(tpl.default_alternativas);
            setClausula(tpl.contingencias_clause);
        }
    };

    return (
        <ClinicalLayout title="Cartas de Consentimiento Informado (NOM-004)">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}

                <div className="rounded-2xl border border-sky-200 bg-sky-50/70 p-4 text-xs text-sky-950">
                    <div className="font-semibold text-sm text-sky-900">
                        Cartas de Consentimiento Bajo Información — NOM-004-SSA3-2012 (Numeral 10.1)
                    </div>
                    <p className="mt-1 text-sky-900/80">
                        Disponible para todo el personal clínico en cualquier plan. Incluye los{' '}
                        <strong>9 escenarios obligatorios</strong> del numeral 10.1.2 (ingreso hospitalario, cirugía
                        mayor, anestesia, salpingoclasia/vasectomía, donación/trasplantes, investigación clínica,
                        necropsia, alto riesgo y mutilación) más formato universal, autollenado con datos del
                        paciente/clínica, <strong>dos testigos obligatorios</strong>, firma autógrafa digitalizada,
                        impresión oficial y constancia de revocación por escrito.
                    </p>
                </div>

                {/* ==================== GENERADOR DE CARTA ==================== */}
                <SectionCard
                    title="Emitir Carta de Consentimiento Informado"
                    subtitle={`Establecimiento: ${clinic_name}${default_clues ? ` · CLUES ${default_clues}` : ''}`}
                >
                    <div className="mb-4 flex flex-wrap gap-1.5">
                        {safeTemplates.map((tpl) => {
                            const active = tpl.key === templateKey;
                            return (
                                <button
                                    key={tpl.key}
                                    type="button"
                                    onClick={() => handleSelectTemplate(tpl.key)}
                                    className={`rounded-lg border px-2.5 py-1.5 text-left text-xs font-medium transition ${
                                        active
                                            ? 'border-slate-900 bg-slate-900 text-white'
                                            : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                                    }`}
                                >
                                    <span>{tpl.title.replace('Carta de Consentimiento Informado para ', '')}</span>
                                    {tpl.mandatory_nom004 && (
                                        <span
                                            className={`ml-1.5 rounded px-1 py-0.5 text-[10px] font-bold ${
                                                active ? 'bg-amber-400/20 text-amber-200' : 'bg-amber-50 text-amber-700'
                                            }`}
                                        >
                                            NOM-004
                                        </span>
                                    )}
                                </button>
                            );
                        })}
                    </div>

                    {selectedTemplate && (
                        <div className="mb-4 rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-xs text-slate-700">
                            <span className="font-semibold text-slate-900">{selectedTemplate.title}</span> ·{' '}
                            <span className="font-mono text-sky-700">{selectedTemplate.norma_ref}</span>
                        </div>
                    )}

                    <Form action="/consentimientos" method="post" className="space-y-4">
                        {({ processing, errors }) => (
                            <>
                                <input type="hidden" name="template_key" value={templateKey} />
                                <input
                                    type="hidden"
                                    name="signature_data_url"
                                    value={captureSigNow ? createSigDataUrl : ''}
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
                                            onChange={(e) => setPacienteId(e.target.value)}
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
                                            onChange={(e) => setActo(e.target.value)}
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
                                            onChange={(e) => setBeneficios(e.target.value)}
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
                                            onChange={(e) => setRiesgos(e.target.value)}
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
                                            onChange={(e) => setAlternativas(e.target.value)}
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
                                            onChange={(e) => setClausula(e.target.value)}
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
                                            placeholder="Obligatorio NOM-004 10.1.1.10"
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        />
                                    </div>
                                </div>

                                {/* Opción de firma autógrafa inmediata */}
                                <div className="rounded-xl border border-slate-200 p-4">
                                    <label className="flex items-center gap-2 text-xs font-semibold text-slate-800">
                                        <input
                                            type="checkbox"
                                            checked={captureSigNow}
                                            onChange={(e) => setCaptureSigNow(e.target.checked)}
                                        />
                                        Recabar firma autógrafa digitalizada del paciente / representante ahora (si se
                                        desmarca, se guarda en borrador para firmar o imprimir después)
                                    </label>
                                    {captureSigNow && (
                                        <div className="mt-3 space-y-2">
                                            <input
                                                name="signed_by_name"
                                                defaultValue={selectedPatientFullName}
                                                placeholder="Nombre completo de quien firma"
                                                className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                            />
                                            <SignaturePad onChange={setCreateSigDataUrl} />
                                        </div>
                                    )}
                                </div>

                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <span className="text-[11px] text-slate-500">
                                        {errors.template_key && (
                                            <span className="font-semibold text-rose-600">{errors.template_key}</span>
                                        )}
                                    </span>
                                    <button
                                        type="submit"
                                        disabled={processing || (captureSigNow && !createSigDataUrl)}
                                        className="rounded-lg bg-clinical-600 px-5 py-2.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                    >
                                        {processing
                                            ? 'Guardando...'
                                            : captureSigNow
                                              ? 'Emitir y firmar Carta NOM-004'
                                              : 'Generar borrador de Carta NOM-004'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </SectionCard>

                {/* ==================== HISTORIAL DE CARTAS ==================== */}
                <SectionCard
                    title={`Cartas de Consentimiento Emitidas (${safeConsents.length})`}
                    subtitle={
                        filter_template
                            ? `Filtrado por plantilla: ${filter_template}`
                            : 'Todas las cartas quedan ligadas al expediente del paciente y listas para impresión oficial NOM-004'
                    }
                >
                    {safeConsents.length === 0 ? (
                        <EmptyState message="Aún no se han emitido cartas de consentimiento informado con plantilla NOM-004." />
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
                                                label={item.estado}
                                                variant={
                                                    item.estado === 'firmado'
                                                        ? 'emerald'
                                                        : item.estado === 'revocado'
                                                          ? 'rose'
                                                          : 'amber'
                                                }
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
                                        <a
                                            href={`/consentimientos/${item.id}/imprimir`}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                        >
                                            Imprimir NOM-004
                                        </a>
                                        {item.estado === 'borrador' && (
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setSigningRecord(item);
                                                    setModalSigDataUrl('');
                                                }}
                                                className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700"
                                            >
                                                Firmar autógrafa
                                            </button>
                                        )}
                                        {item.estado !== 'revocado' && (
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
                                    Firmar Carta {signingRecord.folio}
                                </h3>
                                <p className="text-xs text-slate-500">
                                    Paciente: {signingRecord.paciente_nombre}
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
                            onSuccess={() => setSigningRecord(null)}
                            className="space-y-3"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input
                                        name="signer_name"
                                        required
                                        defaultValue={signingRecord.paciente_nombre}
                                        placeholder="Nombre completo del firmante"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input type="hidden" name="signature_data_url" value={modalSigDataUrl} />
                                    <SignaturePad onChange={setModalSigDataUrl} />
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
                                            disabled={processing || !modalSigDataUrl}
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
                                        name="revocado_por_nombre"
                                        required
                                        defaultValue={revokingRecord.paciente_nombre}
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
