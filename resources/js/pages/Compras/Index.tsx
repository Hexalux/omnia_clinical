import { Form, usePage } from '@inertiajs/react';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Proveedor = { id: number; razon_social: string; nombre_comercial: string | null; rfc: string | null; activo: boolean };
type CompraOrden = { id: number; folio: string | null; proveedor_id: number; estado: string; total: number };
type Articulo = { id: number; clave: string; nombre: string; categoria: string | null; precio_venta: number; activo: boolean };

type Props = {
    proveedores: Proveedor[];
    ordenes: CompraOrden[];
    articulos: Articulo[];
};

const mxn = (n: number) =>
    new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(n ?? 0);

export default function ComprasIndex({ proveedores = [], ordenes = [], articulos = [] }: Props) {
    const page = usePage<SharedProps>();
    const toast = (page as unknown as { flash?: { toast?: unknown } }).flash?.toast;

    return (
        <ClinicalLayout title="Compras y Almacén General">
            <div className="space-y-6">
                {typeof toast === 'string' && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-3">
                    <StatCard label="Proveedores Activos" value={proveedores.length} tone="clinical" />
                    <StatCard label="Órdenes de Compra" value={ordenes.length} tone="amber" />
                    <StatCard label="Artículos Almacén General" value={articulos.length} tone="emerald" />
                </section>

                <div className="grid gap-6 lg:grid-cols-2">
                    <SectionCard title="Proveedores de Compras" subtitle="Catálogo por clínica bajo RLS omnia_app">
                        <Form action="/compras/proveedores" method="post" className="mb-4 grid gap-2 sm:grid-cols-3">
                            <input name="razon_social" required placeholder="Razón social" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm" />
                            <input name="rfc" placeholder="RFC (opcional)" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm uppercase" />
                            <button type="submit" className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700">
                                + Proveedor
                            </button>
                        </Form>
                        {proveedores.length > 0 ? (
                            <div className="space-y-2">
                                {proveedores.map((p) => (
                                    <div key={p.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-medium text-slate-900">{p.razon_social}</div>
                                            <div className="text-xs text-slate-500">RFC: {p.rfc ?? '—'}</div>
                                        </div>
                                        <StatusPill label={p.activo ? 'activo' : 'inactivo'} variant={p.activo ? 'emerald' : 'slate'} />
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin proveedores registrados." />
                        )}
                    </SectionCard>

                    <SectionCard title="Órdenes de Compra" subtitle="Recepción controlada con protección contra doble recepción">
                        {ordenes.length > 0 ? (
                            <div className="space-y-2">
                                {ordenes.map((o) => (
                                    <div key={o.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-mono font-medium text-slate-900">{o.folio ?? `OC-${o.id}`}</div>
                                            <div className="text-xs text-slate-500">Proveedor #{o.proveedor_id} · Total {mxn(o.total)}</div>
                                        </div>
                                        {o.estado !== 'recibida' ? (
                                            <Form action={`/compras/ordenes/${o.id}/recibir`} method="post">
                                                <button type="submit" className="rounded-lg border border-emerald-300 bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100">
                                                    Recibir
                                                </button>
                                            </Form>
                                        ) : (
                                            <StatusPill label="recibida" variant="emerald" />
                                        )}
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin órdenes de compra registradas." />
                        )}
                    </SectionCard>
                </div>

                <SectionCard title="Almacén General" subtitle="Insumos no farmacéuticos y consumibles clínicos">
                    {articulos.length > 0 ? (
                        <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                            {articulos.map((a) => (
                                <div key={a.id} className="rounded-xl border border-slate-200 p-3">
                                    <div className="flex items-center justify-between">
                                        <span className="font-mono text-xs text-clinical-700">{a.clave}</span>
                                        <span className="text-xs font-semibold text-slate-900">{mxn(a.precio_venta)}</span>
                                    </div>
                                    <div className="mt-1 text-sm font-medium text-slate-900">{a.nombre}</div>
                                    <div className="text-xs text-slate-500">{a.categoria ?? 'General'}</div>
                                </div>
                            ))}
                        </div>
                    ) : (
                        <EmptyState message="Sin artículos en almacén general." />
                    )}
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
