import { Form } from '@inertiajs/react';
import { useState } from 'react';
import { EmptyState, SectionCard, StatusPill } from './UiPrimitives';

export type WhatsAppConsentItem = {
    id: number;
    patient_name: string | null;
    phone_e164: string;
    scope: string;
    channel: string;
    consent_text_version: string;
    accepted_at: string;
    evidence_ref: string | null;
    revoked_at: string | null;
    revoked_reason: string | null;
};

export type WhatsAppLogItem = {
    id: number;
    direction: string;
    template_name: string | null;
    phone_e164: string;
    status: string;
    error_message: string | null;
    created_at: string;
};

type Props = {
    qrLink?: string;
    configured?: boolean;
    consents?: WhatsAppConsentItem[] | null;
    logs?: WhatsAppLogItem[] | null;
};

const CHANNEL_LABELS: Record<string, string> = {
    web_checkbox: 'Checkbox web',
    reception_qr_inbound: 'QR en recepción (auto)',
    reception_tablet_signature: 'Tablet con firma',
    reception_staff_logged: 'Constancia en recepción',
};

export default function WhatsAppOptInCard({
    qrLink = '',
    configured = false,
    consents = [],
    logs = [],
}: Props) {
    const safeConsents = consents ?? [];
    const safeLogs = logs ?? [];
    const [copied, setCopied] = useState(false);

    const copyLink = async () => {
        if (!qrLink || typeof navigator === 'undefined' || !navigator.clipboard) return;
        await navigator.clipboard.writeText(qrLink);
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    return (
        <SectionCard
            title="WhatsApp Business (Opt-in Meta y Recordatorios 24h)"
            subtitle="Consentimiento comprobable obligatorio para envío de confirmación de cita, recordatorio 24h, recetas y resultados de estudios"
        >
            <div className="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 bg-slate-50 px-4 py-3 text-xs">
                <div>
                    <span className="font-semibold text-slate-800">Estado Cloud API:</span>{' '}
                    {configured
                        ? 'Conectado (envío automático de plantillas Utility habilitado)'
                        : 'Pendiente de credenciales WHATSAPP_PHONE_NUMBER_ID / WHATSAPP_ACCESS_TOKEN en .env'}
                </div>
                <StatusPill
                    label={configured ? 'Activo' : 'Sin credenciales'}
                    variant={configured ? 'emerald' : 'amber'}
                />
            </div>

            {/* Opción 1: QR en mostrador de recepción */}
            <div className="mb-5 rounded-xl border border-emerald-200 bg-emerald-50/40 p-4">
                <div className="text-xs font-semibold text-emerald-950">
                    Opción 1 (Recomendada para recepción): Enlace / QR de Opt-in automático
                </div>
                <p className="mt-1 text-xs text-emerald-900/80">
                    Coloca este enlace como código QR en el mostrador: cuando el paciente lo escanea y envía el mensaje
                    pre-llenado, el webhook de Omnia registra automáticamente su opt-in comprobable y habilita
                    confirmaciones, recordatorios 24h, recetas y resultados. Puede darse de baja en cualquier momento
                    respondiendo <strong>BAJA</strong>.
                </p>
                {qrLink ? (
                    <div className="mt-3 flex flex-wrap items-center gap-2">
                        <code className="max-w-full flex-1 truncate rounded-lg border border-emerald-200 bg-white px-3 py-1.5 text-[11px] text-slate-700">
                            {qrLink}
                        </code>
                        <button
                            type="button"
                            onClick={copyLink}
                            className="rounded-lg bg-emerald-700 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-800"
                        >
                            {copied ? 'Copiado ✓' : 'Copiar enlace QR'}
                        </button>
                    </div>
                ) : (
                    <p className="mt-2 text-[11px] text-amber-800">
                        Configura <code>WHATSAPP_BUSINESS_PHONE</code> en <code>.env</code> (ej. 5219611234567) para
                        generar el enlace QR de recepción.
                    </p>
                )}
            </div>

            {/* Opción 2/3: Registro presencial en recepción */}
            <Form
                action="/administracion/whatsapp-optin"
                method="post"
                className="mb-5 space-y-3 rounded-xl border border-slate-200 bg-white p-4"
            >
                {({ processing }) => (
                    <>
                        <div className="text-xs font-semibold text-slate-800">
                            Opción 2/3: Registrar opt-in presencial en recepción (con constancia firmada)
                        </div>
                        <div className="grid gap-3 sm:grid-cols-4">
                            <input
                                name="patient_name"
                                required
                                placeholder="Nombre del paciente"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <input
                                name="phone"
                                required
                                placeholder="Teléfono (10 dígitos o E.164)"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                            <select
                                name="channel"
                                defaultValue="reception_staff_logged"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            >
                                <option value="reception_staff_logged">Constancia presencial en recepción</option>
                                <option value="reception_tablet_signature">Tablet con firma del paciente</option>
                            </select>
                            <input
                                name="evidence_ref"
                                placeholder="Folio hoja firmada / ref."
                                className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                        <div className="flex justify-end">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-clinical-600 px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Guardando...' : 'Registrar Opt-in'}
                            </button>
                        </div>
                    </>
                )}
            </Form>

            {/* Lista de consentimientos registrados */}
            <div className="mb-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
                Consentimientos Opt-in registrados ({safeConsents.length})
            </div>
            {safeConsents.length > 0 ? (
                <div className="mb-5 space-y-2">
                    {safeConsents.map((c) => (
                        <div
                            key={c.id}
                            className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 px-3.5 py-2 text-xs"
                        >
                            <div>
                                <span className="font-semibold text-slate-900">
                                    {c.patient_name ?? 'Paciente'} · +{c.phone_e164}
                                </span>
                                <div className="text-[11px] text-slate-500">
                                    {CHANNEL_LABELS[c.channel] ?? c.channel} · Ref: {c.evidence_ref ?? '—'} ·{' '}
                                    {new Date(c.accepted_at).toLocaleString('es-MX')}
                                </div>
                            </div>
                            <div className="flex items-center gap-2">
                                <StatusPill
                                    label={c.revoked_at ? 'Revocado' : 'Vigente'}
                                    variant={c.revoked_at ? 'rose' : 'emerald'}
                                />
                                {!c.revoked_at && (
                                    <Form action="/administracion/whatsapp-optin/revocar" method="post">
                                        <input type="hidden" name="phone" value={c.phone_e164} />
                                        <button
                                            type="submit"
                                            className="rounded-lg border border-rose-300 px-2 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                        >
                                            Revocar
                                        </button>
                                    </Form>
                                )}
                            </div>
                        </div>
                    ))}
                </div>
            ) : (
                <div className="mb-5">
                    <EmptyState message="Aún no hay consentimientos opt-in de WhatsApp registrados." />
                </div>
            )}

            {/* Últimos mensajes */}
            {safeLogs.length > 0 && (
                <div>
                    <div className="mb-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
                        Últimos eventos WhatsApp ({safeLogs.length})
                    </div>
                    <div className="space-y-1.5">
                        {safeLogs.slice(0, 8).map((l) => (
                            <div
                                key={l.id}
                                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-100 bg-slate-50 px-3 py-1.5 text-[11px]"
                            >
                                <span>
                                    <strong>{l.direction === 'inbound' ? 'Entrante' : 'Saliente'}</strong> · +
                                    {l.phone_e164} · {l.template_name ?? 'mensaje'}
                                </span>
                                <StatusPill
                                    label={l.status}
                                    variant={
                                        l.status === 'failed'
                                            ? 'rose'
                                            : l.status === 'delivered' || l.status === 'read' || l.status === 'sent'
                                              ? 'emerald'
                                              : 'slate'
                                    }
                                />
                            </div>
                        ))}
                    </div>
                </div>
            )}
        </SectionCard>
    );
}
