import { Form, Link } from '@inertiajs/react';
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

function formatPatientName(p: PatientSummary): string {
    return [p.nombres, p.apellidos].filter(Boolean).join(' ');
}

export default function ClinicalIndex({
    patients = [],
    notes = [],
    labOrders = [],
    admissions = [],
    pagination,
}: {
    patients?: PatientSummary[] | null;
    notes?: ClinicalNoteRecord[] | null;
    labOrders?: LabOrderRecord[] | null;
    admissions?: HospitalAdmission[] | null;
    pagination?: ClinicalPagination;
}) {
    const safePatients = patients ?? [];
    const safeNotes = notes ?? [];
    const safeLabOrders = labOrders ?? [];
    const safeAdmissions = admissions ?? [];
    const notesMeta = pagination?.notes;

    return (
        <ClinicalLayout title="Expediente Clínico, Laboratorio y Hospital">
            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex flex-wrap gap-2">
                        {safePatients.slice(0, 5).map((p) => (
                            <Link
                                key={p.id}
                                href={`/expediente/pacientes/${p.id}`}
                                className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:border-clinical-600 hover:text-clinical-700"
                            >
                                Expediente #{p.id} · {formatPatientName(p)}
                            </Link>
                        ))}
                    </div>
                    <Link
                        href="/expediente/firma-avanzada"
                        className="rounded-lg border border-clinical-600 px-3 py-1.5 text-xs font-semibold text-clinical-700 hover:bg-clinical-50"
                    >
                        Firma avanzada y jurídica
                    </Link>
                </div>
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
                </div>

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
