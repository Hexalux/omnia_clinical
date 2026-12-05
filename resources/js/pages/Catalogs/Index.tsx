import { Form } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type CatalogItem = {
    id: number;
    category: string;
    code: string;
    name: string;
    price_cents: number;
    is_active: boolean;
};

type Branch = {
    id: number;
    name: string;
    code: string;
};

export default function CatalogsIndex({
    items,
    branches,
}: {
    items: CatalogItem[];
    branches: Branch[];
}) {
    return (
        <ClinicalLayout title="Catálogos y Sucursales">
            <div className="grid gap-6 lg:grid-cols-3">
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">Nuevo servicio</h2>
                    <Form action="/catalogos" method="post" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Categoría</label>
                                    <input
                                        name="category"
                                        required
                                        defaultValue="consulta"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Código</label>
                                    <input
                                        name="code"
                                        required
                                        placeholder="CONS-001"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm font-mono"
                                    />
                                    {errors.code && <p className="mt-1 text-xs text-red-600">{errors.code}</p>}
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Nombre</label>
                                    <input
                                        name="name"
                                        required
                                        placeholder="Consulta Medicina General"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Precio (centavos MXN)
                                    </label>
                                    <input
                                        name="price_cents"
                                        type="number"
                                        min={0}
                                        defaultValue={60000}
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    {processing ? 'Guardando...' : 'Agregar al catálogo'}
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="space-y-6 lg:col-span-2">
                    <div className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Catálogo de servicios ({items.length})
                        </h2>
                        <div className="mt-4 divide-y divide-slate-100">
                            {items.length === 0 ? (
                                <p className="py-6 text-sm text-slate-400">Sin servicios registrados.</p>
                            ) : (
                                items.map((item) => (
                                    <div key={item.id} className="flex items-center justify-between py-2.5">
                                        <div>
                                            <p className="text-sm font-medium text-slate-900">{item.name}</p>
                                            <p className="font-mono text-xs text-slate-500">
                                                {item.code} · {item.category}
                                            </p>
                                        </div>
                                        <span className="font-mono text-sm font-semibold text-slate-800">
                                            ${(item.price_cents / 100).toFixed(2)}
                                        </span>
                                    </div>
                                ))
                            )}
                        </div>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Sucursales ({branches.length})
                        </h2>
                        <div className="mt-3 flex flex-wrap gap-2">
                            {branches.length === 0 ? (
                                <p className="text-sm text-slate-400">Matriz principal activa.</p>
                            ) : (
                                branches.map((b) => (
                                    <span
                                        key={b.id}
                                        className="rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-medium text-slate-700"
                                    >
                                        {b.code} · {b.name}
                                    </span>
                                ))
                            )}
                        </div>
                    </div>
                </section>
            </div>
        </ClinicalLayout>
    );
}
