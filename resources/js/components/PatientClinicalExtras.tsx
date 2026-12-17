import { Form } from '@inertiajs/react';
import { useState } from 'react';
import SignaturePad from './SignaturePad';

export type EmergencyContactData = {
    contacto_emergencia_nombre?: string;
    contacto_emergencia_telefono?: string;
    contacto_emergencia_parentesco?: string;
};

export type PatientMedicationItem = {
    id: number;
    nombre: string;
    dosis: string | null;
    frecuencia: string | null;
    via: string | null;
    indicado_por: string | null;
    notas: string | null;
    activo: boolean;
};

export type ClinicalAttachmentItem = {
    id: number;
    category: string;
    title: string;
    original_filename: string;
    mime_type: string;
    size_bytes: number;
    sha256: string;
    lab_order_id: number | null;
    created_at: string;
};

type ConsentItem = {
    id: number;
    tipo: string;
    estado: string;
};

export type StorageQuotaData = {
    used_bytes: number;
    limit_bytes: number;
    unlimited: boolean;
    used_pct: number;
};

type Props = {
    patientId: number;
    patientName: string;
    emergencyContact?: EmergencyContactData;
    medications?: PatientMedicationItem[] | null;
    attachments?: ClinicalAttachmentItem[] | null;
    consentimientos?: ConsentItem[] | null;
    storageUsedBytes?: number;
    storageQuota?: StorageQuotaData;
};

const CATEGORY_LABELS: Record<string, string> = {
    clinical_photo: 'Foto clínica',
    lab_own: 'Laboratorio propio',
    lab_external: 'Laboratorio externo (PDF/Foto)',
    radiology_imaging: 'Radiografía / Imagenología',
    consent_scan: 'Consentimiento firmado en papel',
    other: 'Otro documento clínico',
};

const fmtSize = (bytes: number) => {
    if (!bytes || bytes <= 0) return '0 KB';
    if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
    return `${(bytes / 1024).toFixed(1)} KB`;
};

export default function PatientClinicalExtras({
    patientId,
    patientName,
    emergencyContact,
    medications = [],
    attachments = [],
    consentimientos = [],
    storageUsedBytes = 0,
    storageQuota,
}: Props) {
    const safeMeds = medications ?? [];
    const safeAtts = attachments ?? [];
    const safeConsents = consentimientos ?? [];
    const draftConsents = safeConsents.filter((c) => c.estado !== 'firmado');
    const [signingConsent, setSigningConsent] = useState<ConsentItem | null>(null);
    const [sigDataUrl, setSigDataUrl] = useState('');

    return (
        <div className="space-y-6">
            {/* Contacto de Emergencia + Medicamentos Activos */}
            <div className="grid gap-6 lg:grid-cols-2">
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h3 className="text-base font-semibold text-slate-900">Contacto de emergencia (NOM-004)</h3>
                    <Form
                        action={`/expediente/pacientes/${patientId}/contacto-emergencia`}
                        method="post"
                        className="mt-3 space-y-2.5"
                    >
                        {({ processing }) => (
                            <>
                                <input
                                    name="contacto_emergencia_nombre"
                                    defaultValue={emergencyContact?.contacto_emergencia_nombre ?? ''}
                                    placeholder="Nombre completo del contacto"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                />
                                <div className="grid grid-cols-2 gap-2">
                                    <input
                                        name="contacto_emergencia_telefono"
                                        defaultValue={emergencyContact?.contacto_emergencia_telefono ?? ''}
                                        placeholder="Teléfono de emergencia"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input
                                        name="contacto_emergencia_parentesco"
                                        defaultValue={emergencyContact?.contacto_emergencia_parentesco ?? ''}
                                        placeholder="Parentesco (ej. Esposa, Hijo)"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                >
                                    Guardar contacto
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h3 className="text-base font-semibold text-slate-900">
                        Medicamentos actuales ({safeMeds.filter((m) => m.activo).length} activos)
                    </h3>
                    <Form
                        action={`/expediente/pacientes/${patientId}/medicamentos`}
                        method="post"
                        className="mt-3 grid gap-2 sm:grid-cols-2"
                    >
                        {({ processing }) => (
                            <>
                                <input
                                    name="nombre"
                                    required
                                    placeholder="Medicamento (ej. Metformina)"
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                                />
                                <input
                                    name="dosis"
                                    placeholder="Dosis (ej. 850 mg)"
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                                />
                                <input
                                    name="frecuencia"
                                    placeholder="Frecuencia (ej. cada 12h)"
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                                />
                                <input
                                    name="via"
                                    placeholder="Vía (ej. Oral)"
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                                />
                                <div className="sm:col-span-2 flex justify-end">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                    >
                                        + Agregar medicamento
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                    <div className="mt-3 space-y-1.5 text-xs">
                        {safeMeds.length === 0 ? (
                            <p className="text-slate-400">Sin medicamentos actuales registrados.</p>
                        ) : (
                            safeMeds.map((m) => (
                                <div
                                    key={m.id}
                                    className="flex items-center justify-between rounded-lg border border-slate-100 px-3 py-2"
                                >
                                    <div>
                                        <span className={m.activo ? 'font-semibold text-slate-900' : 'line-through text-slate-400'}>
                                            {m.nombre}
                                        </span>{' '}
                                        <span className="text-slate-500">
                                            {[m.dosis, m.frecuencia, m.via].filter(Boolean).join(' · ')}
                                        </span>
                                    </div>
                                    <Form action={`/expediente/medicamentos/${m.id}/estado`} method="post">
                                        <input type="hidden" name="paciente_id" value={patientId} />
                                        <input type="hidden" name="activo" value={m.activo ? 'false' : 'true'} />
                                        <button
                                            type="submit"
                                            className="rounded border border-slate-200 px-2 py-0.5 text-[11px] text-slate-600 hover:bg-slate-50"
                                        >
                                            {m.activo ? 'Suspender' : 'Reactivar'}
                                        </button>
                                    </Form>
                                </div>
                            ))
                        )}
                    </div>
                </section>
            </div>

            {/* Evidencia clínica, Fotos, Laboratorios PDF/Imagenología y Firma Autógrafa */}
            <section className="rounded-2xl border border-slate-200 bg-white p-6">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <h3 className="text-base font-semibold text-slate-900">
                            Fotos clínicas, Laboratorios (PDF/Imagen), Radiografías y Consentimientos ({safeAtts.length})
                        </h3>
                        <p className="text-xs text-slate-500">
                            Archivos resguardados fuera de carpeta pública con integridad SHA-256 · Almacenamiento usado por la clínica:{' '}
                            <strong>{fmtSize(storageQuota?.used_bytes ?? storageUsedBytes)}</strong>
                            {storageQuota && !storageQuota.unlimited && storageQuota.limit_bytes > 0
                                ? ` / ${fmtSize(storageQuota.limit_bytes)} (${storageQuota.used_pct}%)`
                                : ' / Sin límite'}
                        </p>
                    </div>
                    {draftConsents.length > 0 ? (
                        <button
                            type="button"
                            onClick={() => {
                                setSigningConsent(draftConsents[0]);
                                setSigDataUrl('');
                            }}
                            className="rounded-lg border border-indigo-300 bg-indigo-50 px-3 py-1.5 text-xs font-semibold text-indigo-800 hover:bg-indigo-100"
                        >
                            Firma autógrafa en borrador ({draftConsents.length})
                        </button>
                    ) : (
                        safeConsents.length > 0 && (
                            <span className="text-[11px] text-slate-500">
                                Crea un consentimiento en borrador (sin marcar firma inmediata) para recabar firma autógrafa.
                            </span>
                        )
                    )}
                </div>

                <form
                    action={`/expediente/pacientes/${patientId}/adjuntos`}
                    method="post"
                    encType="multipart/form-data"
                    className="mt-4 grid gap-2.5 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-4"
                >
                    <select
                        name="category"
                        defaultValue="clinical_photo"
                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                    >
                        {Object.entries(CATEGORY_LABELS).map(([k, label]) => (
                            <option key={k} value={k}>
                                {label}
                            </option>
                        ))}
                    </select>
                    <input
                        name="title"
                        required
                        placeholder="Título (ej. Radiografía tórax, BH externa)"
                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                    />
                    <input
                        name="file"
                        type="file"
                        required
                        accept="image/jpeg,image/png,image/webp,application/pdf"
                        className="rounded-lg border border-slate-300 bg-white px-2 py-1.5 text-xs"
                    />
                    <button
                        type="submit"
                        className="rounded-lg bg-clinical-600 px-3.5 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                    >
                        Subir archivo (máx. 15 MB)
                    </button>
                </form>

                <div className="mt-4 space-y-2 text-xs">
                    {safeAtts.length === 0 ? (
                        <p className="text-slate-400">Sin archivos clínicos o resultados adjuntos aún.</p>
                    ) : (
                        safeAtts.map((a) => (
                            <div
                                key={a.id}
                                className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-100 px-3.5 py-2.5"
                            >
                                <div>
                                    <div className="font-semibold text-slate-900">
                                        {a.title}{' '}
                                        <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-medium text-slate-600">
                                            {CATEGORY_LABELS[a.category] ?? a.category}
                                        </span>
                                    </div>
                                    <div className="text-[11px] text-slate-500">
                                        {a.original_filename} · {fmtSize(a.size_bytes)} · SHA-256:{' '}
                                        <span className="font-mono">{a.sha256.slice(0, 12)}…</span>
                                    </div>
                                </div>
                                <a
                                    href={`/expediente/adjuntos/${a.id}`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="rounded-lg border border-clinical-300 bg-clinical-50 px-3 py-1 text-xs font-semibold text-clinical-800 hover:bg-clinical-100"
                                >
                                    Ver / Descargar
                                </a>
                            </div>
                        ))
                    )}
                </div>
            </section>

            {/* Modal de firma autógrafa digitalizada para consentimiento */}
            {signingConsent && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4">
                    <div className="w-full max-w-lg rounded-2xl bg-white p-6 shadow-xl">
                        <div className="flex items-start justify-between">
                            <div>
                                <h4 className="text-sm font-bold text-slate-900">
                                    Firma autógrafa digitalizada — {signingConsent.tipo}
                                </h4>
                                <p className="text-xs text-slate-500">
                                    Se sellará con marca de tiempo UTC y hash SHA-256 en el expediente.
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setSigningConsent(null)}
                                className="rounded px-2 py-1 text-xs text-slate-500 hover:bg-slate-100"
                            >
                                ✕
                            </button>
                        </div>

                        <Form
                            action={`/expediente/pacientes/${patientId}/consentimientos/${signingConsent.id}/firma-autografa`}
                            method="post"
                            onSuccess={() => setSigningConsent(null)}
                            className="mt-4 space-y-3"
                        >
                            {({ processing }) => (
                                <>
                                    {draftConsents.length > 1 && (
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Consentimiento en borrador a firmar
                                            </label>
                                            <select
                                                value={signingConsent.id}
                                                onChange={(e) => {
                                                    const found = draftConsents.find(
                                                        (c) => c.id === Number(e.target.value),
                                                    );
                                                    if (found) setSigningConsent(found);
                                                }}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                            >
                                                {draftConsents.map((c) => (
                                                    <option key={c.id} value={c.id}>
                                                        #{c.id} · {c.tipo} ({c.estado})
                                                    </option>
                                                ))}
                                            </select>
                                        </div>
                                    )}
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Nombre completo del firmante (paciente o representante legal)
                                        </label>
                                        <input
                                            name="signer_name"
                                            required
                                            defaultValue={patientName}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                        />
                                    </div>
                                    <SignaturePad onChange={setSigDataUrl} />
                                    <input type="hidden" name="signature_data_url" value={sigDataUrl} />
                                    <div className="flex justify-end gap-2 pt-2">
                                        <button
                                            type="button"
                                            onClick={() => setSigningConsent(null)}
                                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs text-slate-700"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing || !sigDataUrl}
                                            className="rounded-lg bg-indigo-600 px-4 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700 disabled:opacity-50"
                                        >
                                            {processing ? 'Guardando...' : 'Guardar firma digitalizada'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
        </div>
    );
}
