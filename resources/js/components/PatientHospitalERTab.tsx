import { Form, Link } from '@inertiajs/react';
import DgisCatalogAutocomplete from './DgisCatalogAutocomplete';

export type PatientAdmissionItem = {
    id: number;
    cama_id: number | null;
    estado: string;
    ingreso_en: string | null;
    alta_en: string | null;
    resumen_alta: string | null;
};

export type PatientUrgenciaItem = {
    id: number;
    prioridad: string;
    estado: string;
    motivo: string | null;
    observaciones: string | null;
    created_at: string;
};

export type DischargeNoteItem = {
    id: number;
    admision_id: number | null;
    folio: string;
    fecha_ingreso: string;
    fecha_egreso: string;
    motivo_egreso: string;
    diagnostico_ingreso_cie10: string | null;
    diagnostico_final_cie10: string;
    resumen_evolucion: string;
    pronostico: string;
    signature_hash: string;
};

const MOTIVO_LABELS: Record<string, string> = {
    mejoria: 'Mejoría clínica',
    maximo_beneficio: 'Máximo beneficio',
    traslado: 'Traslado a otra unidad',
    alta_voluntaria: 'Alta voluntaria',
    defuncion: 'Defunción',
};

export default function PatientHospitalERTab({
    patientId,
    admissions = [],
    urgencias = [],
    dischargeNotes = [],
}: {
    patientId: number;
    admissions?: PatientAdmissionItem[] | null;
    urgencias?: PatientUrgenciaItem[] | null;
    dischargeNotes?: DischargeNoteItem[] | null;
}) {
    const safeAdm = admissions ?? [];
    const safeUrg = urgencias ?? [];
    const safeNotes = dischargeNotes ?? [];
    const activeAdmissions = safeAdm.filter((a) => a.estado === 'activa');

    return (
        <div className="space-y-6">
            <div className="grid gap-6 lg:grid-cols-2">
                {/* Estancias Hospitalarias */}
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <div className="flex items-center justify-between gap-2">
                        <div>
                            <h3 className="text-base font-semibold text-slate-900">
                                Hospitalización ({safeAdm.length})
                            </h3>
                            <p className="text-xs text-slate-500">
                                Historial intrahospitalario concatenado al expediente clínico (NOM-004)
                            </p>
                        </div>
                        <Link
                            href="/hospital"
                            className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Ir a Hospital →
                        </Link>
                    </div>
                    <div className="mt-4 space-y-2.5 text-xs">
                        {safeAdm.length === 0 ? (
                            <p className="text-slate-400">Sin estancias hospitalarias registradas para este paciente.</p>
                        ) : (
                            safeAdm.map((a) => (
                                <div key={a.id} className="rounded-xl border border-slate-200 p-3">
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="font-semibold text-slate-900">
                                            Admisión #{a.id} · Cama #{a.cama_id ?? '—'}
                                        </span>
                                        <span
                                            className={`rounded-full px-2 py-0.5 text-[10px] font-bold uppercase ${
                                                a.estado === 'activa'
                                                    ? 'bg-emerald-50 text-emerald-700'
                                                    : 'bg-slate-100 text-slate-600'
                                            }`}
                                        >
                                            {a.estado}
                                        </span>
                                    </div>
                                    <div className="mt-1 text-slate-600">
                                        Ingreso: {a.ingreso_en ? new Date(a.ingreso_en).toLocaleString('es-MX') : '—'}
                                        {a.alta_en ? ` · Alta: ${new Date(a.alta_en).toLocaleString('es-MX')}` : ''}
                                    </div>
                                    {a.resumen_alta && <div className="mt-1 text-slate-500">{a.resumen_alta}</div>}
                                </div>
                            ))
                        )}
                    </div>
                </section>

                {/* Urgencias */}
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <div className="flex items-center justify-between gap-2">
                        <div>
                            <h3 className="text-base font-semibold text-slate-900">
                                Urgencias / Triage ({safeUrg.length})
                            </h3>
                            <p className="text-xs text-slate-500">
                                Atención de urgencias integrada en orden cronológico (NOM-027 / NOM-004)
                            </p>
                        </div>
                    </div>
                    <div className="mt-4 space-y-2.5 text-xs">
                        {safeUrg.length === 0 ? (
                            <p className="text-slate-400">Sin episodios de urgencias registrados.</p>
                        ) : (
                            safeUrg.map((u) => (
                                <div key={u.id} className="rounded-xl border border-slate-200 p-3">
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="font-semibold text-slate-900">
                                            Urgencia #{u.id} · Prioridad {u.prioridad}
                                        </span>
                                        <span className="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-semibold text-slate-700">
                                            {u.estado}
                                        </span>
                                    </div>
                                    <div className="mt-1 text-slate-600">{u.motivo ?? 'Sin motivo'}</div>
                                    {u.observaciones && (
                                        <div className="mt-1 text-slate-500">Obs.: {u.observaciones}</div>
                                    )}
                                    <div className="mt-1 text-[11px] text-slate-400">
                                        {new Date(u.created_at).toLocaleString('es-MX')}
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </section>
            </div>

            {/* Formato Oficial de Alta / Nota de Egreso NOM-004 (Numeral 8.9) */}
            <section className="rounded-2xl border border-slate-200 bg-white p-6">
                <h3 className="text-base font-semibold text-slate-900">
                    Formato Oficial de Alta / Nota de Egreso Hospitalario (NOM-004 Numeral 8.9)
                </h3>
                <p className="mt-0.5 text-xs text-slate-500">
                    Se guarda de forma secuencial e inmutable con sello SHA-256 y puede liberar automáticamente la cama
                    de la admisión activa.
                </p>

                <Form
                    action={`/expediente/pacientes/${patientId}/egresos-hospitalarios`}
                    method="post"
                    className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3"
                >
                    {({ processing, errors }) => (
                        <>
                            <select
                                name="admision_id"
                                defaultValue={activeAdmissions[0] ? String(activeAdmissions[0].id) : ''}
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            >
                                <option value="">Admisión vinculada (opcional)</option>
                                {safeAdm.map((a) => (
                                    <option key={a.id} value={a.id}>
                                        Adm #{a.id} ({a.estado})
                                    </option>
                                ))}
                            </select>
                            <select
                                name="motivo_egreso"
                                required
                                defaultValue="mejoria"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            >
                                {Object.entries(MOTIVO_LABELS).map(([k, label]) => (
                                    <option key={k} value={k}>
                                        Motivo: {label}
                                    </option>
                                ))}
                            </select>
                            <input
                                name="medico_cedula"
                                placeholder="Cédula profesional del médico"
                                className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                            />
                            <input
                                name="fecha_ingreso"
                                type="datetime-local"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <DgisCatalogAutocomplete
                                name="diagnostico_ingreso_cie10"
                                catalog="cie10"
                                placeholder="Diagnóstico de ingreso (buscar CIE-10)"
                                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <DgisCatalogAutocomplete
                                name="diagnostico_final_cie10"
                                catalog="cie10"
                                required
                                placeholder="Diagnóstico final (buscar CIE-10) *"
                                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <textarea
                                name="resumen_evolucion"
                                required
                                rows={2}
                                placeholder="Resumen de evolución y estado actual *"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs sm:col-span-2 lg:col-span-3"
                            />
                            <textarea
                                name="manejo_intrahospitalario"
                                required
                                rows={2}
                                placeholder="Manejo durante la estancia hospitalaria (procedimientos, medicamentos, equipos) *"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs sm:col-span-2 lg:col-span-3"
                            />
                            <textarea
                                name="plan_egreso_tratamiento"
                                required
                                rows={2}
                                placeholder="Plan de manejo y tratamiento al egreso *"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs lg:col-span-2"
                            />
                            <textarea
                                name="problemas_pendientes"
                                rows={2}
                                placeholder="Problemas clínicos pendientes (opcional)"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <textarea
                                name="recomendaciones_vigilancia"
                                rows={2}
                                placeholder="Recomendaciones de vigilancia ambulatoria y signos de alarma"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs lg:col-span-2"
                            />
                            <input
                                name="pronostico"
                                required
                                placeholder="Pronóstico (ej. Bueno para la vida y la función) *"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <label className="flex items-center gap-2 text-xs text-slate-700 sm:col-span-2 lg:col-span-3">
                                <input type="checkbox" name="cerrar_admision" value="1" defaultChecked />
                                Marcar alta hospitalaria y liberar cama automáticamente si hay admisión activa vinculada
                            </label>
                            {errors.diagnostico_final_cie10 && (
                                <p className="text-xs text-rose-600 sm:col-span-2 lg:col-span-3">
                                    {errors.diagnostico_final_cie10}
                                </p>
                            )}
                            {errors.cerrar_admision && (
                                <p className="text-xs text-rose-600 sm:col-span-2 lg:col-span-3">
                                    {errors.cerrar_admision}
                                </p>
                            )}
                            <div className="sm:col-span-2 lg:col-span-3">
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    Emitir Nota de Egreso / Alta NOM-004
                                </button>
                            </div>
                        </>
                    )}
                </Form>

                {safeNotes.length > 0 && (
                    <div className="mt-5 space-y-2.5 border-t border-slate-100 pt-4 text-xs">
                        {safeNotes.map((n) => (
                            <div
                                key={n.id}
                                className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3"
                            >
                                <div>
                                    <div className="font-semibold text-slate-900">
                                        <span className="font-mono">{n.folio}</span> ·{' '}
                                        {MOTIVO_LABELS[n.motivo_egreso] ?? n.motivo_egreso} · CIE-10:{' '}
                                        {n.diagnostico_final_cie10}
                                    </div>
                                    <div className="text-slate-500">
                                        Egreso: {new Date(n.fecha_egreso).toLocaleString('es-MX')} · Pronóstico:{' '}
                                        {n.pronostico} · SHA-256:{' '}
                                        <span className="font-mono">{n.signature_hash.slice(0, 12)}…</span>
                                    </div>
                                </div>
                                <a
                                    href={`/expediente/egresos-hospitalarios/${n.id}/imprimir`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 font-semibold text-slate-700 hover:bg-slate-50"
                                >
                                    Imprimir Alta NOM-004
                                </a>
                            </div>
                        ))}
                    </div>
                )}
            </section>
        </div>
    );
}
