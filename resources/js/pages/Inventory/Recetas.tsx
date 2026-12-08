import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type RecetaSolicitud = {
    id: string;
    nota_id: number;
    nota_version: number;
    nota_hash: string;
    folio: string;
    enviada_en: string;
};

type RecetaEntrega = {
    id: string;
    partida: number;
    cantidad: number;
    tipo: string;
    motivo: string;
    ocurrido_en: string;
};

type RecetaCierre = {
    id: string;
    tipo: string;
    motivo: string;
    ocurrido_en: string;
};

type Almacen = {
    id: number;
    nombre: string;
};

export default function InventoryRecetas({
    recetas = [],
    selected = null,
    entregas = [],
    cierre = null,
    almacenes = [],
}: {
    recetas?: RecetaSolicitud[] | null;
    selected?: RecetaSolicitud | null;
    entregas?: RecetaEntrega[] | null;
    cierre?: RecetaCierre | null;
    almacenes?: Almacen[] | null;
}) {
    const safeRecetas = recetas ?? [];
    const safeEntregas = entregas ?? [];
    const safeAlmacenes = almacenes ?? [];

    return (
        <ClinicalLayout title="Recetas Electrónicas y Entregas">
            <div className="space-y-6">
                <div className="flex justify-end">
                    <Link
                        href="/inventario/existencias"
                        className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white"
                    >
                        Volver a Inventario
                    </Link>
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Solicitudes de receta ({safeRecetas.length})
                        </h2>
                        <div className="mt-4 divide-y divide-slate-100">
                            {safeRecetas.length === 0 ? (
                                <p className="py-6 text-sm text-slate-400">Sin recetas enviadas a farmacia.</p>
                            ) : (
                                safeRecetas.map((r) => (
                                    <div key={r.id} className="flex items-center justify-between py-3 text-sm">
                                        <div>
                                            <Link
                                                href={`/inventario/recetas/${r.folio}`}
                                                className="font-mono font-semibold text-clinical-700 hover:underline"
                                            >
                                                {r.folio}
                                            </Link>
                                            <p className="text-xs text-slate-500">
                                                Nota #{r.nota_id} (v{r.nota_version}) · {r.enviada_en}
                                            </p>
                                        </div>
                                        <a
                                            href={`/inventario/recetas/${r.folio}/imprimir`}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                        >
                                            Imprimir
                                        </a>
                                    </div>
                                ))
                            )}
                        </div>
                    </section>

                    {selected && (
                        <section className="rounded-2xl border border-slate-200 bg-white p-6">
                            <h2 className="text-base font-semibold text-slate-900">
                                Detalle receta {selected.folio}
                            </h2>
                            {cierre ? (
                                <p className="mt-3 rounded-lg border border-amber-200 bg-amber-50 p-3 text-xs text-amber-800">
                                    Receta cerrada ({cierre.tipo}): {cierre.motivo}
                                </p>
                            ) : (
                                <Form
                                    action={`/inventario/recetas/${selected.folio}/entregas`}
                                    method="post"
                                    className="mt-4 space-y-3"
                                >
                                    {({ processing }) => (
                                        <>
                                            <select
                                                name="almacen_id"
                                                required
                                                className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            >
                                                <option value="">Selecciona almacén</option>
                                                {safeAlmacenes.map((a) => (
                                                    <option key={a.id} value={a.id}>
                                                        {a.nombre}
                                                    </option>
                                                ))}
                                            </select>
                                            <input
                                                name="cantidad"
                                                type="number"
                                                min={1}
                                                defaultValue={1}
                                                required
                                                className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                            >
                                                Registrar entrega
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            <div className="mt-4 space-y-2 text-xs">
                                {safeEntregas.map((e) => (
                                    <div key={e.id} className="rounded-lg border border-slate-100 p-2.5">
                                        <span className="font-semibold">{e.tipo}</span> · Cant: {e.cantidad} ·{' '}
                                        {e.motivo}
                                    </div>
                                ))}
                            </div>
                        </section>
                    )}
                </div>
            </div>
        </ClinicalLayout>
    );
}
