import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type Asistencia = {
    id: number;
    empleado_id: number;
    fecha: string;
    entrada: string | null;
    salida: string | null;
    minutos_extra: number;
    estado: string;
    fuente: string;
};

type Empleado = { id: number; estado: string };

export default function FinanceChecador({
    asistencias = [],
    empleados = [],
}: {
    asistencias?: Asistencia[] | null;
    empleados?: Empleado[] | null;
}) {
    const safeAsistencias = asistencias ?? [];
    const safeEmps = empleados ?? [];

    return (
        <ClinicalLayout title="Checador de Asistencia, Horas Extra y Exportación STPS">
            <div className="space-y-6">
                <div className="flex flex-wrap justify-end gap-2">
                    <a
                        href="/checador/exportar-stps"
                        className="rounded-lg border border-clinical-600 px-3 py-1.5 text-xs font-semibold text-clinical-700 hover:bg-clinical-50"
                    >
                        Exportar CSV STPS
                    </a>
                    <Link href="/rrhh" className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white">
                        Volver a RRHH
                    </Link>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-sm font-semibold text-slate-900">Registrar marcaje</h2>
                        <Form action="/checador/marcaje" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <select
                                        name="empleado_id"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    >
                                        <option value="">Selecciona empleado</option>
                                        {safeEmps.map((e) => (
                                            <option key={e.id} value={e.id}>
                                                Empleado #{e.id} ({e.estado})
                                            </option>
                                        ))}
                                    </select>
                                    <select
                                        name="tipo"
                                        defaultValue="entrada"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    >
                                        <option value="entrada">Entrada</option>
                                        <option value="salida">Salida</option>
                                    </select>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                    >
                                        Registrar marcaje
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6 lg:col-span-2">
                        <h2 className="text-sm font-semibold text-slate-900">
                            Bitácora de asistencias ({safeAsistencias.length})
                        </h2>
                        <div className="mt-4 space-y-2 text-xs">
                            {safeAsistencias.map((a) => (
                                <div key={a.id} className="flex justify-between rounded-lg border border-slate-100 p-2.5">
                                    <span>
                                        Empleado #{a.empleado_id} · {a.fecha} ({a.estado})
                                    </span>
                                    <span className="font-mono text-slate-600">
                                        Extra: {a.minutos_extra}m · {a.fuente}
                                    </span>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
