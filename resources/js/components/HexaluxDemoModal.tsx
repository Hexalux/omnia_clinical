import { Form } from '@inertiajs/react';
import { useEffect, useState } from 'react';

type Slot = {
    hora: string;
    disponible: boolean;
};

type Props = {
    open: boolean;
    plan: string;
    producto?: 'omnia_clinical' | 'lexoficial' | 'mozzarellacloud' | 'hexalux360';
    apiBase?: string;
    onClose: () => void;
    onBooked?: (plan: string) => void;
};

const DEFAULT_API_BASE = 'https://hexalux.mx/api/demo-agenda';

function tomorrowDateISO(): string {
    const d = new Date();
    d.setDate(d.getDate() + 1);
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
}

export default function HexaluxDemoModal({
    open,
    plan,
    producto = 'omnia_clinical',
    apiBase = DEFAULT_API_BASE,
    onClose,
    onBooked,
}: Props) {
    const [selectedPlan, setSelectedPlan] = useState(plan || 'Consultorio Integral');
    const [date, setDate] = useState(tomorrowDateISO());
    const [slots, setSlots] = useState<Slot[]>([]);
    const [selectedHour, setSelectedHour] = useState('');
    const [loadingSlots, setLoadingSlots] = useState(false);
    const [offlineFallback, setOfflineFallback] = useState(false);

    const [nombre, setNombre] = useState('');
    const [telefono, setTelefono] = useState('');
    const [correo, setCorreo] = useState('');
    const [notas, setNotas] = useState('');
    const [submitting, setSubmitting] = useState(false);
    const [errorMsg, setErrorMsg] = useState('');
    const [successMsg, setSuccessMsg] = useState('');

    useEffect(() => {
        if (plan) setSelectedPlan(plan);
    }, [plan]);

    useEffect(() => {
        if (!open) return;
        setErrorMsg('');
        setSuccessMsg('');
        setSelectedHour('');
        let active = true;
        setLoadingSlots(true);
        setOfflineFallback(false);

        fetch(`${apiBase}/slots?date=${encodeURIComponent(date)}`)
            .then((r) => {
                if (!r.ok) throw new Error('HTTP ' + r.status);
                return r.json();
            })
            .then((data) => {
                if (!active) return;
                const list: Slot[] = Array.isArray(data?.slots) ? data.slots : [];
                setSlots(list);
                const firstOpen = list.find((s) => s.disponible);
                if (firstOpen) setSelectedHour(firstOpen.hora);
            })
            .catch(() => {
                if (!active) return;
                setOfflineFallback(true);
                setSlots([]);
            })
            .finally(() => {
                if (active) setLoadingSlots(false);
            });

        return () => {
            active = false;
        };
    }, [open, date, apiBase]);

    if (!open) return null;

    async function handleSharedBooking(e: React.FormEvent) {
        e.preventDefault();
        setErrorMsg('');
        if (!selectedHour) {
            setErrorMsg('Selecciona un horario disponible.');
            return;
        }
        setSubmitting(true);
        try {
            const res = await fetch(apiBase, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    producto,
                    plan: selectedPlan,
                    nombre,
                    telefono,
                    correo,
                    fecha: date,
                    hora: selectedHour,
                    notas,
                }),
            });
            const data = await res.json().catch(() => ({}));
            if (!res.ok) {
                setErrorMsg(data.error || 'No se pudo agendar en ese horario. Elige otro.');
                if (res.status === 409) {
                    setSlots((prev) =>
                        prev.map((s) => (s.hora === selectedHour ? { ...s, disponible: false } : s)),
                    );
                    setSelectedHour('');
                }
                return;
            }
            setSuccessMsg(
                data.message || `Tu demo quedó agendada para el ${date} a las ${selectedHour} hrs.`,
            );
            onBooked?.(selectedPlan);
        } catch {
            setOfflineFallback(true);
            setErrorMsg('No fue posible conectar con la agenda de Hexalux. Puedes enviar tu solicitud directa.');
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="hexalux-demo-title"
            onKeyDown={(e) => {
                if (e.key === 'Escape') onClose();
            }}
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4"
        >
            <div className="w-full max-w-lg max-h-[90vh] overflow-y-auto rounded-2xl bg-white p-6 shadow-2xl space-y-4">
                <div className="flex items-start justify-between gap-2">
                    <div>
                        <span className="inline-block rounded-full bg-teal-50 border border-teal-200 px-2.5 py-0.5 text-xs font-bold text-teal-800">
                            Agenda unificada Hexalux
                        </span>
                        <h3 id="hexalux-demo-title" className="mt-1 text-lg font-extrabold text-[#172554]">
                            Agenda tu demo en vivo
                        </h3>
                        <p className="text-xs text-slate-500 mt-0.5">
                            Disponibilidad compartida en tiempo real con todo el ecosistema Hexalux.
                        </p>
                    </div>
                    <button
                        type="button"
                        aria-label="Cerrar ventana"
                        onClick={onClose}
                        className="text-slate-400 hover:text-slate-600 text-sm cursor-pointer"
                    >
                        ✕
                    </button>
                </div>

                {successMsg ? (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-900 space-y-3">
                        <div className="font-bold">Demo confirmada</div>
                        <p>{successMsg}</p>
                        <button
                            type="button"
                            onClick={onClose}
                            className="rounded-lg bg-emerald-700 px-4 py-2 text-xs font-bold text-white hover:bg-emerald-800 cursor-pointer"
                        >
                            Entendido
                        </button>
                    </div>
                ) : offlineFallback ? (
                    <div className="space-y-3">
                        <p className="rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-900">
                            La agenda en vivo de Hexalux no está disponible en este momento. Déjanos tus datos y
                            confirmaremos tu horario manualmente.
                        </p>
                        <Form
                            action="/solicitar-demo"
                            method="post"
                            onSuccess={() => {
                                onBooked?.(selectedPlan);
                                onClose();
                            }}
                            className="space-y-3"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input type="hidden" name="plan" value={selectedPlan} />
                                    <input
                                        name="name"
                                        required
                                        placeholder="Tu nombre completo"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.name && <p className="text-xs text-rose-600">{errors.name}</p>}
                                    <input
                                        name="clinic_name"
                                        required
                                        placeholder="Consultorio, clínica u hospital"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <input
                                        name="email"
                                        type="email"
                                        required
                                        placeholder="Correo electrónico"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <input
                                        name="phone"
                                        required
                                        placeholder="WhatsApp / Teléfono"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-xl bg-[#172554] px-4 py-2.5 text-xs font-bold text-white hover:bg-blue-900 disabled:opacity-60 cursor-pointer"
                                    >
                                        {processing ? 'Enviando...' : 'Solicitar horario de demo'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                ) : (
                    <form onSubmit={handleSharedBooking} className="space-y-3">
                        <div className="grid sm:grid-cols-2 gap-3">
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">Plan de interés</label>
                                <select
                                    value={selectedPlan}
                                    onChange={(e) => setSelectedPlan(e.target.value)}
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="Consultorio Esencial">Consultorio Esencial</option>
                                    <option value="Consultorio Integral">Consultorio Integral</option>
                                    <option value="Clínica">Clínica</option>
                                    <option value="Hospital Completo">Hospital Completo</option>
                                    <option value="Corporativo On-Premise">Corporativo On-Premise</option>
                                </select>
                            </div>
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">Fecha deseada *</label>
                                <input
                                    type="date"
                                    required
                                    value={date}
                                    onChange={(e) => setDate(e.target.value)}
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                        </div>

                        <div>
                            <label className="block text-xs font-semibold text-slate-700 mb-1.5">
                                Horario disponible *
                            </label>
                            {loadingSlots ? (
                                <p className="text-xs text-slate-500">Consultando disponibilidad...</p>
                            ) : (
                                <div className="grid grid-cols-4 gap-2">
                                    {slots.map((s) => (
                                        <button
                                            key={s.hora}
                                            type="button"
                                            disabled={!s.disponible}
                                            onClick={() => setSelectedHour(s.hora)}
                                            className={`rounded-lg border px-2 py-1.5 text-xs font-bold tabular-nums transition ${
                                                !s.disponible
                                                    ? 'border-slate-200 bg-slate-100 text-slate-400 line-through cursor-not-allowed'
                                                    : selectedHour === s.hora
                                                      ? 'border-teal-700 bg-teal-700 text-white cursor-pointer'
                                                      : 'border-slate-300 bg-white text-slate-700 hover:border-teal-500 cursor-pointer'
                                            }`}
                                        >
                                            {s.hora}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>

                        <div>
                            <label className="block text-xs font-semibold text-slate-700">Nombre completo *</label>
                            <input
                                required
                                value={nombre}
                                onChange={(e) => setNombre(e.target.value)}
                                placeholder="Dr. / Lic. Nombre Apellido"
                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                        </div>
                        <div className="grid sm:grid-cols-2 gap-3">
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">Teléfono / WhatsApp *</label>
                                <input
                                    required
                                    value={telefono}
                                    onChange={(e) => setTelefono(e.target.value)}
                                    placeholder="961 123 4567"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">Correo electrónico *</label>
                                <input
                                    type="email"
                                    required
                                    value={correo}
                                    onChange={(e) => setCorreo(e.target.value)}
                                    placeholder="correo@clinica.mx"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-slate-700">Notas (opcional)</label>
                            <textarea
                                rows={2}
                                value={notas}
                                onChange={(e) => setNotas(e.target.value)}
                                placeholder="Nombre de la clínica, consultorios o dudas..."
                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                        </div>

                        {errorMsg && (
                            <p className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs font-medium text-rose-700">
                                {errorMsg}
                            </p>
                        )}

                        <div className="flex justify-end gap-2 pt-2">
                            <button
                                type="button"
                                onClick={onClose}
                                className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-semibold text-slate-700 cursor-pointer"
                            >
                                Cancelar
                            </button>
                            <button
                                type="submit"
                                disabled={submitting || !selectedHour}
                                className="rounded-lg bg-teal-700 px-5 py-2 text-xs font-bold text-white hover:bg-teal-800 disabled:opacity-60 cursor-pointer"
                            >
                                {submitting ? 'Agendando...' : 'Confirmar demo'}
                            </button>
                        </div>
                    </form>
                )}
            </div>
        </div>
    );
}
