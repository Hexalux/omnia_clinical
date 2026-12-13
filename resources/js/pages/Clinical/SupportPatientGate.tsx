import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

export default function SupportPatientGate({
    paciente_id,
    masked_name,
}: {
    paciente_id: number;
    masked_name: string;
}) {
    return (
        <ClinicalLayout title="Acceso Protegido a Expediente Clínico">
            <div className="mx-auto max-w-lg rounded-2xl border border-amber-200 bg-white p-6 shadow-sm space-y-4">
                <div className="flex items-center gap-3">
                    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-amber-100 text-amber-800 font-bold text-sm">
                        PHI
                    </div>
                    <div>
                        <h1 className="text-base font-semibold text-slate-900">
                            Motivo obligatorio para abrir expediente #{paciente_id}
                        </h1>
                        <p className="text-xs text-slate-500">
                            Paciente: <strong>{masked_name}</strong> · Cumplimiento NOM-004-SSA3-2012 / NOM-024-SSA3-2012
                        </p>
                    </div>
                </div>

                <p className="rounded-xl bg-amber-50 border border-amber-200 p-3 text-xs text-amber-950 leading-relaxed">
                    En <strong>modo soporte</strong> los datos de pacientes se muestran enmascarados por defecto. Para
                    consultar el expediente clínico completo debes indicar el motivo técnico o número de ticket que
                    justifica este acceso. Tu identidad, IP, fecha y motivo quedarán registrados de forma permanente en
                    la bitácora visible para la clínica.
                </p>

                <Form action="/soporte/expediente-acceso" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input type="hidden" name="paciente_id" value={paciente_id} />
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Motivo específico de acceso a este expediente
                                </label>
                                <textarea
                                    name="reason"
                                    required
                                    minLength={8}
                                    rows={3}
                                    placeholder="Ej. Ticket #402: verificar error reportado al guardar signos vitales en este expediente."
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.reason && <p className="mt-1 text-xs text-rose-600">{errors.reason}</p>}
                            </div>
                            <div className="flex items-center justify-between gap-2 pt-1">
                                <Link
                                    href="/expediente"
                                    className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    Volver al listado
                                </Link>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    {processing ? 'Registrando acceso...' : 'Registrar motivo y abrir expediente'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </ClinicalLayout>
    );
}
