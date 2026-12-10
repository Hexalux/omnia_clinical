import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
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

function readFileAsBase64OrText(file: File, onDone: (val: string) => void) {
    const reader = new FileReader();
    reader.onload = () => {
        const buf = reader.result as ArrayBuffer;
        const bytes = new Uint8Array(buf);
        const asText = new TextDecoder('utf-8', { fatal: false }).decode(bytes);
        if (asText.includes('-----BEGIN')) {
            onDone(asText.trim());
            return;
        }
        let binary = '';
        for (let i = 0; i < bytes.length; i += 1) {
            binary += String.fromCharCode(bytes[i]);
        }
        onDone(btoa(binary));
    };
    reader.readAsArrayBuffer(file);
}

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
    const [cerPayload, setCerPayload] = useState('');
    const [keyPayload, setKeyPayload] = useState('');
    const [cerFileName, setCerFileName] = useState('');
    const [keyFileName, setKeyFileName] = useState('');

    return (
        <ClinicalLayout title="Facturación SAT CFDI 4.0">
            <div className="space-y-6">
                <div className="grid gap-6 lg:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="text-base font-semibold text-slate-900">
                                Perfil fiscal y CSD (Formas Digitales)
                            </h2>
                            {profile?.numero_certificado && !profile.numero_certificado.startsWith('CSD-') && (
                                <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 font-mono text-xs font-medium text-emerald-800">
                                    CSD {profile.numero_certificado}
                                </span>
                            )}
                        </div>
                        {profile?.valido_hasta && (
                            <p className="mt-1 text-xs text-slate-500">
                                Certificado vigente hasta: {new Date(profile.valido_hasta).toLocaleDateString('es-MX')}
                            </p>
                        )}
                        <Form action="/facturacion/perfil" method="post" className="mt-4 space-y-3">
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <input
                                            name="rfc"
                                            required
                                            defaultValue={profile?.rfc ?? ''}
                                            placeholder="RFC Emisor (12-13 chars)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm uppercase"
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
                                        placeholder="Razón social SAT (exacta constancia)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <input
                                        name="tax_regime"
                                        required
                                        defaultValue={profile?.regimen_fiscal ?? '601'}
                                        placeholder="Régimen fiscal (ej. 601, 612)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                    />

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3 space-y-2.5">
                                        <p className="text-xs font-semibold text-slate-700">
                                            Sellos Digitales SAT (CSD) — cifrados AES-256-GCM
                                        </p>
                                        <div className="grid gap-2.5 sm:grid-cols-2">
                                            <label className="block">
                                                <span className="block text-xs text-slate-600 mb-1">
                                                    Certificado (.cer o .pem)
                                                </span>
                                                <input
                                                    type="file"
                                                    accept=".cer,.pem,.crt"
                                                    onChange={(e) => {
                                                        const f = e.target.files?.[0];
                                                        if (f) {
                                                            setCerFileName(f.name);
                                                            readFileAsBase64OrText(f, setCerPayload);
                                                        }
                                                    }}
                                                    className="block w-full text-xs text-slate-600 file:mr-2 file:rounded-md file:border-0 file:bg-slate-200 file:px-2.5 file:py-1 file:text-xs file:font-medium file:text-slate-800 hover:file:bg-slate-300"
                                                />
                                                {cerFileName && (
                                                    <span className="mt-0.5 block text-[11px] text-emerald-700">
                                                        Cargado: {cerFileName}
                                                    </span>
                                                )}
                                            </label>
                                            <label className="block">
                                                <span className="block text-xs text-slate-600 mb-1">
                                                    Llave privada (.pem PKCS#8)
                                                </span>
                                                <input
                                                    type="file"
                                                    accept=".pem,.key"
                                                    onChange={(e) => {
                                                        const f = e.target.files?.[0];
                                                        if (f) {
                                                            setKeyFileName(f.name);
                                                            readFileAsBase64OrText(f, setKeyPayload);
                                                        }
                                                    }}
                                                    className="block w-full text-xs text-slate-600 file:mr-2 file:rounded-md file:border-0 file:bg-slate-200 file:px-2.5 file:py-1 file:text-xs file:font-medium file:text-slate-800 hover:file:bg-slate-300"
                                                />
                                                {keyFileName && (
                                                    <span className="mt-0.5 block text-[11px] text-emerald-700">
                                                        Cargado: {keyFileName}
                                                    </span>
                                                )}
                                            </label>
                                        </div>
                                        <input type="hidden" name="csd_cer_pem" value={cerPayload} />
                                        <input type="hidden" name="csd_key_pem" value={keyPayload} />
                                        <input
                                            name="csd_password"
                                            type="password"
                                            placeholder="Contraseña del CSD (opcional, requerida para cancelación)"
                                            className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                        />
                                        {errors.csd_cer_pem && (
                                            <p className="text-xs text-red-600">{errors.csd_cer_pem}</p>
                                        )}
                                        {errors.csd_key_pem && (
                                            <p className="text-xs text-red-600">{errors.csd_key_pem}</p>
                                        )}
                                    </div>

                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        {processing ? 'Guardando...' : 'Guardar perfil fiscal y CSD'}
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
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm uppercase"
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
                                            placeholder="Régimen receptor (ej. 616)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <input
                                            name="uso_cfdi"
                                            defaultValue="D01"
                                            required
                                            placeholder="Uso CFDI (ej. D01, G03)"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm uppercase"
                                        />
                                    </div>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <select
                                            name="forma_pago"
                                            defaultValue="01"
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="01">01 — Efectivo</option>
                                            <option value="03">03 — Transferencia electrónica</option>
                                            <option value="04">04 — Tarjeta de crédito</option>
                                            <option value="28">28 — Tarjeta de débito</option>
                                            <option value="99">99 — Por definir</option>
                                        </select>
                                        <select
                                            name="metodo_pago"
                                            defaultValue="PUE"
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="PUE">PUE — Pago en una sola exhibición</option>
                                            <option value="PPD">PPD — Pago en parcialidades o diferido</option>
                                        </select>
                                    </div>
                                    <input
                                        name="description"
                                        required
                                        defaultValue="Honorarios médicos"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <div>
                                            <label className="block text-[11px] text-slate-500 mb-0.5">
                                                Subtotal (centavos, ej. 80000 = $800.00)
                                            </label>
                                            <input
                                                name="subtotal_cents"
                                                type="number"
                                                min={1}
                                                defaultValue={80000}
                                                required
                                                className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-[11px] text-slate-500 mb-0.5">
                                                IVA trasladado (centavos, 0 si exento)
                                            </label>
                                            <input
                                                name="tax_cents"
                                                type="number"
                                                min={0}
                                                defaultValue={0}
                                                required
                                                className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>
                                    {errors.receptor_rfc && (
                                        <p className="text-xs text-red-600">{errors.receptor_rfc}</p>
                                    )}
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        {processing ? 'Timbrando...' : 'Timbrar CFDI 4.0'}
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
                                    <div className="flex flex-wrap items-center gap-2">
                                        <span className="font-mono text-sm font-semibold">
                                            ${Number(inv.amount ?? 0).toFixed(2)}
                                        </span>
                                        <span
                                            className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${
                                                inv.status === 'cancelled'
                                                    ? 'bg-red-100 text-red-700'
                                                    : 'bg-emerald-100 text-emerald-800'
                                            }`}
                                        >
                                            {inv.status}
                                        </span>
                                        <a
                                            href={`/facturacion/comprobantes/${inv.id}/pdf`}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="rounded border border-sky-300 bg-sky-50 px-2 py-0.5 text-xs font-medium text-sky-800 hover:bg-sky-100"
                                        >
                                            PDF
                                        </a>
                                        <a
                                            href={`/facturacion/comprobantes/${inv.id}/xml`}
                                            className="rounded border border-slate-300 px-2 py-0.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                        >
                                            XML
                                        </a>
                                        {inv.status !== 'cancelled' && (
                                            <Form
                                                action={`/facturacion/comprobantes/${inv.id}/cancelar`}
                                                method="post"
                                                className="inline"
                                            >
                                                {({ processing }) => (
                                                    <>
                                                        <input type="hidden" name="motivo" value="02" />
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="rounded border border-red-200 px-2 py-0.5 text-xs font-medium text-red-700 hover:bg-red-50 disabled:opacity-50"
                                                        >
                                                            Cancelar
                                                        </button>
                                                    </>
                                                )}
                                            </Form>
                                        )}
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
