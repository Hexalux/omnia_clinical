import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { PageMeta } from '../../types/api';

type Medicamento = {
    id: number;
    nombre_comercial: string;
    principio_activo: string | null;
    stock_actual: number;
    precio_venta: number;
};

type Almacen = {
    id: number;
    nombre: string;
    codigo: string | null;
    tipo: string | null;
    activo: boolean;
};

type Lote = {
    id: number;
    almacen_id: number | null;
    medicamento_id: number;
    numero_lote: string;
    fecha_caducidad: string;
    cantidad_inicial: number;
    cantidad_disponible: number;
};

type KardexRow = {
    id: number;
    medicamento_id: number;
    tipo: string;
    cantidad: number;
    saldo_lote: number | null;
    movimiento_hash: string | null;
};

type Solicitud = {
    id: number;
    folio: string;
    almacen_solicitante_id: number | null;
    almacen_surtidor_id: number;
    estado: string;
    prioridad: string;
};

export default function InventoryIndex({
    medicamentos = [],
    almacenes = [],
    lotes = [],
    kardex = [],
    solicitudes = [],
    pagination,
}: {
    medicamentos?: Medicamento[] | null;
    almacenes?: Almacen[] | null;
    lotes?: Lote[] | null;
    kardex?: KardexRow[] | null;
    solicitudes?: Solicitud[] | null;
    pagination?: PageMeta;
}) {
    const safeMeds = medicamentos ?? [];
    const safeAlmacenes = almacenes ?? [];
    const safeLotes = lotes ?? [];
    const safeKardex = kardex ?? [];
    const safeSolicitudes = solicitudes ?? [];

    return (
        <ClinicalLayout title="Inventario Multi-Almacén, Lotes FEFO y Solicitudes">
            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs text-slate-500">
                        Medicamentos en catálogo: {pagination?.total ?? safeMeds.length}
                    </span>
                    <div className="flex gap-2">
                        <Link
                            href="/inventario/recetas"
                            className="rounded-lg border border-clinical-600 px-3 py-1.5 text-xs font-semibold text-clinical-700 hover:bg-clinical-50"
                        >
                            Recetas electrónicas
                        </Link>
                        <Link
                            href="/farmacia"
                            className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white"
                        >
                            Volver a Farmacia/POS
                        </Link>
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    {/* Nuevo Almacén */}
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Almacenes ({safeAlmacenes.length})</h2>
                        <Form action="/inventario/almacenes" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <input
                                        name="nombre"
                                        required
                                        placeholder="Nombre (ej. CEDIS Central)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="codigo"
                                            required
                                            placeholder="CEDIS-01"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <select
                                            name="tipo"
                                            defaultValue="farmacia"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        >
                                            <option value="farmacia">Farmacia</option>
                                            <option value="cedis">CEDIS</option>
                                            <option value="piso">Piso / Área</option>
                                        </select>
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                    >
                                        Registrar almacén
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>

                    {/* Recepción de Lote */}
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Recepción de lote (FEFO)</h2>
                        <Form action="/inventario/recepciones" method="post" className="mt-4 space-y-3">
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
                                                {a.codigo ?? `#${a.id}`} · {a.nombre}
                                            </option>
                                        ))}
                                    </select>
                                    <select
                                        name="medicamento_id"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    >
                                        <option value="">Selecciona medicamento</option>
                                        {safeMeds.map((m) => (
                                            <option key={m.id} value={m.id}>
                                                {m.nombre_comercial} (Stock: {m.stock_actual})
                                            </option>
                                        ))}
                                    </select>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="numero_lote"
                                            required
                                            placeholder="Lote (ej. L2026-A)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="fecha_caducidad"
                                            type="date"
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <input
                                        name="cantidad"
                                        type="number"
                                        min={1}
                                        defaultValue={50}
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                    >
                                        Registrar recepción
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>

                    {/* Nueva Solicitud entre Almacenes */}
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Nueva solicitud interna</h2>
                        <Form action="/inventario/solicitudes" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <select
                                        name="almacen_solicitante_id"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    >
                                        <option value="">Almacén solicitante</option>
                                        {safeAlmacenes.map((a) => (
                                            <option key={a.id} value={a.id}>
                                                {a.nombre}
                                            </option>
                                        ))}
                                    </select>
                                    <select
                                        name="almacen_surtidor_id"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    >
                                        <option value="">Almacén surtidor (CEDIS)</option>
                                        {safeAlmacenes.map((a) => (
                                            <option key={a.id} value={a.id}>
                                                {a.nombre}
                                            </option>
                                        ))}
                                    </select>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <select
                                            name="medicamento_id"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        >
                                            <option value="">Medicamento</option>
                                            {safeMeds.map((m) => (
                                                <option key={m.id} value={m.id}>
                                                    {m.nombre_comercial}
                                                </option>
                                            ))}
                                        </select>
                                        <input
                                            name="cantidad"
                                            type="number"
                                            min={1}
                                            defaultValue={10}
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                    >
                                        Crear solicitud
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                </div>

                {/* Lotes, Solicitudes y Kárdex */}
                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h3 className="text-sm font-semibold text-slate-900">Lotes FEFO ({safeLotes.length})</h3>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeLotes.map((l) => (
                                <div key={l.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <p className="font-mono font-semibold">{l.numero_lote}</p>
                                    <p className="text-slate-500">
                                        Caduca: {l.fecha_caducidad} · Disp: {l.cantidad_disponible}/{l.cantidad_inicial}
                                    </p>
                                </div>
                            ))}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h3 className="text-sm font-semibold text-slate-900">
                            Solicitudes de farmacia ({safeSolicitudes.length})
                        </h3>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeSolicitudes.map((s) => (
                                <div key={s.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <div className="flex justify-between">
                                        <span className="font-mono font-semibold">{s.folio}</span>
                                        <span className="rounded bg-slate-100 px-2 py-0.5">{s.estado}</span>
                                    </div>
                                    <p className="mt-1 text-slate-500">Prioridad: {s.prioridad}</p>
                                </div>
                            ))}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h3 className="text-sm font-semibold text-slate-900">Kárdex inmutable ({safeKardex.length})</h3>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeKardex.map((k) => (
                                <div key={k.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <div className="flex justify-between">
                                        <span>
                                            Med #{k.medicamento_id} · {k.tipo}
                                        </span>
                                        <span className="font-mono">
                                            {k.cantidad > 0 ? `+${k.cantidad}` : k.cantidad}
                                        </span>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
