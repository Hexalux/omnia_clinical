import { Form } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type PharmacyItem = {
    id: number;
    sku: string;
    name: string;
    unit_price_cents: number;
};

type LedgerEntry = {
    id: number;
    item_id: number;
    movement_type: string;
    quantity_delta: number;
    balance_after: number;
    entry_hash: string;
};

type POSSale = {
    id: number;
    patient_name: string;
    payment_method: string;
    total_cents: number;
    status: string;
};

type Employee = {
    id: number;
    full_name: string;
    role_title: string;
    daily_salary_cents: number;
};

export default function PharmacyIndex({
    items,
    ledger,
    sales,
    employees,
}: {
    items: PharmacyItem[];
    ledger: LedgerEntry[];
    sales: POSSale[];
    employees: Employee[];
}) {
    return (
        <ClinicalLayout title="Farmacia Inmutable, POS y RRHH">
            <div className="space-y-6">
                <div className="grid gap-6 lg:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Registrar medicamento / insumo
                        </h2>
                        <Form action="/farmacia/productos" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="sku"
                                            required
                                            placeholder="SKU (ej. MED-500)"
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
                                            {items.map((i) => (
                                                <option key={i.id} value={i.id}>
                                                    {i.sku} · {i.name}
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
                            Movimientos ({ledger.length})
                        </h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {ledger.map((e) => (
                                <div key={e.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <div className="flex justify-between font-medium text-slate-800">
                                        <span>
                                            Item #{e.item_id} · {e.movement_type}
                                        </span>
                                        <span className="font-mono">
                                            {e.quantity_delta > 0 ? `+${e.quantity_delta}` : e.quantity_delta} (Saldo:{' '}
                                            {e.balance_after})
                                        </span>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Ventas POS ({sales.length})
                        </h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {sales.map((s) => (
                                <div key={s.id} className="flex justify-between rounded-lg border border-slate-100 p-2.5">
                                    <span>
                                        {s.patient_name} ({s.payment_method})
                                    </span>
                                    <span className="font-mono font-semibold">
                                        ${(s.total_cents / 100).toFixed(2)}
                                    </span>
                                </div>
                            ))}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Personal / RRHH ({employees.length})
                        </h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {employees.map((emp) => (
                                <div key={emp.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <p className="font-medium text-slate-900">{emp.full_name}</p>
                                    <p className="text-slate-500">{emp.role_title}</p>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
