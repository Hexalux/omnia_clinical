import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { PageMeta } from '../../types/api';

type ArticuloGeneral = {
    id: number;
    tenant_id: number;
    clave: string;
    nombre: string;
    categoria: string | null;
    precio_venta: number;
    activo: boolean;
};

type SucursalRecord = {
    id: number;
    tenant_id: number;
    nombre: string;
    clues: string | null;
    is_active: boolean;
};

type LoincStudySummary = {
    id: number;
    codigo_interno: string;
    nombre_comercial: string;
    es_perfil: boolean;
    indicaciones_paciente: string;
    analitos_count: number;
    tubos?: string[];
};

export default function CatalogsIndex({
    items = [],
    branches = [],
    loinc_studies = [],
    pagination,
}: {
    items?: ArticuloGeneral[] | null;
    branches?: SucursalRecord[] | null;
    loinc_studies?: LoincStudySummary[] | null;
    pagination?: PageMeta;
}) {
    const safeItems = items ?? [];
    const safeBranches = branches ?? [];
    const safeLoincStudies = loinc_studies ?? [];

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
                                        Precio (MXN)
                                    </label>
                                    <div className="relative mt-1">
                                        <span className="pointer-events-none absolute inset-y-0 left-3 flex items-center text-sm text-slate-500">
                                            $
                                        </span>
                                        <input
                                            name="price"
                                            type="number"
                                            min={0}
                                            step="0.01"
                                            defaultValue="600.00"
                                            placeholder="600.00"
                                            required
                                            className="w-full rounded-lg border border-slate-300 py-2 pl-7 pr-3 text-sm tabular-nums"
                                        />
                                    </div>
                                    {errors.price && <p className="mt-1 text-xs text-red-600">{errors.price}</p>}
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
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="text-base font-semibold text-slate-900">
                                Catálogo de servicios ({pagination?.total ?? safeItems.length})
                            </h2>
                            {pagination && pagination.last_page > 1 && (
                                <div className="flex items-center gap-2 text-xs text-slate-600">
                                    {pagination.page > 1 && (
                                        <Link
                                            href={`/catalogos?page=${pagination.page - 1}&per_page=${pagination.per_page}`}
                                            className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                        >
                                            Anterior
                                        </Link>
                                    )}
                                    <span>
                                        Página {pagination.page} de {pagination.last_page}
                                    </span>
                                    {pagination.page < pagination.last_page && (
                                        <Link
                                            href={`/catalogos?page=${pagination.page + 1}&per_page=${pagination.per_page}`}
                                            className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                        >
                                            Siguiente
                                        </Link>
                                    )}
                                </div>
                            )}
                        </div>
                        <div className="mt-4 divide-y divide-slate-100">
                            {safeItems.length === 0 ? (
                                <p className="py-6 text-sm text-slate-400">Sin servicios registrados.</p>
                            ) : (
                                safeItems.map((item) => (
                                    <div key={item.id} className="flex items-center justify-between py-2.5">
                                        <div>
                                            <p className="text-sm font-medium text-slate-900">{item.nombre}</p>
                                            <p className="font-mono text-xs text-slate-500">
                                                {item.clave} {item.categoria ? `· ${item.categoria}` : ''}
                                            </p>
                                        </div>
                                        <span className="font-mono text-sm font-semibold text-slate-800">
                                            ${Number(item.precio_venta ?? 0).toFixed(2)}
                                        </span>
                                    </div>
                                ))
                            )}
                        </div>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-6">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <div>
                                <h2 className="text-base font-semibold text-slate-900">
                                    Catálogo de Laboratorio MX (LOINC / NOM-007-SSA3-2011)
                                </h2>
                                <p className="text-xs text-slate-500">
                                    Perfiles comerciales vinculados a códigos LOINC estándar con indicaciones y tubos recomendados.
                                </p>
                            </div>
                            <Link
                                href="/laboratorio"
                                className="rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                            >
                                Ir a Laboratorio →
                            </Link>
                        </div>
                        <div className="mt-4 grid gap-2.5 sm:grid-cols-2">
                            {safeLoincStudies.length === 0 ? (
                                <p className="text-xs text-slate-400">
                                    Sin perfiles cargados todavía. Abre Laboratorio para sembrar el catálogo LOINC.
                                </p>
                            ) : (
                                safeLoincStudies.map((s) => (
                                    <div
                                        key={s.id}
                                        className="rounded-xl border border-slate-200 bg-slate-50/60 p-3 text-xs"
                                    >
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="font-mono text-xs font-bold text-clinical-700">
                                                {s.codigo_interno}
                                            </span>
                                            <span className="rounded-full bg-white px-2 py-0.5 text-xs font-semibold text-slate-600 border border-slate-200">
                                                {s.analitos_count} analito(s)
                                            </span>
                                        </div>
                                        <div className="mt-1 font-semibold text-slate-900">{s.nombre_comercial}</div>
                                        {s.indicaciones_paciente && (
                                            <p className="mt-1 text-xs text-slate-500">{s.indicaciones_paciente}</p>
                                        )}
                                    </div>
                                ))
                            )}
                        </div>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Sucursales ({safeBranches.length})
                        </h2>
                        <div className="mt-3 flex flex-wrap gap-2">
                            {safeBranches.length === 0 ? (
                                <p className="text-sm text-slate-400">Matriz principal activa.</p>
                            ) : (
                                safeBranches.map((b) => (
                                    <span
                                        key={b.id}
                                        className="rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-medium text-slate-700"
                                    >
                                        {b.clues ? `${b.clues} · ` : ''}
                                        {b.nombre}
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
