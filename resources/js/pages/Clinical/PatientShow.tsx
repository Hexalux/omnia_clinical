import { Form, Link } from '@inertiajs/react';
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
import SpecialtyTemplatesCard, { type SpecialtyRecordItem } from '../../components/SpecialtyTemplatesCard';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { ClinicalNoteRecord } from '../../types/api';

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
    storage_used_bytes = 0,
    storage_quota,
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
    storage_used_bytes?: number;
    storage_quota?: StorageQuotaData;
}) {
    const fullName = [patient.nombres, patient.apellidos].filter(Boolean).join(' ');
    const safeEncuentros = encuentros ?? [];
    const safeNotes = notes ?? [];
    const safeConsentimientos = consentimientos ?? [];
    const safeSignos = signos ?? [];

    return (
        <ClinicalLayout title={`Expediente · ${fullName}`}>
            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white p-5">
                    <div>
                        <h2 className="text-lg font-semibold text-slate-900">
                            #{patient.id} · {fullName}
                        </h2>
                        <p className="text-xs text-slate-500">
                            Sexo: {patient.sexo ?? 'O'} · Nacimiento: {patient.fecha_nacimiento ?? 'N/A'} · CURP:{' '}
                            {patient.has_curp ? 'Cifrada (OK)' : 'Pendiente'}
                        </p>
                    </div>
                    <div className="flex items-center gap-2">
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

                <div className="grid gap-6 lg:grid-cols-2">
                    {/* Antecedentes */}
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

                    {/* Demografía NOM-024 */}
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
                                        <input
                                            name="entidad_residencia_clave"
                                            defaultValue={patient.entidad_residencia_clave ?? ''}
                                            placeholder="Entidad (ej. 09)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="codigo_postal"
                                            defaultValue={patient.codigo_postal ?? ''}
                                            placeholder="CP (5 dígitos)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="derechohabiencia_clave"
                                            defaultValue={patient.derechohabiencia_clave ?? ''}
                                            placeholder="Derechohabiencia"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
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
                    </section>
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    {/* Signos vitales */}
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

                    {/* Consentimientos */}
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
                </div>

                <PatientClinicalExtras
                    patientId={patient.id}
                    patientName={fullName}
                    emergencyContact={emergency_contact}
                    medications={medications}
                    attachments={attachments}
                    consentimientos={safeConsentimientos}
                    storageUsedBytes={storage_used_bytes}
                    storageQuota={storage_quota}
                />

                <PatientPrescriptionsCard
                    patientId={patient.id}
                    patientPhone={patient.telefono}
                    prescriptions={prescriptions}
                />

                <SpecialtyTemplatesCard patientId={patient.id} records={specialty_records} />

                <PatientHospitalERTab
                    patientId={patient.id}
                    admissions={hospital_admissions}
                    urgencias={urgencias_episodes}
                    dischargeNotes={discharge_notes}
                />

                {/* Encuentros & Notas */}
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
        </ClinicalLayout>
    );
}
