import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { SectionCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Connection = {
    id: number;
    waba_id: string | null;
    phone_number_id: string | null;
    display_phone_number: string | null;
    display_name: string | null;
    has_access_token: boolean;
    connection_mode: 'cloud_api' | 'coexistence' | 'bsp' | string;
    automation_mode: 'automatico' | 'asistido' | 'manual' | 'pausado' | string;
    status: 'not_configured' | 'pending' | 'connected' | 'degraded' | 'disconnected' | string;
    last_webhook_at: string | null;
};

type MetaPublic = {
    app_id: string;
    config_id: string;
    graph_version: string;
};

const META_ORIGINS = ['https://www.facebook.com', 'https://web.facebook.com'];

function statusBadge(status: string) {
    switch (status) {
        case 'connected':
            return <StatusPill label="Conectado" variant="emerald" />;
        case 'pending':
            return <StatusPill label="Pendiente" variant="amber" />;
        case 'degraded':
            return <StatusPill label="Degradado" variant="amber" />;
        case 'disconnected':
            return <StatusPill label="Desconectado" variant="rose" />;
        default:
            return <StatusPill label="Sin configurar" variant="slate" />;
    }
}

declare global {
    interface Window {
        FB?: {
            init: (cfg: Record<string, unknown>) => void;
            login: (cb: (resp: unknown) => void, opts: Record<string, unknown>) => void;
        };
        fbAsyncInit?: () => void;
    }
}

export default function WhatsAppBusinessSettings({
    connection = null,
    meta_public,
    clinic_name = 'Omnia Clinical',
}: {
    connection?: Connection | null;
    meta_public?: MetaPublic;
    clinic_name?: string;
}) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    const [wabaId, setWabaId] = useState(connection?.waba_id ?? '');
    const [phoneNumberId, setPhoneNumberId] = useState(connection?.phone_number_id ?? '');
    const [fbLoaded, setFbLoaded] = useState(false);
    const [signupMsg, setSignupMsg] = useState('');

    const appId = meta_public?.app_id ?? '';
    const configId = meta_public?.config_id ?? '';
    const graphVersion = meta_public?.graph_version || 'v24.0';

    useEffect(() => {
        if (!appId) return;
        const onMessage = (event: MessageEvent) => {
            if (!META_ORIGINS.includes(event.origin) || typeof event.data !== 'string') return;
            try {
                const payload = JSON.parse(event.data) as {
                    type?: string;
                    event?: string;
                    data?: { waba_id?: string; phone_number_id?: string };
                };
                if (payload.type !== 'WA_EMBEDDED_SIGNUP') return;
                if (payload.event !== 'FINISH' && payload.event !== 'FINISH_WHATSAPP_BUSINESS_APP_ONBOARDING') return;
                if (payload.data?.waba_id && /^\d+$/.test(payload.data.waba_id)) {
                    setWabaId(payload.data.waba_id);
                }
                if (payload.data?.phone_number_id && /^\d+$/.test(payload.data.phone_number_id)) {
                    setPhoneNumberId(payload.data.phone_number_id);
                }
                setSignupMsg('Cuenta seleccionada en Meta. Presiona "Guardar configuración" para confirmar la vinculación.');
            } catch {
                // Ignore unrelated cross-window messages
            }
        };
        window.addEventListener('message', onMessage);

        if (window.FB) {
            setFbLoaded(true);
        } else {
            window.fbAsyncInit = () => {
                window.FB?.init({
                    appId,
                    cookie: true,
                    xfbml: true,
                    version: graphVersion,
                });
                setFbLoaded(true);
            };
            if (!document.getElementById('facebook-jssdk')) {
                const js = document.createElement('script');
                js.id = 'facebook-jssdk';
                js.src = 'https://connect.facebook.net/en_US/sdk.js';
                js.async = true;
                document.body.appendChild(js);
            }
        }
        return () => window.removeEventListener('message', onMessage);
    }, [appId, graphVersion]);

    const embeddedSignupExtras = JSON.stringify({
        version: 'v4',
        sessionInfoVersion: '3',
        featureType: 'whatsapp_business_app_onboarding',
    });
    const redirectUri =
        typeof window !== 'undefined' ? window.location.origin : 'https://omniaclinical.hexalux.mx';
    const embeddedSignupURL =
        appId && configId
            ? `https://business.facebook.com/messaging/whatsapp/onboard/?app_id=${encodeURIComponent(appId)}&config_id=${encodeURIComponent(configId)}&extras=${encodeURIComponent(embeddedSignupExtras)}&redirect_uri=${encodeURIComponent(redirectUri)}`
            : '';

    const startEmbeddedSignup = () => {
        if (!window.FB || !configId) return;
        window.FB.login(
            () => {
                // Final IDs arrive through the WA_EMBEDDED_SIGNUP postMessage event.
            },
            {
                config_id: configId,
                response_type: 'code',
                override_default_response_type: true,
                extras: {
                    version: 'v4',
                    sessionInfoVersion: '3',
                    featureType: 'whatsapp_business_app_onboarding',
                },
            },
        );
    };

    return (
        <ClinicalLayout title="WhatsApp Business (Embedded Signup v4+)">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}

                <SectionCard
                    title="Conexión con WhatsApp Business"
                    subtitle={`Clínica: ${clinic_name} · Meta Graph ${graphVersion}`}
                >
                    <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-wrap items-center gap-3 text-xs text-slate-600">
                            {statusBadge(connection?.status ?? 'not_configured')}
                            <span>
                                Phone ID: <strong className="font-mono">{connection?.phone_number_id || '—'}</strong>
                            </span>
                            <span>
                                WABA ID: <strong className="font-mono">{connection?.waba_id || '—'}</strong>
                            </span>
                            <span>
                                Último webhook:{' '}
                                <strong>
                                    {connection?.last_webhook_at
                                        ? new Date(connection.last_webhook_at).toLocaleString('es-MX')
                                        : 'sin dato'}
                                </strong>
                            </span>
                        </div>
                        <Link
                            href="/mensajes"
                            className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Abrir Bandeja de Mensajes →
                        </Link>
                    </div>

                    {appId && configId ? (
                        <div className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-blue-200 bg-blue-50/70 p-4">
                            <div className="text-xs text-blue-950">
                                <div className="font-semibold">Conectar con Facebook (Embedded Signup v4+)</div>
                                <p className="mt-0.5 text-blue-900/80">
                                    Da de alta tu número de WhatsApp Business o usa Coexistencia sin salir de Omnia.
                                </p>
                            </div>
                            <div className="flex flex-wrap items-center gap-2">
                                <a
                                    href={embeddedSignupURL}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="rounded-xl bg-[#1877F2] px-4 py-2 text-xs font-semibold text-white hover:bg-blue-700"
                                >
                                    Conectar con Facebook (v4)
                                </a>
                                {fbLoaded && (
                                    <button
                                        type="button"
                                        onClick={startEmbeddedSignup}
                                        className="rounded-xl border border-blue-300 bg-white px-3 py-2 text-xs font-semibold text-blue-800 hover:bg-blue-100"
                                    >
                                        Popup integrado
                                    </button>
                                )}
                            </div>
                        </div>
                    ) : (
                        <div className="mb-5 rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-900">
                            El administrador de la plataforma aún no ha configurado <code>META_APP_ID</code> y{' '}
                            <code>META_CONFIG_ID</code> en <strong>/admin → Integraciones Globales</strong>. Puedes
                            guardar tus IDs manualmente mientras tanto.
                        </div>
                    )}

                    {signupMsg && (
                        <div className="mb-4 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs text-emerald-900">
                            {signupMsg}
                        </div>
                    )}

                    <Form action="/configuracion/whatsapp" method="post" className="space-y-4">
                        {({ processing }) => (
                            <>
                                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">WABA ID</label>
                                        <input
                                            name="waba_id"
                                            value={wabaId}
                                            onChange={(e) => setWabaId(e.target.value)}
                                            placeholder="Ej. 102938475610293"
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Phone Number ID
                                        </label>
                                        <input
                                            name="phone_number_id"
                                            value={phoneNumberId}
                                            onChange={(e) => setPhoneNumberId(e.target.value)}
                                            placeholder="Ej. 109283746519283"
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Número visible (521...)
                                        </label>
                                        <input
                                            name="display_phone_number"
                                            defaultValue={connection?.display_phone_number ?? ''}
                                            placeholder="521..."
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Nombre visible de la clínica
                                        </label>
                                        <input
                                            name="display_name"
                                            defaultValue={connection?.display_name ?? clinic_name}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Modo de conexión
                                        </label>
                                        <select
                                            name="connection_mode"
                                            defaultValue={connection?.connection_mode ?? 'cloud_api'}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="cloud_api">Cloud API</option>
                                            <option value="coexistence">Coexistencia (app y API)</option>
                                            <option value="bsp">BSP / Partner</option>
                                        </select>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Modo de atención (Bandeja / IA)
                                        </label>
                                        <select
                                            name="automation_mode"
                                            defaultValue={connection?.automation_mode ?? 'manual'}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="manual">Manual (tu equipo contesta)</option>
                                            <option value="asistido">Asistido (IA sugiere borrador)</option>
                                            <option value="automatico">Automático (IA agenda / informa)</option>
                                            <option value="pausado">Pausado</option>
                                        </select>
                                    </div>
                                </div>

                                <div>
                                    <label className="block text-xs font-semibold text-slate-700">
                                        Access Token propio (opcional — si se deja vacío usa el System User Token de plataforma)
                                    </label>
                                    <input
                                        name="access_token"
                                        type="password"
                                        autoComplete="new-password"
                                        placeholder={connection?.has_access_token ? '******** (configurado)' : 'EAA...'}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>

                                <div className="flex justify-end">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                    >
                                        {processing ? 'Guardando...' : 'Guardar configuración'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </SectionCard>

                <SectionCard
                    title="Registrar número con Meta (PIN 6 dígitos)"
                    subtitle="Meta exige activar la verificación en dos pasos con un PIN de 6 dígitos antes de enviar mensajes"
                >
                    <Form action="/configuracion/whatsapp/registrar" method="post" className="flex flex-wrap items-end gap-3">
                        {({ processing, errors }) => (
                            <>
                                <div>
                                    <label className="block text-xs font-semibold text-slate-700">PIN (6 dígitos)</label>
                                    <input
                                        name="pin"
                                        required
                                        maxLength={6}
                                        inputMode="numeric"
                                        placeholder="123456"
                                        className="mt-1 w-36 rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                    />
                                    {errors.pin && <p className="mt-1 text-xs text-rose-600">{errors.pin}</p>}
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing || !connection?.phone_number_id}
                                    className="rounded-lg bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                                >
                                    {processing ? 'Registrando...' : 'Registrar número'}
                                </button>
                            </>
                        )}
                    </Form>
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
