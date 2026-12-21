import { Form } from '@inertiajs/react';
import { useState } from 'react';
import { SectionCard } from './UiPrimitives';

export type PlatformIntegrationsData = {
    values: Record<string, string>;
    configured: Record<string, boolean>;
    whatsapp_webhook_url: string;
    mercadopago_webhook_url: string;
    mercadopago_oauth_redirect_uri: string;
    google_redirect_uri?: string;
    google_webhook_url?: string;
};

type FieldDef = {
    key: string;
    label: string;
    placeholder: string;
    isSecret?: boolean;
    help?: string;
    options?: { value: string; label: string }[];
};

const KEEP_SECRET_HELP = 'Deja los asteriscos (********) para conservar el valor cifrado actual.';

const META_FIELDS: FieldDef[] = [
    { key: 'META_APP_ID', label: 'Meta App ID', placeholder: 'Ej. 1234567890123456' },
    { key: 'META_CONFIG_ID', label: 'Meta Config ID (Embedded Signup v4)', placeholder: 'Ej. 9876543210987654' },
    { key: 'META_GRAPH_VERSION', label: 'Graph API Version', placeholder: 'v24.0' },
    { key: 'META_APP_SECRET', label: 'Meta App Secret', placeholder: 'App Secret de Meta', isSecret: true, help: KEEP_SECRET_HELP },
    { key: 'META_VERIFY_TOKEN', label: 'Meta Webhook Verify Token', placeholder: 'Token inventado para verificar webhook', isSecret: true, help: KEEP_SECRET_HELP },
    { key: 'META_SYSTEM_TOKEN', label: 'Meta System User Token', placeholder: 'Token permanente de Business Manager', isSecret: true, help: KEEP_SECRET_HELP },
];

const MP_FIELDS: FieldDef[] = [
    {
        key: 'MERCADO_PAGO_ENVIRONMENT',
        label: 'Entorno de cobro',
        placeholder: 'sandbox',
        options: [
            { value: 'sandbox', label: 'Sandbox (Pruebas)' },
            { value: 'production', label: 'Production (Cobros reales)' },
        ],
    },
    { key: 'MERCADO_PAGO_CLIENT_ID', label: 'Client ID (App ID)', placeholder: 'Ej. 1234567890123456' },
    { key: 'MERCADO_PAGO_CLIENT_SECRET', label: 'Client Secret', placeholder: 'Secret de la app Mercado Pago', isSecret: true, help: KEEP_SECRET_HELP },
    { key: 'MERCADO_PAGO_WEBHOOK_SIGNING_SECRET', label: 'Secreto de firma Webhooks (HMAC)', placeholder: 'Secreto de Webhooks', isSecret: true, help: KEEP_SECRET_HELP },
    {
        key: 'MERCADO_PAGO_ACCESS_TOKEN',
        label: 'Access Token Plataforma (Checkout Pro Planes)',
        placeholder: 'APP_USR-...',
        isSecret: true,
        help: 'Usado exclusivamente para cobrar planes SaaS de Omnia con Checkout Pro. ' + KEEP_SECRET_HELP,
    },
    {
        key: 'MERCADO_PAGO_OAUTH_REDIRECT_URI',
        label: 'Redirect URI OAuth (opcional)',
        placeholder: 'Se autocompleta con la URL del dominio',
    },
];

const AI_FIELDS: FieldDef[] = [
    { key: 'PLATFORM_GEMINI_API_KEY', label: 'Google Gemini API Key', placeholder: 'AIza...', isSecret: true, help: KEEP_SECRET_HELP },
    { key: 'PLATFORM_OPENAI_API_KEY', label: 'OpenAI API Key', placeholder: 'sk-...', isSecret: true, help: KEEP_SECRET_HELP },
    { key: 'PLATFORM_ANTHROPIC_API_KEY', label: 'Anthropic Claude API Key', placeholder: 'sk-ant-...', isSecret: true, help: KEEP_SECRET_HELP },
];

const PRINT_AGENT_FIELDS: FieldDef[] = [
    { key: 'PRINT_AGENT_LATEST_VERSION', label: 'Versión oficial (Agente Windows)', placeholder: 'Ej. 1.5.0' },
    { key: 'PRINT_AGENT_WINDOWS_URL', label: 'URL de descarga del ejecutable (.exe)', placeholder: 'https://.../omnia-print-agent-windows-amd64.exe' },
    { key: 'PRINT_AGENT_WINDOWS_SHA256', label: 'Checksum SHA-256', placeholder: 'Hash SHA-256 del ejecutable' },
    { key: 'PRINT_AGENT_RELEASE_NOTES', label: 'Notas de la versión', placeholder: 'Mejoras o cambios de esta versión' },
];

const GOOGLE_CALENDAR_FIELDS: FieldDef[] = [
    {
        key: 'GOOGLE_CALENDAR_ENABLED',
        label: 'Estado de Google Calendar',
        placeholder: 'true',
        options: [
            { value: 'true', label: 'Habilitado' },
            { value: 'false', label: 'Deshabilitado' },
        ],
    },
    { key: 'GOOGLE_CLIENT_ID', label: 'Google Client ID', placeholder: '123456789-xxxx.apps.googleusercontent.com' },
    { key: 'GOOGLE_CLIENT_SECRET', label: 'Google Client Secret', placeholder: 'GOCSPX-...', isSecret: true, help: KEEP_SECRET_HELP },
    { key: 'GOOGLE_REDIRECT_URI', label: 'Redirect URI OAuth (opcional)', placeholder: 'Se autocompleta con el dominio' },
    { key: 'GOOGLE_WEBHOOK_TOKEN', label: 'Google Webhook Token', placeholder: 'Token secreto para notificaciones push', isSecret: true, help: KEEP_SECRET_HELP },
];

function CopyRow({ label, url }: { label: string; url: string }) {
    const [copied, setCopied] = useState(false);
    const copy = async () => {
        try {
            await navigator.clipboard.writeText(url);
            setCopied(true);
            setTimeout(() => setCopied(false), 1800);
        } catch {
            // Clipboard may be unavailable outside HTTPS
        }
    };
    return (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-sky-200 bg-sky-50/70 px-3 py-2 text-xs">
            <div className="min-w-0">
                <div className="font-semibold text-sky-900">{label}</div>
                <div className="truncate font-mono text-[11px] text-sky-800">{url}</div>
            </div>
            <button
                type="button"
                onClick={() => void copy()}
                className="shrink-0 rounded-lg border border-sky-300 bg-white px-2.5 py-1 text-[11px] font-semibold text-sky-800 hover:bg-sky-100"
            >
                {copied ? 'Copiado ✓' : 'Copiar URL'}
            </button>
        </div>
    );
}

function renderField(def: FieldDef, values: Record<string, string>, configured: Record<string, boolean>) {
    const val = values[def.key] ?? '';
    const isSet = Boolean(configured[def.key]);
    const displayVal = def.isSecret ? (isSet ? '********' : '') : val;
    return (
        <div key={`${def.key}:${isSet ? '1' : '0'}:${displayVal}`}>
            <div className="flex items-center justify-between">
                <label className="text-xs font-semibold text-slate-700">{def.label}</label>
                {def.isSecret && (
                    <span className={`text-[10px] font-bold ${isSet ? 'text-emerald-700' : 'text-slate-400'}`}>
                        {isSet ? 'Configurado (cifrado) · ********' : 'Sin configurar'}
                    </span>
                )}
            </div>
            {def.options ? (
                <select
                    name={def.key}
                    defaultValue={val || def.options[0].value}
                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                >
                    {def.options.map((o) => (
                        <option key={o.value} value={o.value}>
                            {o.label}
                        </option>
                    ))}
                </select>
            ) : (
                <input
                    name={def.key}
                    type={def.isSecret ? 'password' : 'text'}
                    defaultValue={displayVal}
                    autoComplete={def.isSecret ? 'new-password' : 'off'}
                    placeholder={def.isSecret && isSet ? '********' : def.placeholder}
                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                />
            )}
            {def.help && <p className="mt-1 text-[11px] text-slate-500">{def.help}</p>}
        </div>
    );
}

export default function AdminIntegrationsTab({ data }: { data?: PlatformIntegrationsData }) {
    const values = data?.values ?? {};
    const configured = data?.configured ?? {};
    const waWebhook = data?.whatsapp_webhook_url ?? '/api/webhooks/whatsapp';
    const mpWebhook = data?.mercadopago_webhook_url ?? '/api/webhooks/mercadopago';
    const mpRedirect = data?.mercadopago_oauth_redirect_uri ?? '/api/tenants/integrations/mercadopago/oauth/callback';
    const gcalRedirect = data?.google_redirect_uri ?? '/agenda/google/callback';
    const gcalWebhook = data?.google_webhook_url ?? '/api/webhooks/google-calendar';

    return (
        <div className="space-y-5">
            <div className="rounded-2xl border border-emerald-200 bg-emerald-50/70 p-4 text-xs text-emerald-950">
                <strong>Credenciales maestras cifradas (AES-256):</strong> Los secretos nunca se muestran a los tenants.
                Cada clínica conecta su WhatsApp mediante <strong>Embedded Signup v4</strong> y su cuenta de Mercado
                Pago mediante <strong>OAuth PKCE</strong>.
            </div>

            <Form action="/admin/integraciones" method="post">
                {({ processing }) => (
                    <SectionCard
                        title="WhatsApp Cloud API (Meta Platform)"
                        subtitle="App global para Embedded Signup v4+, registro de números y webhook unificado"
                    >
                        <div className="mb-4 space-y-2">
                            <CopyRow label="Webhook URL para pegar en Meta Developers" url={waWebhook} />
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            {META_FIELDS.map((f) => renderField(f, values, configured))}
                        </div>
                        <div className="mt-4 flex justify-end border-t border-slate-100 pt-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-xl bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                            >
                                {processing ? 'Guardando...' : 'Guardar Meta WhatsApp'}
                            </button>
                        </div>
                    </SectionCard>
                )}
            </Form>

            <Form action="/admin/integraciones" method="post">
                {({ processing }) => (
                    <SectionCard
                        title="Mercado Pago (Checkout Pro Planes + OAuth / Point API Tenants)"
                        subtitle="Cobro automático de suscripciones SaaS y conexión de terminales físicas de cada clínica"
                    >
                        <div className="mb-4 grid gap-2 sm:grid-cols-2">
                            <CopyRow label="Webhook URL (topics: payment y order)" url={mpWebhook} />
                            <CopyRow label="Redirect URI OAuth (PKCE)" url={mpRedirect} />
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            {MP_FIELDS.map((f) => renderField(f, values, configured))}
                        </div>
                        <div className="mt-4 flex justify-end border-t border-slate-100 pt-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-xl bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                            >
                                {processing ? 'Guardando...' : 'Guardar Mercado Pago'}
                            </button>
                        </div>
                    </SectionCard>
                )}
            </Form>

            <Form action="/admin/integraciones" method="post">
                {({ processing }) => (
                    <SectionCard
                        title="IA Compartida — Créditos Omnia (Gemini, OpenAI, Anthropic)"
                        subtitle="Opcionales: se usan cuando una clínica elige créditos de plataforma en lugar de su propia API key (BYOK)"
                    >
                        <div className="grid gap-3 sm:grid-cols-3">
                            {AI_FIELDS.map((f) => renderField(f, values, configured))}
                        </div>
                        <div className="mt-4 flex justify-end border-t border-slate-100 pt-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-xl bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                            >
                                {processing ? 'Guardando...' : 'Guardar Proveedores de IA'}
                            </button>
                        </div>
                    </SectionCard>
                )}
            </Form>

            <Form action="/admin/integraciones" method="post">
                {({ processing }) => (
                    <SectionCard
                        title="Google Calendar (Agenda Bidireccional + Google Meet)"
                        subtitle="Credenciales OAuth 2.0 globales para que cada médico sincronice su agenda desde /agenda."
                    >
                        <div className="mb-4 grid gap-2 sm:grid-cols-2">
                            <CopyRow label="Redirect URI OAuth para Google Cloud Console" url={gcalRedirect} />
                            <CopyRow label="Webhook URL (push notifications)" url={gcalWebhook} />
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            {GOOGLE_CALENDAR_FIELDS.map((f) => renderField(f, values, configured))}
                        </div>
                        <div className="mt-4 flex justify-end border-t border-slate-100 pt-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-xl bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                            >
                                {processing ? 'Guardando...' : 'Guardar Google Calendar'}
                            </button>
                        </div>
                    </SectionCard>
                )}
            </Form>

            <Form action="/admin/integraciones" method="post">
                {({ processing }) => (
                    <SectionCard
                        title="Agente de Impresión Windows (Versión Oficial y Descarga)"
                        subtitle="Los tenants verán el botón de descarga versionado en Integraciones → Agente de Impresión y se alertará si un equipo está desactualizado."
                    >
                        <div className="grid gap-3 md:grid-cols-2">
                            {PRINT_AGENT_FIELDS.map((def) => renderField(def, values, configured))}
                        </div>
                        <div className="mt-4 flex justify-end border-t border-slate-100 pt-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-xl bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                            >
                                {processing ? 'Guardando...' : 'Guardar Agente de Impresión'}
                            </button>
                        </div>
                    </SectionCard>
                )}
            </Form>
        </div>
    );
}
