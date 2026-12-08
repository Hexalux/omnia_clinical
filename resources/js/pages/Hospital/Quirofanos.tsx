import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type QuirofanoCaso = {
    id: number;
    paciente_id: number;
    sala: string | null;
    procedimiento: string;
    estado: string;
};

type CuentaPaciente = {
    id: number;
    paciente_id: number;
    saldo: number;
    estado: string;
    categoria: string;
};

type Interconsulta = {
    id: number;
    paciente_id: number;
    especialidad: string;
    prioridad: string;
    estado: string;
    motivo: string;
};

export default function HospitalQuirofanos({
    casos = [],
    cuentas = [],
    interconsultas = [],
}: {
    casos?: QuirofanoCaso[] | null;
    cuentas?: CuentaPaciente[] | null;
    interconsultas?: Interconsulta[] | null;
}) {
    const safeCasos = casos ?? [];
    const safeCuentas = cuentas ?? [];
    const safeInterconsultas = interconsultas ?? [];

    return (
        <ClinicalLayout title="Quirófanos, Cuentas Hospitalarias e Interconsultas">
            <div className="space-y-6">
                <div className="flex justify-end">
                    <Link
                        href="/hospital"
                        className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white"
                    >
                        Volver a Hospitalización
                    </Link>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Quirófanos ({safeCasos.length})
                        </h2>
                        <Form action="/quirofanos/casos" method="post" className="mt-4 space-y-2.5">
                            {({ processing }) => (
                                <>
                                    <input
                                        name="paciente_id"
                                        type="number"
                                        min={1}
                                        required
                                        placeholder="ID Paciente"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <input
                                        name="sala"
                                        placeholder="Sala (ej. QX-1)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <input
                                        name="procedimiento"
                                        required
                                        placeholder="Procedimiento quirúrgico"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                    >
                                        Programar cirugía
                                    </button>
                                </>
                            )}
                        </Form>
                        <div className="mt-4 space-y-2 text-xs">
                            {safeCasos.map((c) => (
                                <div key={c.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <p className="font-semibold">
                                        {c.sala ?? 'QX'} · {c.procedimiento}
                                    </p>
                                    <p className="text-slate-500">
                                        Paciente #{c.paciente_id} · {c.estado}
                                    </p>
                                </div>
                            ))}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Cuentas de paciente ({safeCuentas.length})
                        </h2>
                        <div className="mt-4 space-y-2 text-xs">
                            {safeCuentas.length === 0 ? (
                                <p className="text-slate-400">Sin cuentas abiertas.</p>
                            ) : (
                                safeCuentas.map((cta) => (
                                    <div key={cta.id} className="flex items-center justify-between rounded-lg border border-slate-100 p-2.5">
                                        <div>
                                            <p className="font-semibold">
                                                Cuenta #{cta.id} · Paciente #{cta.paciente_id}
                                            </p>
                                            <p className="text-slate-500">
                                                {cta.estado} · Saldo: ${Number(cta.saldo ?? 0).toFixed(2)}
                                            </p>
                                        </div>
                                        <a
                                            href={`/hospital/cuentas/${cta.id}/imprimir`}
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

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Interconsultas ({safeInterconsultas.length})
                        </h2>
                        <div className="mt-4 space-y-2 text-xs">
                            {safeInterconsultas.length === 0 ? (
                                <p className="text-slate-400">Sin interconsultas activas.</p>
                            ) : (
                                safeInterconsultas.map((ic) => (
                                    <div key={ic.id} className="rounded-lg border border-slate-100 p-2.5">
                                        <p className="font-semibold">
                                            {ic.especialidad} ({ic.estado})
                                        </p>
                                        <p className="text-slate-500">
                                            Paciente #{ic.paciente_id} · {ic.motivo}
                                        </p>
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
