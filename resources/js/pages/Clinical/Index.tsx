import { Form } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type Patient = {
    id: number;
    full_name: string;
    phone: string | null;
    allergies: string | null;
};

type ClinicalNote = {
    id: number;
    patient_id: number;
    note_type: string;
    content: string;
    version: number;
    amendment_of_id: number | null;
    signed_at: string | null;
    signature_hash: string | null;
};

type LabOrder = {
    id: number;
    patient_id: number;
    study_code: string;
    study_name: string;
    status: string;
};

type HospitalAdmission = {
    id: number;
    patient_id: number;
    bed_code: string;
    status: string;
    diagnosis: string | null;
};

export default function ClinicalIndex({
    patients,
    notes,
    labOrders,
    admissions,
}: {
    patients: Patient[];
    notes: ClinicalNote[];
    labOrders: LabOrder[];
    admissions: HospitalAdmission[];
}) {
    return (
        <ClinicalLayout title="Expediente Clínico, Laboratorio y Hospital">
            <div className="space-y-6">
                <div className="grid gap-6 lg:grid-cols-2">
                    {/* Register patient */}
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
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="curp"
                                            placeholder="CURP (se cifra en BD)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="phone"
                                            placeholder="Teléfono"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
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

                    {/* New clinical note */}
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Nueva nota clínica</h2>
                        <Form action="/expediente/notas" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <select
                                            name="patient_id"
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        >
                                            <option value="">Selecciona paciente</option>
                                            {patients.map((p) => (
                                                <option key={p.id} value={p.id}>
                                                    #{p.id} · {p.full_name}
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
                </div>

                {/* Notes list */}
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">
                        Notas clínicas ({notes.length})
                    </h2>
                    <div className="mt-4 divide-y divide-slate-100">
                        {notes.length === 0 ? (
                            <p className="py-6 text-sm text-slate-400">Sin notas registradas.</p>
                        ) : (
                            notes.map((n) => (
                                <div key={n.id} className="flex flex-wrap items-start justify-between gap-3 py-3">
                                    <div>
                                        <div className="flex items-center gap-2">
                                            <span className="text-sm font-semibold text-slate-900">
                                                Paciente #{n.patient_id} · {n.note_type} (v{n.version})
                                            </span>
                                            <span
                                                className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                                                    n.signed_at
                                                        ? 'bg-emerald-100 text-emerald-800'
                                                        : 'bg-amber-100 text-amber-800'
                                                }`}
                                            >
                                                {n.signed_at ? 'Firmada (inmutable)' : 'Borrador'}
                                            </span>
                                        </div>
                                        <p className="mt-1 text-sm text-slate-700">{n.content}</p>
                                    </div>
                                    {!n.signed_at && (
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
                            ))
                        )}
                    </div>
                </section>

                {/* Lab & Hospital summary */}
                <div className="grid gap-6 md:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Órdenes de laboratorio ({labOrders.length})
                        </h2>
                        <div className="mt-3 space-y-2">
                            {labOrders.length === 0 ? (
                                <p className="text-sm text-slate-400">Sin órdenes activas.</p>
                            ) : (
                                labOrders.map((l) => (
                                    <div key={l.id} className="rounded-lg border border-slate-100 p-3 text-sm">
                                        <span className="font-mono text-xs text-slate-500">{l.study_code}</span> ·{' '}
                                        {l.study_name} ({l.status})
                                    </div>
                                ))
                            )}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Ingresos hospitalarios ({admissions.length})
                        </h2>
                        <div className="mt-3 space-y-2">
                            {admissions.length === 0 ? (
                                <p className="text-sm text-slate-400">Sin pacientes hospitalizados.</p>
                            ) : (
                                admissions.map((a) => (
                                    <div key={a.id} className="rounded-lg border border-slate-100 p-3 text-sm">
                                        Cama <span className="font-mono font-semibold">{a.bed_code}</span> · Paciente #
                                        {a.patient_id} ({a.status})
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
