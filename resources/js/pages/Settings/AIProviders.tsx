import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { SectionCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type ModelOption = { value: string; label: string };

type AISettings = {
    provider: 'GEMINI' | 'ANTHROPIC' | 'OPENAI' | string;
    model: string;
    key_source: 'byok' | 'platform' | string;
    has_api_key: boolean;
    system_prompt: string | null;
    enabled: boolean;
};

const PROVIDERS = [
    { key: 'GEMINI', name: 'Google Gemini', desc: 'Modelos Gemini 4 y 3.8 Flash' },
    { key: 'ANTHROPIC', name: 'Anthropic Claude', desc: 'Modelos Claude 5.5 y Fable 5.2' },
    { key: 'OPENAI', name: 'OpenAI (ChatGPT)', desc: 'Modelos GPT-6 (Luna, Sol, Terra, Astra)' },
];

export default function AIProvidersSettings({
    settings = null,
    catalog = {},
    platform_available = {},
    default_prompt = '',
}: {
    settings?: AISettings | null;
    catalog?: Record<string, ModelOption[]>;
    platform_available?: Record<string, boolean>;
    default_prompt?: string;
}) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    const [provider, setProvider] = useState<string>(settings?.provider || 'GEMINI');
    const models = catalog[provider] ?? [];
    const [model, setModel] = useState<string>(
        settings?.provider === provider && settings?.model ? settings.model : models[0]?.value || '',
    );
    const [keySource, setKeySource] = useState<string>(settings?.key_source || 'byok');

    const handleSelectProvider = (next: string) => {
        setProvider(next);
        setModel((catalog[next] ?? [])[0]?.value || '');
    };

    return (
        <ClinicalLayout title="Motor de IA Multi-Proveedor">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}

                <div className="rounded-2xl border border-sky-200 bg-sky-50/70 p-4 text-xs text-sky-950">
                    <strong>Protección sanitaria (NOM-024 / NOM-241-SSA1-2025):</strong> El asistente virtual de IA en
                    WhatsApp opera únicamente para <strong>recepción administrativa, horarios y citas</strong>. Nunca
                    emite diagnósticos ni prescribe medicamentos.
                </div>

                <SectionCard
                    title="Configurar proveedor de Inteligencia Artificial"
                    subtitle="Elige Google Gemini, Anthropic Claude u OpenAI con tu propia llave (BYOK cifrada AES-256) o Créditos Omnia"
                >
                    <div className="mb-4 flex items-center justify-between">
                        <StatusPill
                            label={settings?.enabled ? `Activo · ${settings.provider} (${settings.model})` : 'Desactivado'}
                            variant={settings?.enabled ? 'emerald' : 'slate'}
                        />
                        <Link
                            href="/mensajes"
                            className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Probar en Bandeja /mensajes →
                        </Link>
                    </div>

                    <Form action="/configuracion/ia" method="post" className="space-y-5">
                        {({ processing, errors }) => (
                            <>
                                <input type="hidden" name="provider" value={provider} />

                                <div className="grid gap-3 sm:grid-cols-3">
                                    {PROVIDERS.map((p) => {
                                        const active = provider === p.key;
                                        return (
                                            <button
                                                key={p.key}
                                                type="button"
                                                onClick={() => handleSelectProvider(p.key)}
                                                className={`rounded-xl border p-4 text-left transition ${
                                                    active
                                                        ? 'border-clinical-600 bg-clinical-50 ring-2 ring-clinical-600/20'
                                                        : 'border-slate-200 bg-white hover:bg-slate-50'
                                                }`}
                                            >
                                                <div className="flex items-center justify-between">
                                                    <span className="text-sm font-bold text-slate-900">{p.name}</span>
                                                    {platform_available[p.key] && (
                                                        <span className="rounded bg-emerald-50 px-1.5 py-0.5 text-[10px] font-bold text-emerald-700">
                                                            Créditos OK
                                                        </span>
                                                    )}
                                                </div>
                                                <p className="mt-1 text-xs text-slate-500">{p.desc}</p>
                                            </button>
                                        );
                                    })}
                                </div>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">Modelo vigente (2026)</label>
                                        <select
                                            name="model"
                                            value={model}
                                            onChange={(e) => setModel(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            {models.map((m) => (
                                                <option key={m.value} value={m.value}>
                                                    {m.label}
                                                </option>
                                            ))}
                                        </select>
                                        {errors.model && <p className="mt-1 text-xs text-rose-600">{errors.model}</p>}
                                    </div>

                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">Origen de la API Key</label>
                                        <select
                                            name="key_source"
                                            value={keySource}
                                            onChange={(e) => setKeySource(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="byok">Mi propia API Key (BYOK — cifrada AES-256)</option>
                                            <option value="platform">
                                                Créditos Omnia (llave global{' '}
                                                {platform_available[provider] ? 'disponible' : 'pendiente'})
                                            </option>
                                        </select>
                                    </div>
                                </div>

                                {keySource === 'byok' && (
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            API Key propia de {provider}
                                        </label>
                                        <input
                                            name="api_key"
                                            type="password"
                                            autoComplete="new-password"
                                            placeholder={
                                                settings?.has_api_key
                                                    ? '******** (guardada — déjalo vacío para conservar)'
                                                    : 'Pega tu API Key'
                                            }
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                                        />
                                    </div>
                                )}

                                <div>
                                    <label className="block text-xs font-semibold text-slate-700">
                                        Instrucciones adicionales de tu clínica (horarios, dirección, políticas)
                                    </label>
                                    <textarea
                                        name="system_prompt"
                                        rows={3}
                                        defaultValue={settings?.system_prompt ?? ''}
                                        placeholder="Ej. Atendemos lunes a sábado de 9:00 a 19:00 hrs en Av. Reforma 123..."
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <p className="mt-1 text-[11px] text-slate-400">
                                        Regla base aplicada siempre: {default_prompt}
                                    </p>
                                </div>

                                <label className="flex items-center gap-2 text-xs font-semibold text-slate-800">
                                    <input
                                        type="checkbox"
                                        name="enabled"
                                        value="true"
                                        defaultChecked={Boolean(settings?.enabled)}
                                    />
                                    Habilitar Motor de IA para sugerencias y respuestas en WhatsApp
                                </label>

                                <div className="flex justify-end">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-5 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                    >
                                        {processing ? 'Guardando...' : 'Guardar Motor de IA'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
