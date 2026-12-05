import { Form } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type FiscalProfile = {
    id: number;
    rfc: string;
    legal_name: string;
    tax_regime: string;
    postal_code: string;
    pac_mode: string;
};

type CfdiInvoice = {
    id: number;
    serie: string;
    folio: number;
    receptor_rfc: string;
    receptor_name: string;
    total_cents: number;
    status: string;
    uuid_sat: string | null;
};

export default function BillingIndex({
    profile,
    invoices,
}: {
    profile: FiscalProfile | null;
    invoices: CfdiInvoice[];
}) {
    return (
        <ClinicalLayout title="Facturación SAT CFDI 4.0">
            <div className="space-y-6">
                <div className="grid gap-6 lg:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Perfil fiscal del emisor
                        </h2>
                        <Form action="/facturacion/perfil" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="rfc"
                                            required
                                            defaultValue={profile?.rfc ?? ''}
                                            placeholder="RFC Emisor (12-13 chars)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="postal_code"
                                            required
                                            defaultValue={profile?.postal_code ?? ''}
                                            placeholder="CP (5 dígitos)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                    </div>
                                    <input
                                        name="legal_name"
                                        required
                                        defaultValue={profile?.legal_name ?? ''}
                                        placeholder="Razón social SAT"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <input
                                        name="tax_regime"
                                        required
                                        defaultValue={profile?.tax_regime ?? '601'}
                                        placeholder="Régimen fiscal (ej. 601)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        Guardar perfil fiscal
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Emitir CFDI 4.0</h2>
                        <Form action="/facturacion/cfdi" method="post" className="mt-4 space-y-3">
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="receptor_rfc"
                                            required
                                            placeholder="RFC Receptor"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="receptor_zip"
                                            required
                                            placeholder="CP Receptor"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                    </div>
                                    <input
                                        name="receptor_name"
                                        required
                                        placeholder="Nombre o Razón Social Receptor"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="receptor_regime"
                                            defaultValue="616"
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="uso_cfdi"
                                            defaultValue="D01"
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                    </div>
                                    <input
                                        name="description"
                                        required
                                        defaultValue="Honorarios médicos"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="subtotal_cents"
                                            type="number"
                                            min={1}
                                            defaultValue={80000}
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="tax_cents"
                                            type="number"
                                            min={0}
                                            defaultValue={0}
                                            required
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    {errors.receptor_rfc && (
                                        <p className="text-xs text-red-600">{errors.receptor_rfc}</p>
                                    )}
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        Timbrar CFDI 4.0
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                </div>

                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">
                        Comprobantes CFDI emitidos ({invoices.length})
                    </h2>
                    <div className="mt-4 divide-y divide-slate-100">
                        {invoices.length === 0 ? (
                            <p className="py-6 text-sm text-slate-400">Sin comprobantes emitidos.</p>
                        ) : (
                            invoices.map((inv) => (
                                <div key={inv.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
                                    <div>
                                        <p className="text-sm font-semibold text-slate-900">
                                            {inv.serie}-{inv.folio} · {inv.receptor_name} ({inv.receptor_rfc})
                                        </p>
                                        {inv.uuid_sat && (
                                            <p className="font-mono text-xs text-slate-500">UUID: {inv.uuid_sat}</p>
                                        )}
                                    </div>
                                    <div className="flex items-center gap-3">
                                        <span className="font-mono text-sm font-semibold">
                                            ${(inv.total_cents / 100).toFixed(2)}
                                        </span>
                                        <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800">
                                            {inv.status}
                                        </span>
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </section>
            </div>
        </ClinicalLayout>
    );
}
