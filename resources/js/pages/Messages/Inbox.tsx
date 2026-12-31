import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { EmptyState, SectionCard, StatusPill } from '../../components/UiPrimitives';
import { SparklesIcon } from '../../components/UiIcons';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Conversation = {
    id: number;
    contact_phone: string;
    contact_name: string | null;
    status: string;
    last_message_preview: string | null;
    last_message_at: string | null;
    last_inbound_at: string | null;
    unread_count: number;
};

type Message = {
    id: number;
    direction: 'inbound' | 'outbound' | string;
    body: string;
    delivery_status: string | null;
    sender_type: string;
    created_at: string;
};

type Connection = {
    status: string;
    automation_mode: string;
    display_phone_number: string | null;
};

function isWindowOpen(lastInboundAt: string | null): boolean {
    if (!lastInboundAt) return false;
    const ms = Date.now() - new Date(lastInboundAt).getTime();
    return ms >= 0 && ms <= 24 * 60 * 60 * 1000;
}

export default function MessagesInbox({
    conversations = [],
    selected_conv_id = 0,
    messages = [],
    connection = null,
}: {
    conversations?: Conversation[] | null;
    selected_conv_id?: number;
    messages?: Message[] | null;
    connection?: Connection | null;
}) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    const safeConvs = conversations ?? [];
    const safeMsgs = messages ?? [];
    const selected = safeConvs.find((c) => c.id === selected_conv_id) ?? null;
    const windowOpen = selected ? isWindowOpen(selected.last_inbound_at) : false;

    const [draftReply, setDraftReply] = useState('');
    const [aiLoading, setAiLoading] = useState(false);
    const [aiMeta, setAiMeta] = useState('');
    const [aiError, setAiError] = useState('');

    const suggestWithAI = async () => {
        if (!selected) return;
        setAiLoading(true);
        setAiError('');
        setAiMeta('');
        try {
            const resp = await fetch(`/mensajes/${selected.id}/sugerir-ia`, {
                method: 'POST',
                headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
            });
            const data = (await resp.json()) as { suggestion?: string; provider?: string; model?: string; error?: string };
            if (!resp.ok || !data.suggestion) {
                setAiError(data.error || 'No se pudo generar la sugerencia.');
            } else {
                setDraftReply(data.suggestion);
                setAiMeta(`Sugerido por ${data.provider} (${data.model}) — revisa antes de enviar.`);
            }
        } catch {
            setAiError('Error de red al consultar el Motor de IA.');
        } finally {
            setAiLoading(false);
        }
    };

    return (
        <ClinicalLayout title="Mensajes — Bandeja WhatsApp Business">
            <div className="space-y-4">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}

                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-2 text-xs text-slate-600">
                        <StatusPill
                            label={connection?.status === 'connected' ? 'WhatsApp conectado' : 'Sin conectar'}
                            variant={connection?.status === 'connected' ? 'emerald' : 'amber'}
                        />
                        {connection?.automation_mode && (
                            <span className="rounded-full bg-slate-100 px-2.5 py-0.5 font-semibold text-slate-700">
                                Modo: {connection.automation_mode}
                            </span>
                        )}
                    </div>
                    <Link
                        href="/configuracion/whatsapp"
                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        Configurar WhatsApp / Embedded Signup
                    </Link>
                </div>

                <div className="grid gap-4 lg:grid-cols-3">
                    <SectionCard title={`Conversaciones (${safeConvs.length})`} subtitle="Pacientes y contactos recientes">
                        {safeConvs.length === 0 ? (
                            <EmptyState message="Aún no hay mensajes entrantes de WhatsApp." />
                        ) : (
                            <div className="space-y-1.5">
                                {safeConvs.map((c) => {
                                    const active = c.id === selected_conv_id;
                                    return (
                                        <Link
                                            key={c.id}
                                            href={`/mensajes?conv_id=${c.id}`}
                                            className={`block rounded-xl border p-3 text-xs transition ${
                                                active
                                                    ? 'border-clinical-500 bg-clinical-50/70'
                                                    : 'border-slate-200 bg-white hover:bg-slate-50'
                                            }`}
                                        >
                                            <div className="flex items-center justify-between gap-2">
                                                <span className="truncate font-semibold text-slate-900">
                                                    {c.contact_name || c.contact_phone}
                                                </span>
                                                {c.unread_count > 0 && (
                                                    <span className="rounded-full bg-emerald-600 px-2 py-0.5 text-xs font-bold text-white">
                                                        {c.unread_count}
                                                    </span>
                                                )}
                                            </div>
                                            <div className="mt-0.5 truncate text-slate-500">
                                                {c.last_message_preview || 'Sin mensajes'}
                                            </div>
                                        </Link>
                                    );
                                })}
                            </div>
                        )}
                    </SectionCard>

                    <div className="lg:col-span-2">
                        <SectionCard
                            title={selected ? selected.contact_name || selected.contact_phone : 'Selecciona un chat'}
                            subtitle={selected ? selected.contact_phone : 'Elige una conversación para ver el historial'}
                        >
                            {!selected ? (
                                <EmptyState message="No hay conversación seleccionada." />
                            ) : (
                                <div className="space-y-4">
                                    <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                                        <StatusPill
                                            label={windowOpen ? 'Ventana 24h abierta' : 'Ventana 24h cerrada (usa plantilla)'}
                                            variant={windowOpen ? 'emerald' : 'amber'}
                                        />
                                        <button
                                            type="button"
                                            onClick={() => void suggestWithAI()}
                                            disabled={aiLoading}
                                            className="inline-flex items-center gap-1.5 rounded-lg border border-indigo-300 bg-indigo-50 px-3 py-1 text-xs font-semibold text-indigo-800 hover:bg-indigo-100 disabled:opacity-50"
                                        >
                                            {!aiLoading && <SparklesIcon className="h-3.5 w-3.5" />}
                                            <span>{aiLoading ? 'Generando...' : 'Sugerir respuesta IA'}</span>
                                        </button>
                                    </div>
                                    {aiMeta && <p className="text-xs text-indigo-700">{aiMeta}</p>}
                                    {aiError && <p className="text-xs text-rose-600">{aiError}</p>}

                                    <div className="max-h-96 space-y-2 overflow-y-auto rounded-xl border border-slate-200 bg-slate-50 p-3">
                                        {safeMsgs.length === 0 ? (
                                            <p className="text-center text-xs text-slate-400">Sin mensajes registrados.</p>
                                        ) : (
                                            safeMsgs.map((m) => (
                                                <div
                                                    key={m.id}
                                                    className={`flex ${m.direction === 'outbound' ? 'justify-end' : 'justify-start'}`}
                                                >
                                                    <div
                                                        className={`max-w-[80%] rounded-2xl px-3.5 py-2 text-xs ${
                                                            m.direction === 'outbound'
                                                                ? 'bg-emerald-600 text-white'
                                                                : 'border border-slate-200 bg-white text-slate-900'
                                                        }`}
                                                    >
                                                        <p className="whitespace-pre-wrap">{m.body}</p>
                                                        <div
                                                            className={`mt-1 text-xs ${
                                                                m.direction === 'outbound'
                                                                    ? 'text-emerald-100'
                                                                    : 'text-slate-400'
                                                            }`}
                                                        >
                                                            {new Date(m.created_at).toLocaleString('es-MX')}
                                                            {m.delivery_status ? ` · ${m.delivery_status}` : ''}
                                                        </div>
                                                    </div>
                                                </div>
                                            ))
                                        )}
                                    </div>

                                    <Form
                                        action={`/mensajes/${selected.id}/responder`}
                                        method="post"
                                        onSuccess={() => {
                                            setDraftReply('');
                                            setAiMeta('');
                                        }}
                                        className="flex gap-2"
                                    >
                                        {({ processing }) => (
                                            <>
                                                <input
                                                    name="body"
                                                    required
                                                    value={draftReply}
                                                    onChange={(e) => setDraftReply(e.target.value)}
                                                    placeholder="Escribe una respuesta para el paciente..."
                                                    className="flex-1 rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                                />
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded-xl bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700 disabled:opacity-50"
                                                >
                                                    {processing ? 'Enviando...' : 'Enviar'}
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                </div>
                            )}
                        </SectionCard>
                    </div>
                </div>
            </div>
        </ClinicalLayout>
    );
}
