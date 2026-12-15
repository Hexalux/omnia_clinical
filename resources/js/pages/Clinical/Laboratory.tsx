import { Form, Link, usePage } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Estudio = { id: number; codigo: string; nombre: string; area: string; precio_base: number };
type Proveedor = { id: number; nombre: string; rfc: string | null; sla_entrega_horas: number };
type Convenio = { id: number; proveedor_id: number; estudio_id: number; costo_pactado: number };
type Muestra = { id: number; orden_id: number; codigo_etiqueta: string; muestra_tipo: string; estado: string };
type LabOrden = { id: number; folio: string | null; paciente_id: number; prioridad: string | null; estado: string };

export default function ClinicalLaboratory({
    estudios = [],
    proveedores = [],
    convenios = [],
    muestras = [],
    ordenes = [],
}: {
    estudios?: Estudio[] | null;
    proveedores?: Proveedor[] | null;
    convenios?: Convenio[] | null;
    muestras?: Muestra[] | null;
    ordenes?: LabOrden[] | null;
}) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast =
        (typeof flash?.toast === 'string' && flash.toast) ||
        (typeof page.props.status === 'string' && page.props.status) ||
        null;

    const safeEstudios = estudios ?? [];
    const safeProveedores = proveedores ?? [];
    const safeConvenios = convenios ?? [];
    const safeMuestras = muestras ?? [];
    const safeOrdenes = ordenes ?? [];

    return (
        <ClinicalLayout title="Laboratorio Clínico, Muestras y Maquila">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                        {toast}
                    </div>
                )}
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

                {/* Órdenes de laboratorio: carga de PDF / imágenes de resultados (propio y externo) */}
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-sm font-semibold text-slate-900">
                        Órdenes de laboratorio y carga de resultados PDF / Imagen ({safeOrdenes.length})
                    </h2>
                    <p className="mt-1 text-xs text-slate-500">
                        Adjunta resultados de laboratorio propio, maquila externa o imagenología directamente a cada orden; quedan visibles automáticamente en el expediente del paciente.
                    </p>
                    <div className="mt-4 space-y-3">
                        {safeOrdenes.length === 0 ? (
                            <p className="text-xs text-slate-400">Sin órdenes de laboratorio registradas.</p>
                        ) : (
                            safeOrdenes.map((o) => (
                                <form
                                    key={o.id}
                                    action={`/laboratorio/ordenes/${o.id}/adjuntos`}
                                    method="post"
                                    encType="multipart/form-data"
                                    className="grid items-center gap-2 rounded-xl border border-slate-200 bg-slate-50/50 p-3 text-xs sm:grid-cols-5"
                                >
                                    <div>
                                        <div className="font-semibold text-slate-900">
                                            Orden #{o.id} {o.folio ? `· ${o.folio}` : ''}
                                        </div>
                                        <div className="text-[11px] text-slate-500">
                                            Paciente #{o.paciente_id} · {o.estado}
                                        </div>
                                    </div>
                                    <select
                                        name="category"
                                        defaultValue="lab_own"
                                        className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                    >
                                        <option value="lab_own">Laboratorio propio</option>
                                        <option value="lab_external">Laboratorio externo</option>
                                        <option value="radiology_imaging">Radiografía / Imagen</option>
                                    </select>
                                    <input
                                        name="title"
                                        required
                                        placeholder="Título del resultado"
                                        className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                    />
                                    <input
                                        name="file"
                                        type="file"
                                        required
                                        accept="application/pdf,image/jpeg,image/png,image/webp"
                                        className="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs"
                                    />
                                    <button
                                        type="submit"
                                        className="rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                    >
                                        Subir resultado
                                    </button>
                                </form>
                            ))
                        )}
                    </div>
                </section>
            </div>
        </ClinicalLayout>
    );
}
