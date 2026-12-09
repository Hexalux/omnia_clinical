import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type Estudio = { id: number; codigo: string; nombre: string; area: string; precio_base: number };
type Proveedor = { id: number; nombre: string; rfc: string | null; sla_entrega_horas: number };
type Convenio = { id: number; proveedor_id: number; estudio_id: number; costo_pactado: number };
type Muestra = { id: number; orden_id: number; codigo_etiqueta: string; muestra_tipo: string; estado: string };

export default function ClinicalLaboratory({
    estudios = [],
    proveedores = [],
    convenios = [],
    muestras = [],
}: {
    estudios?: Estudio[] | null;
    proveedores?: Proveedor[] | null;
    convenios?: Convenio[] | null;
    muestras?: Muestra[] | null;
}) {
    const safeEstudios = estudios ?? [];
    const safeProveedores = proveedores ?? [];
    const safeConvenios = convenios ?? [];
    const safeMuestras = muestras ?? [];

    return (
        <ClinicalLayout title="Laboratorio Clínico, Muestras y Maquila">
            <div className="space-y-6">
                <div className="flex justify-end">
                    <Link href="/expediente" className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white">
                        Volver al expediente
                    </Link>
                </div>
                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-sm font-semibold text-slate-900">
                            Catálogo de estudios ({safeEstudios.length})
                        </h2>
                        <Form action="/laboratorio/estudios" method="post" className="mt-3 space-y-2">
                            {({ processing }) => (
                                <>
                                    <input
                                        name="codigo"
                                        required
                                        placeholder="Código (ej. BH-01)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                    />
                                    <input
                                        name="nombre"
                                        required
                                        placeholder="Biometría Hemática"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white"
                                    >
                                        Agregar estudio
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-sm font-semibold text-slate-900">
                            Proveedores / Maquila ({safeProveedores.length})
                        </h2>
                        <p className="mt-2 text-xs text-slate-500">Convenios vigentes: {safeConvenios.length}</p>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeProveedores.map((p) => (
                                <div key={p.id} className="rounded-lg border border-slate-100 p-2">
                                    <span className="font-semibold">{p.nombre}</span> (SLA {p.sla_entrega_horas}h)
                                </div>
                            ))}
                        </div>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-sm font-semibold text-slate-900">Muestras ({safeMuestras.length})</h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeMuestras.map((m) => (
                                <div key={m.id} className="flex justify-between rounded-lg border border-slate-100 p-2">
                                    <span className="font-mono">{m.codigo_etiqueta}</span>
                                    <span className="rounded bg-slate-100 px-2 py-0.5">{m.estado}</span>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
