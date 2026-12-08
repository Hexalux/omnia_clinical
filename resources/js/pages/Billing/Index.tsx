import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { PageMeta } from '../../types/api';

type FacturacionCSDSafe = {
    id: number;
    tenant_id: number;
    rfc: string;
    razon_social: string;
    regimen_fiscal: string;
    codigo_postal: string;
    numero_certificado: string | null;
    valido_desde: string | null;
    valido_hasta: string | null;
    activo: boolean;
};

type FacturacionComprobante = {
    id: number;
    tenant_id: number;
    paciente_id: number | null;
    uuid_sat: string | null;
    status: string;
    document_type: string | null;
    serie: string | null;
    folio: string | null;
    receiver_rfc: string | null;
    receiver_name: string | null;
    use_cfdi: string | null;
    amount: number;
    provider: string | null;
    tipo_complemento: string | null;
    stamped_at: string | null;
    cancelled_at: string | null;
    created_at: string;
};

export default function BillingIndex({
    profile = null,
    invoices = [],
    pagination,
}: {
    profile?: FacturacionCSDSafe | null;
    invoices?: FacturacionComprobante[] | null;
    pagination?: PageMeta;
}) {
    const safeInvoices = invoices ?? [];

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
                                            defaultValue={profile?.codigo_postal ?? ''}
                                            placeholder="CP (5 dígitos)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                    </div>
                                    <input
                                        name="legal_name"
                                        required
                                        defaultValue={profile?.razon_social ?? ''}
                                        placeholder="Razón social SAT"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <input
                                        name="tax_regime"
                                        required
                                        defaultValue={profile?.regimen_fiscal ?? '601'}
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
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <h2 className="text-base font-semibold text-slate-900">
                            Comprobantes CFDI emitidos ({pagination?.total ?? safeInvoices.length})
                        </h2>
                        {pagination && pagination.last_page > 1 && (
                            <div className="flex items-center gap-2 text-xs text-slate-600">
                                {pagination.page > 1 && (
                                    <Link
                                        href={`/facturacion?page=${pagination.page - 1}&per_page=${pagination.per_page}`}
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
                                        href={`/facturacion?page=${pagination.page + 1}&per_page=${pagination.per_page}`}
                                        className="rounded border border-slate-300 px-2 py-1 hover:bg-slate-50"
                                    >
                                        Siguiente
                                    </Link>
                                )}
                            </div>
                        )}
                    </div>
                    <div className="mt-4 divide-y divide-slate-100">
                        {safeInvoices.length === 0 ? (
                            <p className="py-6 text-sm text-slate-400">Sin comprobantes emitidos.</p>
                        ) : (
                            safeInvoices.map((inv) => (
                                <div key={inv.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
                                    <div>
                                        <p className="text-sm font-semibold text-slate-900">
                                            {inv.serie ?? 'A'}-{inv.folio ?? inv.id} ·{' '}
                                            {inv.receiver_name ?? 'Sin receptor'} ({inv.receiver_rfc ?? 'N/A'})
                                        </p>
                                        {inv.uuid_sat && (
                                            <p className="font-mono text-xs text-slate-500">UUID: {inv.uuid_sat}</p>
                                        )}
                                    </div>
                                    <div className="flex items-center gap-3">
                                        <span className="font-mono text-sm font-semibold">
                                            ${Number(inv.amount ?? 0).toFixed(2)}
                                        </span>
                                        <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800">
                                            {inv.status}
                                        </span>
                                        <a
                                            href={`/facturacion/comprobantes/${inv.id}/xml`}
                                            className="rounded border border-slate-300 px-2 py-0.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                        >
                                            XML
                                        </a>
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
