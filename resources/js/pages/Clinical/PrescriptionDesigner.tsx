import { Form } from '@inertiajs/react';
import { type DragEvent, useMemo, useState } from 'react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type RxVariable = {
    key: string;
    label: string;
    category: string;
    required: boolean;
    sample: string;
};

type RxLayout = {
    header: string[];
    patient: string[];
    body: string[];
    footer: string[];
};

type RxTemplate = {
    id: number;
    name: string;
    paper_size: 'media_carta' | 'carta' | string;
    preset_key: string;
    logo_url?: string | null;
    accent_color: string;
    layout: RxLayout;
    is_default: boolean;
    missing_keys?: string[];
};

type ZoneKey = keyof RxLayout;

const ZONES: { key: ZoneKey; label: string; hint: string }[] = [
    { key: 'header', label: 'Encabezado · Prescriptor y Clínica', hint: 'Logo, nombre del médico, cédula, dirección' },
    { key: 'patient', label: 'Datos del Paciente y Fecha', hint: 'Fecha, folio, paciente, edad, alergias, CIE-10' },
    { key: 'body', label: 'Cuerpo · Medicamentos', hint: 'Medicamentos, dosis, vía, frecuencia e indicaciones' },
    { key: 'footer', label: 'Pie · Firma y Verificación QR', hint: 'Firma autógrafa y código QR verificable' },
];

export default function PrescriptionDesigner({
    templates = [],
    presets = [],
    variables = [],
    mandatory = [],
}: {
    templates?: RxTemplate[] | null;
    presets?: RxTemplate[] | null;
    variables?: RxVariable[] | null;
    mandatory?: string[] | null;
}) {
    const safeSaved = templates ?? [];
    const safePresets = presets ?? [];
    const safeVars = variables ?? [];
    const safeMandatory = mandatory ?? [];

    const initial = safeSaved[0] ?? safePresets[0];
    const [activeId, setActiveId] = useState<number>(initial?.id > 0 ? initial.id : 0);
    const [name, setName] = useState<string>(initial?.name ?? 'Mi receta personalizada');
    const [paperSize, setPaperSize] = useState<string>(initial?.paper_size ?? 'media_carta');
    const [presetKey, setPresetKey] = useState<string>(initial?.preset_key ?? 'clasica');
    const [accentColor, setAccentColor] = useState<string>(initial?.accent_color ?? '#0f766e');
    const [logoUrl, setLogoUrl] = useState<string>(initial?.logo_url ?? '');
    const [isDefault, setIsDefault] = useState<boolean>(initial?.is_default ?? true);
    const [layout, setLayout] = useState<RxLayout>(
        initial?.layout ?? { header: [], patient: [], body: [], footer: [] },
    );
    const [dragVar, setDragVar] = useState<string | null>(null);
    const [saving, setSaving] = useState(false);
    const [notice, setNotice] = useState<string | null>(null);
    const [errorMsg, setErrorMsg] = useState<string | null>(null);

    const varByKey = useMemo(() => {
        const m = new Map<string, RxVariable>();
        for (const v of safeVars) m.set(v.key, v);
        return m;
    }, [safeVars]);

    const groupedVars = useMemo(() => {
        const g = new Map<string, RxVariable[]>();
        for (const v of safeVars) {
            const list = g.get(v.category) ?? [];
            list.push(v);
            g.set(v.category, list);
        }
        return Array.from(g.entries());
    }, [safeVars]);

    const missingKeys = useMemo(() => {
        const present = new Set<string>([
            ...layout.header,
            ...layout.patient,
            ...layout.body,
            ...layout.footer,
        ]);
        return safeMandatory.filter((k) => !present.has(k));
    }, [layout, safeMandatory]);

    const loadTemplate = (tpl: RxTemplate) => {
        setActiveId(tpl.id > 0 ? tpl.id : 0);
        setName(tpl.id > 0 ? tpl.name : `${tpl.name} (Personalizada)`);
        setPaperSize(tpl.paper_size);
        setPresetKey(tpl.preset_key);
        setAccentColor(tpl.accent_color || '#0f766e');
        setLogoUrl(tpl.logo_url ?? '');
        setIsDefault(tpl.is_default ?? false);
        setLayout({
            header: [...(tpl.layout?.header ?? [])],
            patient: [...(tpl.layout?.patient ?? [])],
            body: [...(tpl.layout?.body ?? [])],
            footer: [...(tpl.layout?.footer ?? [])],
        });
        setNotice(null);
        setErrorMsg(null);
    };

    const addVarToZone = (zone: ZoneKey, key: string) => {
        setLayout((prev) => {
            if (prev[zone].includes(key)) return prev;
            return { ...prev, [zone]: [...prev[zone], key] };
        });
    };

    const removeVarFromZone = (zone: ZoneKey, key: string) => {
        setLayout((prev) => ({
            ...prev,
            [zone]: prev[zone].filter((k) => k !== key),
        }));
    };

    const onDropZone = (ev: DragEvent<HTMLDivElement>, zone: ZoneKey) => {
        ev.preventDefault();
        const key = ev.dataTransfer.getData('text/plain') || dragVar;
        if (key && varByKey.has(key)) {
            addVarToZone(zone, key);
        }
        setDragVar(null);
    };

    const handleUploadLogo = async (file: File | null) => {
        if (!file) return;
        setErrorMsg(null);
        const fd = new FormData();
        fd.append('logo', file);
        try {
            const res = await fetch('/recetas/disenador/logo', { method: 'POST', body: fd });
            const data = (await res.json()) as { logo_url?: string; error?: string };
            if (data.logo_url) {
                setLogoUrl(data.logo_url);
                setNotice('Logotipo subido correctamente.');
            } else {
                setErrorMsg(data.error ?? 'No se pudo subir el logotipo.');
            }
        } catch {
            setErrorMsg('Error de red al subir el logotipo.');
        }
    };

    const handleSave = async () => {
        setSaving(true);
        setNotice(null);
        setErrorMsg(null);
        try {
            const res = await fetch('/recetas/disenador', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
                body: JSON.stringify({
                    id: activeId,
                    name,
                    paper_size: paperSize,
                    preset_key: presetKey,
                    logo_url: logoUrl,
                    accent_color: accentColor,
                    layout,
                    is_default: isDefault,
                }),
            });
            if (res.ok) {
                const saved = (await res.json()) as RxTemplate;
                setActiveId(saved.id);
                setNotice('Plantilla guardada correctamente.');
            } else {
                setErrorMsg('No se pudo guardar la plantilla.');
            }
        } catch {
            setErrorMsg('Error de red al guardar la plantilla.');
        } finally {
            setSaving(false);
        }
    };

    return (
        <ClinicalLayout title="Diseñador de Recetas Médicas (NOM-004 / RIS)">
            <div className="space-y-4">
                {notice && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-2.5 text-xs font-semibold text-emerald-800">
                        {notice}
                    </div>
                )}
                {errorMsg && (
                    <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-2.5 text-xs font-semibold text-rose-700">
                        {errorMsg}
                    </div>
                )}

                {/* Regulatory Compliance Bar */}
                <div
                    className={`flex flex-wrap items-center justify-between gap-2 rounded-xl border px-4 py-2.5 text-xs ${
                        missingKeys.length === 0
                            ? 'border-emerald-200 bg-emerald-50 text-emerald-900'
                            : 'border-amber-200 bg-amber-50 text-amber-950'
                    }`}
                >
                    {missingKeys.length === 0 ? (
                        <span>
                            <strong>Cumplimiento legal OK:</strong> incluye todos los campos obligatorios del{' '}
                            <strong>Reglamento de Insumos para la Salud (Arts. 29–31)</strong> y{' '}
                            <strong>NOM-004-SSA3-2012</strong>.
                        </span>
                    ) : (
                        <span>
                            <strong>Campos obligatorios faltantes:</strong>{' '}
                            {missingKeys.map((k) => varByKey.get(k)?.label ?? k).join(', ')}.
                        </span>
                    )}
                    <button
                        type="button"
                        onClick={handleSave}
                        disabled={saving}
                        className="rounded-xl bg-clinical-600 px-4 py-1.5 text-xs font-bold text-white hover:bg-clinical-700 disabled:opacity-50"
                    >
                        {saving ? 'Guardando...' : 'Guardar plantilla'}
                    </button>
                </div>

                {/* Preset & Saved Templates Strip */}
                <section className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                    <div className="flex flex-wrap items-center gap-2">
                        <span className="text-[11px] font-bold uppercase tracking-wide text-slate-500">
                            Plantillas base:
                        </span>
                        {safePresets.map((p) => (
                            <button
                                key={p.preset_key}
                                type="button"
                                onClick={() => loadTemplate(p)}
                                className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-semibold text-slate-800 transition hover:border-clinical-400 hover:bg-clinical-50"
                            >
                                {p.name}
                            </button>
                        ))}
                        {safeSaved.length > 0 && (
                            <>
                                <span className="ml-2 text-[11px] font-bold uppercase tracking-wide text-slate-500">
                                    Guardadas:
                                </span>
                                {safeSaved.map((s) => (
                                    <div key={s.id} className="inline-flex items-center gap-1">
                                        <button
                                            type="button"
                                            onClick={() => loadTemplate(s)}
                                            className={`rounded-xl border px-3 py-1.5 text-xs font-semibold ${
                                                activeId === s.id
                                                    ? 'border-clinical-600 bg-clinical-600 text-white'
                                                    : 'border-slate-200 bg-white text-slate-700'
                                            }`}
                                        >
                                            {s.name} {s.is_default ? '★' : ''}
                                        </button>
                                        <Form action={`/recetas/disenador/${s.id}`} method="delete">
                                            {() => (
                                                <button
                                                    type="submit"
                                                    title="Eliminar plantilla"
                                                    className="rounded-lg px-1.5 py-1 text-xs text-rose-600 hover:bg-rose-50"
                                                >
                                                    ×
                                                </button>
                                            )}
                                        </Form>
                                    </div>
                                ))}
                            </>
                        )}
                    </div>

                    <div className="mt-3 grid gap-3 border-t border-slate-100 pt-3 sm:grid-cols-4">
                        <input
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            placeholder="Nombre de la plantilla"
                            className="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-medium"
                        />
                        <select
                            value={paperSize}
                            onChange={(e) => setPaperSize(e.target.value)}
                            className="rounded-xl border border-slate-300 px-3 py-1.5 text-xs"
                        >
                            <option value="media_carta">Media Carta (14 × 21.6 cm)</option>
                            <option value="carta">Carta (21.6 × 27.9 cm)</option>
                        </select>
                        <label className="flex items-center gap-2 rounded-xl border border-slate-300 px-3 py-1.5 text-xs">
                            <span>Color:</span>
                            <input
                                type="color"
                                value={accentColor}
                                onChange={(e) => setAccentColor(e.target.value)}
                                className="h-5 w-8 cursor-pointer border-0 bg-transparent"
                            />
                            <label className="ml-auto flex items-center gap-1 text-[11px] font-semibold">
                                <input
                                    type="checkbox"
                                    checked={isDefault}
                                    onChange={(e) => setIsDefault(e.target.checked)}
                                />
                                Predeterminada
                            </label>
                        </label>
                        <label className="flex cursor-pointer items-center justify-center rounded-xl border border-dashed border-clinical-400 bg-clinical-50 px-3 py-1.5 text-xs font-semibold text-clinical-800 hover:bg-clinical-100">
                            <span>{logoUrl ? 'Cambiar logotipo' : '+ Subir logotipo'}</span>
                            <input
                                type="file"
                                accept="image/png,image/jpeg,image/webp"
                                className="hidden"
                                onChange={(e) => handleUploadLogo(e.target.files?.[0] ?? null)}
                            />
                        </label>
                    </div>
                </section>

                {/* 3-Column Designer: Variables | Drop Zones | Live Preview */}
                <div className="grid gap-4 xl:grid-cols-[260px_minmax(0,1fr)_380px]">
                    {/* Panel de Variables Arrastrables */}
                    <aside className="space-y-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <div>
                            <h3 className="text-xs font-bold uppercase tracking-wide text-slate-700">
                                Variables arrastrables
                            </h3>
                            <p className="text-[11px] text-slate-500">
                                Arrastra una variable hacia una sección del centro.
                            </p>
                        </div>
                        {groupedVars.map(([cat, list]) => (
                            <div key={cat} className="space-y-1.5">
                                <div className="text-[10px] font-bold uppercase tracking-wider text-slate-400">
                                    {cat}
                                </div>
                                {list.map((v) => (
                                    <div
                                        key={v.key}
                                        draggable
                                        onDragStart={(ev) => {
                                            setDragVar(v.key);
                                            ev.dataTransfer.setData('text/plain', v.key);
                                        }}
                                        onDragEnd={() => setDragVar(null)}
                                        className="flex cursor-grab items-center justify-between gap-2 rounded-xl border border-slate-200 bg-slate-50 px-2.5 py-1.5 text-xs font-medium text-slate-800 transition hover:border-clinical-400 hover:bg-clinical-50 active:cursor-grabbing"
                                    >
                                        <span className="truncate">{v.label}</span>
                                        {v.required && (
                                            <span className="shrink-0 rounded bg-amber-100 px-1 py-0.5 text-[9px] font-bold text-amber-800">
                                                LEY
                                            </span>
                                        )}
                                    </div>
                                ))}
                            </div>
                        ))}
                    </aside>

                    {/* Lienzo con 4 Zonas Drop */}
                    <section className="space-y-3">
                        {ZONES.map((z) => (
                            <div
                                key={z.key}
                                onDragOver={(ev) => ev.preventDefault()}
                                onDrop={(ev) => onDropZone(ev, z.key)}
                                className="rounded-2xl border-2 border-dashed border-slate-200 bg-white p-4 transition hover:border-clinical-400"
                            >
                                <div className="flex items-center justify-between gap-2">
                                    <div>
                                        <h4 className="text-xs font-bold text-slate-900">{z.label}</h4>
                                        <p className="text-[11px] text-slate-500">{z.hint}</p>
                                    </div>
                                    <select
                                        value=""
                                        onChange={(e) => {
                                            if (e.target.value) addVarToZone(z.key, e.target.value);
                                        }}
                                        className="rounded-lg border border-slate-200 bg-slate-50 px-2 py-1 text-[11px] font-medium text-slate-700"
                                    >
                                        <option value="">+ Agregar variable</option>
                                        {safeVars.map((v) => (
                                            <option key={v.key} value={v.key}>
                                                {v.label}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <div className="mt-3 flex flex-wrap gap-1.5">
                                    {layout[z.key].length === 0 ? (
                                        <span className="text-xs text-slate-400">
                                            Suelta variables aquí...
                                        </span>
                                    ) : (
                                        layout[z.key].map((key) => {
                                            const meta = varByKey.get(key);
                                            return (
                                                <span
                                                    key={key}
                                                    className="inline-flex items-center gap-1.5 rounded-full border border-clinical-200 bg-clinical-50 px-2.5 py-1 text-[11px] font-semibold text-clinical-900"
                                                >
                                                    <span>{meta?.label ?? key}</span>
                                                    <button
                                                        type="button"
                                                        onClick={() => removeVarFromZone(z.key, key)}
                                                        className="text-clinical-700 hover:text-rose-600"
                                                    >
                                                        ×
                                                    </button>
                                                </span>
                                            );
                                        })
                                    )}
                                </div>
                            </div>
                        ))}
                    </section>

                    {/* Vista Previa en Vivo */}
                    <aside className="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
                        <div className="mb-2 flex items-center justify-between">
                            <span className="text-[11px] font-bold uppercase tracking-wide text-slate-500">
                                Vista previa en vivo
                            </span>
                            <span className="text-[10px] font-mono text-slate-400">
                                {paperSize === 'carta' ? 'Carta' : 'Media Carta'}
                            </span>
                        </div>
                        <div className="rounded-xl border border-slate-300 bg-white p-4 text-[11px] text-slate-800 shadow-inner">
                            <div
                                className="border-b-2 pb-2.5"
                                style={{ borderColor: accentColor }}
                            >
                                {layout.header.includes('clinica_logo') && (
                                    <div className="mb-1.5">
                                        {logoUrl ? (
                                            <img
                                                src={logoUrl}
                                                alt="Logo"
                                                className="h-10 w-auto object-contain"
                                            />
                                        ) : (
                                            <div className="inline-block rounded border border-dashed border-slate-300 px-2 py-1 text-[9px] text-slate-400">
                                                LOGO CLÍNICA
                                            </div>
                                        )}
                                    </div>
                                )}
                                {layout.header
                                    .filter((k) => k !== 'clinica_logo')
                                    .map((k) => (
                                        <div
                                            key={k}
                                            className={
                                                k === 'medico_nombre'
                                                    ? 'text-xs font-bold'
                                                    : 'text-[10px] text-slate-600'
                                            }
                                            style={k === 'medico_nombre' ? { color: accentColor } : undefined}
                                        >
                                            {varByKey.get(k)?.sample ?? k}
                                        </div>
                                    ))}
                            </div>

                            <div className="mt-2.5 space-y-0.5 rounded-lg bg-slate-50 p-2 text-[10px]">
                                {layout.patient.map((k) => (
                                    <div key={k}>
                                        <strong>{varByKey.get(k)?.label}:</strong>{' '}
                                        {varByKey.get(k)?.sample ?? k}
                                    </div>
                                ))}
                            </div>

                            <div className="mt-3 min-h-[96px] space-y-1.5 border-y border-slate-100 py-3">
                                <div className="text-[10px] font-bold uppercase tracking-wider text-slate-400">
                                    Rx / Prescripción
                                </div>
                                {layout.body.map((k) => (
                                    <div key={k} className="leading-relaxed">
                                        {varByKey.get(k)?.sample ?? k}
                                    </div>
                                ))}
                            </div>

                            <div className="mt-3 flex items-end justify-between gap-2 pt-2">
                                <div className="text-[10px] text-slate-600">
                                    {layout.footer.includes('espacio_firma') && (
                                        <div>
                                            <div className="mt-4 border-t border-slate-400 pt-0.5 text-center">
                                                Firma autógrafa del médico
                                            </div>
                                        </div>
                                    )}
                                </div>
                                {layout.footer.includes('qr_verificacion') && (
                                    <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded border border-slate-300 bg-slate-50 font-mono text-[9px] text-slate-500">
                                        QR
                                    </div>
                                )}
                            </div>
                        </div>
                    </aside>
                </div>
            </div>
        </ClinicalLayout>
    );
}
