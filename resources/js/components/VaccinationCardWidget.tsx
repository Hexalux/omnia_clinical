import { useCallback, useEffect, useState } from 'react';

type ScheduleEntry = {
    code: string;
    name: string;
    dose_label: string;
    recommended_age: string;
    route: string;
    site: string;
};

type VaccinationRow = {
    id: number;
    vaccine_code: string;
    vaccine_name: string;
    dose_label: string;
    recommended_age: string | null;
    applied_at: string | null;
    lot_number: string | null;
    expires_on: string | null;
    site: string | null;
    route: string | null;
    next_dose_at: string | null;
    status: string;
    esavi_notes: string | null;
    notes: string | null;
};

function readXsrfToken(): string | null {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : null;
}

export default function VaccinationCardWidget({
    pacienteId,
    canWrite,
}: {
    pacienteId: number;
    canWrite: boolean;
}) {
    const [items, setItems] = useState<VaccinationRow[]>([]);
    const [schedule, setSchedule] = useState<ScheduleEntry[]>([]);
    const [loading, setLoading] = useState(false);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [form, setForm] = useState({
        vaccine_code: 'hexavalente',
        vaccine_name: 'Hexavalente Acelular (DTaP-VIP-Hib-HB)',
        dose_label: '1ra',
        recommended_age: '2 meses',
        applied_at: new Date().toISOString().slice(0, 10),
        lot_number: '',
        expires_on: '',
        route: 'Intramuscular',
        site: 'Vasto externo muslo derecho',
        next_dose_at: '',
        esavi_notes: '',
        status: 'applied',
    });

    const load = useCallback(async () => {
        if (!pacienteId) return;
        setLoading(true);
        setError(null);
        try {
            const resp = await fetch(`/expediente/pacientes/${pacienteId}/vacunas`, {
                headers: { Accept: 'application/json' },
                credentials: 'same-origin',
            });
            if (!resp.ok) {
                setError('No se pudo cargar la cartilla de vacunación.');
                return;
            }
            const data = (await resp.json()) as {
                vaccinations?: VaccinationRow[];
                schedule?: ScheduleEntry[];
            };
            setItems(data.vaccinations ?? []);
            setSchedule(data.schedule ?? []);
        } catch {
            setError('Error de red al consultar vacunas.');
        } finally {
            setLoading(false);
        }
    }, [pacienteId]);

    useEffect(() => {
        void load();
    }, [load]);

    const applyPreset = (entry: ScheduleEntry) => {
        setForm((prev) => ({
            ...prev,
            vaccine_code: entry.code,
            vaccine_name: entry.name,
            dose_label: entry.dose_label,
            recommended_age: entry.recommended_age,
            route: entry.route,
            site: entry.site,
        }));
    };

    const handleSave = async () => {
        setSaving(true);
        setError(null);
        const headers: Record<string, string> = {
            Accept: 'application/json',
            'Content-Type': 'application/json',
        };
        const xsrf = readXsrfToken();
        if (xsrf) headers['X-XSRF-TOKEN'] = xsrf;
        try {
            const resp = await fetch(`/expediente/pacientes/${pacienteId}/vacunas`, {
                method: 'POST',
                credentials: 'same-origin',
                headers,
                body: JSON.stringify(form),
            });
            if (!resp.ok) {
                const payload = (await resp.json().catch(() => ({}))) as { error?: string };
                setError(payload.error ?? 'No se pudo registrar la vacuna.');
                return;
            }
            setForm((prev) => ({ ...prev, lot_number: '', expires_on: '', next_dose_at: '', esavi_notes: '' }));
            await load();
        } finally {
            setSaving(false);
        }
    };

    const handleDelete = async (id: number) => {
        const headers: Record<string, string> = { Accept: 'application/json' };
        const xsrf = readXsrfToken();
        if (xsrf) headers['X-XSRF-TOKEN'] = xsrf;
        const resp = await fetch(`/expediente/pacientes/${pacienteId}/vacunas/${id}`, {
            method: 'DELETE',
            credentials: 'same-origin',
            headers,
        });
        if (resp.ok) {
            await load();
        }
    };

    return (
        <div className="rounded-xl border border-teal-200 bg-teal-50/40 p-3 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                    <div className="text-xs font-bold text-teal-900">
                        Cartilla Digital de Vacunación (NOM-031-SSA2-1999)
                    </div>
                    <div className="text-[11px] text-teal-800/80">
                        Registro estructurado de biológicos, dosis, lote, sitio, próxima dosis y ESAVI.
                    </div>
                </div>
                <span className="rounded-full bg-white px-2.5 py-0.5 text-[11px] font-semibold text-teal-800 ring-1 ring-teal-200">
                    {items.length} dosis registradas
                </span>
            </div>

            {error && (
                <div className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-1.5 text-xs text-rose-700">
                    {error}
                </div>
            )}

            {canWrite && (
                <div className="space-y-2 rounded-lg border border-slate-200 bg-white p-2.5">
                    {schedule.length > 0 && (
                        <div className="flex flex-wrap gap-1">
                            {schedule.slice(0, 10).map((s) => (
                                <button
                                    key={`${s.code}-${s.dose_label}`}
                                    type="button"
                                    onClick={() => applyPreset(s)}
                                    className="rounded-full border border-slate-200 bg-slate-50 px-2 py-0.5 text-[10px] font-medium text-slate-700 hover:border-teal-400 hover:bg-teal-50"
                                >
                                    {s.name.split(' ')[0]} · {s.dose_label} ({s.recommended_age})
                                </button>
                            ))}
                        </div>
                    )}
                    <div className="grid gap-2 sm:grid-cols-3">
                        <input
                            placeholder="Biológico / Vacuna"
                            value={form.vaccine_name}
                            onChange={(e) => setForm((f) => ({ ...f, vaccine_name: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs sm:col-span-2"
                        />
                        <input
                            placeholder="Dosis (Ej. 1ra, Refuerzo)"
                            value={form.dose_label}
                            onChange={(e) => setForm((f) => ({ ...f, dose_label: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            type="date"
                            value={form.applied_at}
                            onChange={(e) => setForm((f) => ({ ...f, applied_at: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            placeholder="Lote"
                            value={form.lot_number}
                            onChange={(e) => setForm((f) => ({ ...f, lot_number: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            type="date"
                            title="Caducidad del lote"
                            value={form.expires_on}
                            onChange={(e) => setForm((f) => ({ ...f, expires_on: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            placeholder="Vía (Intramuscular / Oral)"
                            value={form.route}
                            onChange={(e) => setForm((f) => ({ ...f, route: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            placeholder="Sitio anatómico"
                            value={form.site}
                            onChange={(e) => setForm((f) => ({ ...f, site: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            type="date"
                            title="Próxima dosis"
                            value={form.next_dose_at}
                            onChange={(e) => setForm((f) => ({ ...f, next_dose_at: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <input
                            placeholder="ESAVI / Reacción adversa (si hubo)"
                            value={form.esavi_notes}
                            onChange={(e) => setForm((f) => ({ ...f, esavi_notes: e.target.value }))}
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs sm:col-span-2"
                        />
                        <button
                            type="button"
                            onClick={() => void handleSave()}
                            disabled={saving}
                            className="rounded-lg bg-teal-700 px-3 py-1.5 text-xs font-semibold text-white hover:bg-teal-800 disabled:opacity-50"
                        >
                            {saving ? 'Guardando...' : 'Registrar dosis'}
                        </button>
                    </div>
                </div>
            )}

            {loading ? (
                <p className="text-[11px] text-slate-500">Cargando cartilla...</p>
            ) : items.length === 0 ? (
                <p className="text-[11px] text-slate-500">
                    Sin dosis registradas todavía. Usa los botones rápidos del esquema nacional para registrar.
                </p>
            ) : (
                <div className="max-h-52 overflow-y-auto rounded-lg border border-slate-200 bg-white">
                    <table className="w-full text-left text-[11px]">
                        <thead className="bg-slate-50 text-slate-600">
                            <tr>
                                <th className="px-2.5 py-1.5 font-semibold">Vacuna</th>
                                <th className="px-2.5 py-1.5 font-semibold">Dosis</th>
                                <th className="px-2.5 py-1.5 font-semibold">Fecha</th>
                                <th className="px-2.5 py-1.5 font-semibold">Lote</th>
                                <th className="px-2.5 py-1.5 font-semibold">Próxima</th>
                                {canWrite && <th className="px-2.5 py-1.5" />}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {items.map((v) => (
                                <tr key={v.id}>
                                    <td className="px-2.5 py-1.5 font-medium text-slate-800">{v.vaccine_name}</td>
                                    <td className="px-2.5 py-1.5 text-slate-600">{v.dose_label}</td>
                                    <td className="px-2.5 py-1.5 text-slate-600">{v.applied_at ?? '—'}</td>
                                    <td className="px-2.5 py-1.5 font-mono text-slate-600">{v.lot_number ?? '—'}</td>
                                    <td className="px-2.5 py-1.5 text-teal-700">{v.next_dose_at ?? '—'}</td>
                                    {canWrite && (
                                        <td className="px-2.5 py-1.5 text-right">
                                            <button
                                                type="button"
                                                onClick={() => void handleDelete(v.id)}
                                                className="text-[10px] font-semibold text-rose-600 hover:underline"
                                            >
                                                Quitar
                                            </button>
                                        </td>
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </div>
    );
}
