import { Form, usePage } from '@inertiajs/react';
import { EmptyState, SectionCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type MPConnection = {
    external_account_id: string | null;
    environment: string;
    status: string;
    updated_at: string;
};

type Terminal = {
    id: number;
    device_id: string;
    label: string;
    operating_mode: string;
    is_active: boolean;
};

type Order = {
    id: number;
    kind: string;
    external_reference: string;
    amount_mxn: number;
    status: string;
    init_point: string | null;
    terminal_device_id: string | null;
    created_at: string;
};

type Plan = {
    id: number;
    nombre: string;
    slug: string;
    precio: number;
    is_active: boolean;
};

const mxn = (n: number) =>
    new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(n ?? 0);

export default function MercadoPagoSettings({
    connection = null,
    terminals = [],
    orders = [],
    planes = [],
    oauth_ready = false,
    checkout_ready = false,
}: {
    connection?: MPConnection | null;
    terminals?: Terminal[] | null;
    orders?: Order[] | null;
    planes?: Plan[] | null;
    oauth_ready?: boolean;
    checkout_ready?: boolean;
}) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    const safeTerminals = terminals ?? [];
    const safeOrders = orders ?? [];
    const safePlanes = (planes ?? []).filter((p) => p.is_active);

    return (
        <ClinicalLayout title="Mercado Pago — Terminales Point y Planes">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}

                <SectionCard
                    title="Cuenta de Mercado Pago de la Clínica (OAuth PKCE)"
                    subtitle="Conecta tu propia cuenta para cobrar consultas y farmacia desde tus terminales físicas Point"
                >
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-wrap items-center gap-3 text-xs text-slate-600">
                            <StatusPill
                                label={connection ? 'Conectado vía OAuth' : 'Sin conectar'}
                                variant={connection ? 'emerald' : 'amber'}
                            />
                            {connection?.external_account_id && (
                                <span>
                                    Cuenta ID: <strong className="font-mono">{connection.external_account_id}</strong>
                                </span>
                            )}
                            {connection && <span>Entorno: {connection.environment}</span>}
                        </div>
                        {oauth_ready ? (
                            <a
                                href="/configuracion/mercadopago/oauth/start"
                                className="rounded-xl bg-[#009EE3] px-4 py-2 text-xs font-semibold text-white hover:bg-sky-600"
                            >
                                {connection ? 'Reconectar Mercado Pago' : 'Conectar Mercado Pago (OAuth)'}
                            </a>
                        ) : (
                            <span className="text-xs text-amber-800">
                                Falta configurar Client ID/Secret en <strong>/admin → Integraciones Globales</strong>.
                            </span>
                        )}
                    </div>
                </SectionCard>

                <div className="grid gap-6 lg:grid-cols-2">
                    <SectionCard title="Terminales Point" subtitle="Registra tus lectores físicos o SBX0000001 para pruebas">
                        <Form action="/configuracion/mercadopago/terminales" method="post" className="mb-4 grid gap-2 sm:grid-cols-3">
                            <input
                                name="device_id"
                                required
                                placeholder="Device ID (ej. SBX0000001)"
                                className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                            />
                            <input
                                name="label"
                                required
                                placeholder="Etiqueta (ej. Caja 1)"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <button
                                type="submit"
                                className="rounded-lg bg-slate-900 px-3 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                            >
                                + Guardar terminal
                            </button>
                        </Form>

                        {safeTerminals.length === 0 ? (
                            <EmptyState message="Aún no hay terminales Point registradas." />
                        ) : (
                            <div className="space-y-2">
                                {safeTerminals.map((t) => (
                                    <div key={t.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3 text-xs">
                                        <div>
                                            <div className="font-semibold text-slate-900">{t.label}</div>
                                            <div className="font-mono text-slate-500">
                                                {t.device_id} · {t.operating_mode}
                                            </div>
                                        </div>
                                        <StatusPill
                                            label={t.is_active ? 'Activa' : 'Inactiva'}
                                            variant={t.is_active ? 'emerald' : 'slate'}
                                        />
                                    </div>
                                ))}
                            </div>
                        )}
                    </SectionCard>

                    <SectionCard
                        title="Pagar / Renovar Plan Omnia (Checkout Pro)"
                        subtitle="Precios oficiales MXN con 20% de descuento en pago anual de contado"
                    >
                        {!checkout_ready && (
                            <p className="mb-3 rounded-lg bg-amber-50 p-2 text-xs text-amber-900">
                                Falta configurar <code>MERCADO_PAGO_ACCESS_TOKEN</code> en /admin → Integraciones Globales.
                            </p>
                        )}
                        <Form action="/configuracion/mercadopago/planes/checkout" method="post" className="space-y-3">
                            {({ processing }) => (
                                <>
                                    <select
                                        name="plan_id"
                                        required
                                        className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        {safePlanes.map((p) => (
                                            <option key={p.id} value={p.id}>
                                                {p.nombre} — {mxn(p.precio)}/mes
                                            </option>
                                        ))}
                                    </select>
                                    <select
                                        name="ciclo"
                                        defaultValue="mensual"
                                        className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="mensual">Pago mensual</option>
                                        <option value="anual">Pago anual (-20% de descuento)</option>
                                    </select>
                                    <button
                                        type="submit"
                                        disabled={processing || !checkout_ready}
                                        className="w-full rounded-xl bg-[#009EE3] px-4 py-2 text-xs font-semibold text-white hover:bg-sky-600 disabled:opacity-50"
                                    >
                                        {processing ? 'Generando...' : 'Pagar con Checkout Pro'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </SectionCard>
                </div>

                {safeTerminals.length > 0 && connection && (
                    <SectionCard title="Enviar cobro rápido a terminal Point" subtitle="Orders / Payment Intents API">
                        <Form action="/configuracion/mercadopago/terminales/cobrar" method="post" className="grid gap-3 sm:grid-cols-4">
                            <select
                                name="device_id"
                                required
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            >
                                {safeTerminals
                                    .filter((t) => t.is_active)
                                    .map((t) => (
                                        <option key={t.id} value={t.device_id}>
                                            {t.label} ({t.device_id})
                                        </option>
                                    ))}
                            </select>
                            <input
                                name="concept"
                                placeholder="Concepto (ej. Consulta general)"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <input
                                name="amount_mxn"
                                type="number"
                                step="0.01"
                                min="1"
                                required
                                placeholder="Monto MXN"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <button
                                type="submit"
                                className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700"
                            >
                                Enviar a terminal
                            </button>
                        </Form>
                    </SectionCard>
                )}

                <SectionCard title={`Órdenes y pagos recientes (${safeOrders.length})`}>
                    {safeOrders.length === 0 ? (
                        <EmptyState message="Aún no hay órdenes de Mercado Pago." />
                    ) : (
                        <div className="space-y-2">
                            {safeOrders.map((o) => (
                                <div key={o.id} className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3 text-xs">
                                    <div>
                                        <div className="font-mono font-semibold text-slate-900">
                                            {o.external_reference} · {mxn(o.amount_mxn)}
                                        </div>
                                        <div className="text-slate-500">
                                            {o.kind} · {new Date(o.created_at).toLocaleString('es-MX')}
                                        </div>
                                    </div>
                                    <StatusPill
                                        label={o.status}
                                        variant={o.status === 'approved' ? 'emerald' : o.status === 'rejected' ? 'rose' : 'amber'}
                                    />
                                </div>
                            ))}
                        </div>
                    )}
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
