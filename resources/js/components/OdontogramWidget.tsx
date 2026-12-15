const UPPER_TEETH = ['18', '17', '16', '15', '14', '13', '12', '11', '21', '22', '23', '24', '25', '26', '27', '28'];
const LOWER_TEETH = ['48', '47', '46', '45', '44', '43', '42', '41', '31', '32', '33', '34', '35', '36', '37', '38'];

export type ToothStatus = 'sano' | 'caries' | 'obturado' | 'corona' | 'endodoncia' | 'ausente' | 'extraccion';

const STATUS_ORDER: ToothStatus[] = ['sano', 'caries', 'obturado', 'corona', 'endodoncia', 'ausente', 'extraccion'];

const STATUS_STYLE: Record<ToothStatus, { label: string; cls: string }> = {
    sano: { label: 'Sano', cls: 'border-slate-300 bg-white text-slate-700' },
    caries: { label: 'Caries', cls: 'border-rose-400 bg-rose-100 text-rose-900 font-bold' },
    obturado: { label: 'Obturado', cls: 'border-sky-400 bg-sky-100 text-sky-900 font-semibold' },
    corona: { label: 'Corona', cls: 'border-amber-400 bg-amber-100 text-amber-900 font-semibold' },
    endodoncia: { label: 'Endodoncia', cls: 'border-purple-400 bg-purple-100 text-purple-900 font-semibold' },
    ausente: { label: 'Ausente', cls: 'border-slate-400 bg-slate-200 text-slate-500 line-through' },
    extraccion: { label: 'Extracción', cls: 'border-red-600 bg-red-600 text-white font-bold' },
};

type Props = {
    value: Record<string, ToothStatus>;
    onChange: (next: Record<string, ToothStatus>) => void;
};

export default function OdontogramWidget({ value, onChange }: Props) {
    const cycleTooth = (tooth: string) => {
        const cur = value[tooth] ?? 'sano';
        const idx = STATUS_ORDER.indexOf(cur);
        const next = STATUS_ORDER[(idx + 1) % STATUS_ORDER.length];
        const updated = { ...value };
        if (next === 'sano') {
            delete updated[tooth];
        } else {
            updated[tooth] = next;
        }
        onChange(updated);
    };

    const renderRow = (teeth: string[], title: string) => (
        <div>
            <div className="mb-1 text-[10px] font-semibold uppercase tracking-wide text-slate-500">{title}</div>
            <div className="grid grid-cols-8 gap-1 sm:grid-cols-16">
                {teeth.map((t) => {
                    const st = value[t] ?? 'sano';
                    return (
                        <button
                            key={t}
                            type="button"
                            onClick={() => cycleTooth(t)}
                            title={`Pieza ${t}: ${STATUS_STYLE[st].label} (clic para cambiar)`}
                            className={`rounded-md border px-1 py-1.5 text-center text-[11px] transition hover:opacity-80 ${STATUS_STYLE[st].cls}`}
                        >
                            {t}
                        </button>
                    );
                })}
            </div>
        </div>
    );

    return (
        <div className="space-y-3 rounded-xl border border-slate-200 bg-white p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-semibold text-slate-800">Odontograma Digital FDI (NOM-013-SSA2-2015)</span>
                <span className="text-[11px] text-slate-500">Haz clic en cada pieza para cambiar su estado</span>
            </div>
            {renderRow(UPPER_TEETH, 'Arcada Superior (18–11 | 21–28)')}
            {renderRow(LOWER_TEETH, 'Arcada Inferior (48–41 | 31–38)')}
            <div className="flex flex-wrap gap-1.5 pt-1 text-[10px]">
                {STATUS_ORDER.map((st) => (
                    <span key={st} className={`rounded border px-1.5 py-0.5 ${STATUS_STYLE[st].cls}`}>
                        {STATUS_STYLE[st].label}
                    </span>
                ))}
            </div>
        </div>
    );
}
