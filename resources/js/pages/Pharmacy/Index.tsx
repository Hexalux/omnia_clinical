import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { PageMeta, PosVenta } from '../../types/api';

type MedicamentoRecord = {
    id: number;
    tenant_id: number;
    nombre_comercial: string;
    principio_activo: string | null;
    stock_actual: number;
    precio_venta: number;
    controlado: string | null;
    activo: boolean;
};

type FarmaciaMovimiento = {
    id: number;
    tenant_id: number;
    almacen_id: number | null;
    medicamento_id: number;
    tipo: string;
    cantidad: number;
    saldo_lote: number | null;
    movimiento_hash: string | null;
    ocurrido_en: string;
};

type EmpleadoRecord = {
    id: number;
    tenant_id: number;
    user_id: number | null;
    departamento_id: number | null;
    puesto_id: number | null;
    modalidad_trabajo: string | null;
    estado: string;
    fecha_contratacion: string | null;
    tolerancia_minutos: number;
};

export default function PharmacyIndex({
    items = [],
    ledger = [],
    sales = [],
    employees = [],
    pagination,
}: {
    items?: MedicamentoRecord[] | null;
    ledger?: FarmaciaMovimiento[] | null;
    sales?: PosVenta[] | null;
    employees?: EmpleadoRecord[] | null;
    pagination?: PageMeta;
}) {
    const safeItems = items ?? [];
    const safeLedger = ledger ?? [];
    const safeSales = sales ?? [];
    const safeEmployees = employees ?? [];

    return (
        <ClinicalLayout title="Farmacia Inmutable, POS y RRHH">
            <div className="space-y-6">
                <div className="flex flex-wrap justify-end gap-2">
                    <Link
                        href="/inventario/recetas"
                        className="rounded-lg border border-clinical-600 px-3 py-1.5 text-xs font-semibold text-clinical-700 hover:bg-clinical-50"
                    >
                        Recetas electrónicas
                    </Link>
                    <Link
                        href="/inventario/existencias"
                        className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white"
                    >
                        Inventario FEFO, Lotes y Solicitudes
                    </Link>
                </div>
                <div className="grid gap-6 lg:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="text-base font-semibold text-slate-900">
                                Registrar medicamento / insumo ({pagination?.total ?? safeItems.length})
                            </h2>
                            {pagination && pagination.last_page > 1 && (
                                <div className="flex items-center gap-2 text-xs text-slate-600">
                                    {pagination.page > 1 && (
                                        <Link
                                            href={`/farmacia?page=${pagination.page - 1}&per_page=${pagination.per_page}`}
                                            className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                        >
                                            Anterior
                                        </Link>
                                    )}
                                    <span>
                                        Página {pagination.page}/{pagination.last_page}
                                    </span>
                                    {pagination.page < pagination.last_page && (
                                        <Link
                                            href={`/farmacia?page=${pagination.page + 1}&per_page=${pagination.per_page}`}
                                            className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                        >
                                            Siguiente
                                        </Link>
                                    )}
                                </div>
                            )}
                        </div>
                        <Form action="/farmacia/productos" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="sku"
                                            required
                                            placeholder="Principio activo / SKU"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="unit_price_cents"
                                            type="number"
                                            min={0}
                                            defaultValue={12500}
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <input
                                        name="name"
                                        required
                                        placeholder="Paracetamol 500mg Caja c/20"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        Agregar producto
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Libro inmutable de movimientos
                        </h2>
                        <Form action="/farmacia/movimientos" method="post" className="mt-4 space-y-3">
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <select
                                            name="item_id"
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        >
                                            <option value="">Selecciona producto</option>
                                            {safeItems.map((i) => (
                                                <option key={i.id} value={i.id}>
                                                    {i.nombre_comercial}
                                                    {i.principio_activo ? ` · ${i.principio_activo}` : ''} (Stock:{' '}
                                                    {i.stock_actual})
                                                </option>
                                            ))}
                                        </select>
                                        <select
                                            name="movement_type"
                                            defaultValue="entrada"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        >
                                            <option value="entrada">Entrada</option>
                                            <option value="dispensacion">Dispensación</option>
                                            <option value="ajuste_positivo">Ajuste positivo</option>
                                            <option value="ajuste_negativo">Ajuste negativo</option>
                                            <option value="merma">Merma</option>
                                        </select>
                                    </div>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="quantity"
                                            type="number"
                                            min={1}
                                            defaultValue={10}
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="reference"
                                            placeholder="Folio factura / receta"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    {errors.quantity && (
                                        <p className="text-xs text-red-600">{errors.quantity}</p>
                                    )}
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        Registrar movimiento
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Movimientos ({safeLedger.length})
                        </h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeLedger.length === 0 ? (
                                <p className="text-slate-400">Sin movimientos registrados.</p>
                            ) : (
                                safeLedger.map((e) => (
                                    <div key={e.id} className="rounded-lg border border-slate-100 p-2.5">
                                        <div className="flex justify-between font-medium text-slate-800">
                                            <span>
                                                Med #{e.medicamento_id} · {e.tipo}
                                            </span>
                                            <span className="font-mono">
                                                {e.cantidad > 0 ? `+${e.cantidad}` : e.cantidad}
                                                {e.saldo_lote !== null ? ` (Saldo: ${e.saldo_lote})` : ''}
                                            </span>
                                        </div>
                                    </div>
                                ))
                            )}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Ventas POS ({safeSales.length})
                        </h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeSales.length === 0 ? (
                                <p className="text-slate-400">Sin ventas registradas.</p>
                            ) : (
                                safeSales.map((s) => (
                                    <div key={s.id} className="flex justify-between rounded-lg border border-slate-100 p-2.5">
                                        <span>
                                            {s.folio ?? `Venta #${s.id}`} ({s.metodo ?? s.estado})
                                        </span>
                                        <span className="font-mono font-semibold">
                                            ${Number(s.total ?? 0).toFixed(2)}
                                        </span>
                                    </div>
                                ))
                            )}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Personal / RRHH ({safeEmployees.length})
                        </h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeEmployees.length === 0 ? (
                                <p className="text-slate-400">Sin colaboradores activos.</p>
                            ) : (
                                safeEmployees.map((emp) => (
                                    <div key={emp.id} className="rounded-lg border border-slate-100 p-2.5">
                                        <p className="font-medium text-slate-900">
                                            Empleado #{emp.id} · {emp.estado}
                                        </p>
                                        <p className="text-slate-500">
                                            {emp.modalidad_trabajo ?? 'Presencial'}
                                            {emp.fecha_contratacion ? ` · Ingreso: ${emp.fecha_contratacion}` : ''}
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
