import { useEffect, useRef, useState } from 'react';

type CatalogItem = {
    code: string;
    description: string;
};

type Props = {
    name: string;
    catalog: 'cie10' | 'cie9mc' | 'cif';
    defaultValue?: string;
    placeholder?: string;
    required?: boolean;
    className?: string;
    /** If true, stores only the catalog code (e.g. "E11.9"); if false, stores "E11.9 — Description". */
    codeOnly?: boolean;
};

export default function DgisCatalogAutocomplete({
    name,
    catalog,
    defaultValue = '',
    placeholder,
    required = false,
    className = 'w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs',
    codeOnly = false,
}: Props) {
    const [value, setValue] = useState(defaultValue);
    const [items, setItems] = useState<CatalogItem[]>([]);
    const [open, setOpen] = useState(false);
    const [loading, setLoading] = useState(false);
    const boxRef = useRef<HTMLDivElement | null>(null);

    useEffect(() => {
        if (!open) return;
        const controller = new AbortController();
        const timer = window.setTimeout(async () => {
            setLoading(true);
            try {
                const res = await fetch(
                    `/expediente/catalogos/buscar?catalog=${encodeURIComponent(catalog)}&q=${encodeURIComponent(value.trim())}`,
                    {
                        headers: { Accept: 'application/json' },
                        signal: controller.signal,
                    },
                );
                if (res.ok) {
                    const data = (await res.json()) as { items?: CatalogItem[] };
                    setItems(data.items ?? []);
                }
            } catch {
                // Ignore aborted fetch
            } finally {
                setLoading(false);
            }
        }, 200);
        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    }, [open, value, catalog]);

    useEffect(() => {
        if (!open) return;
        const onClickOutside = (ev: MouseEvent) => {
            if (boxRef.current && !boxRef.current.contains(ev.target as Node)) {
                setOpen(false);
            }
        };
        document.addEventListener('mousedown', onClickOutside);
        return () => document.removeEventListener('mousedown', onClickOutside);
    }, [open]);

    return (
        <div ref={boxRef} className="relative">
            <input
                name={name}
                value={value}
                required={required}
                autoComplete="off"
                onFocus={() => setOpen(true)}
                onChange={(e) => {
                    setValue(e.target.value);
                    setOpen(true);
                }}
                placeholder={placeholder}
                className={className}
            />
            {open && (
                <div className="absolute left-0 right-0 z-30 mt-1 max-h-56 overflow-y-auto rounded-xl border border-slate-200 bg-white shadow-lg">
                    {loading ? (
                        <div className="px-3 py-2 text-xs text-slate-500">Buscando en catálogo DGIS...</div>
                    ) : items.length > 0 ? (
                        <ul className="divide-y divide-slate-100">
                            {items.map((item) => (
                                <li key={`${item.code}-${item.description}`}>
                                    <button
                                        type="button"
                                        onClick={() => {
                                            setValue(
                                                codeOnly ? item.code : `${item.code} — ${item.description}`,
                                            );
                                            setOpen(false);
                                        }}
                                        className="flex w-full items-start gap-2 px-3 py-2 text-left hover:bg-clinical-50"
                                    >
                                        <span className="shrink-0 rounded bg-clinical-50 px-1.5 py-0.5 font-mono text-[11px] font-bold text-clinical-700">
                                            {item.code}
                                        </span>
                                        <span className="text-xs text-slate-700">{item.description}</span>
                                    </button>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <div className="px-3 py-2 text-xs text-slate-500">
                            Sin coincidencias — puedes conservar el texto capturado manualmente.
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}
