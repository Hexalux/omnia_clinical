import { Form, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

type Props = {
    open: boolean;
    plan: string;
    billing?: 'mensual' | 'anual';
    configurationSummary?: string;
    onClose: () => void;
    onSubmitted?: (plan: string) => void;
};

export default function HireTrialModal({
    open,
    plan,
    billing = 'anual',
    configurationSummary = '',
    onClose,
    onSubmitted,
}: Props) {
    const [selectedPlan, setSelectedPlan] = useState(plan || 'Consultorio Integral');
    const [selectedBilling, setSelectedBilling] = useState<'mensual' | 'anual'>(billing);
    const [acceptedTerms, setAcceptedTerms] = useState(false);

    useEffect(() => {
        if (plan) setSelectedPlan(plan);
    }, [plan]);

    useEffect(() => {
        setSelectedBilling(billing);
    }, [billing]);

    if (!open) return null;

    return (
        <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="hire-trial-title"
            onKeyDown={(e) => {
                if (e.key === 'Escape') onClose();
            }}
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4"
        >
            <div className="w-full max-w-md max-h-[90vh] overflow-y-auto rounded-2xl bg-white p-6 shadow-2xl space-y-4">
                <div className="flex items-start justify-between gap-2">
                    <div>
                        <span className="inline-block rounded-full bg-emerald-50 border border-emerald-200 px-2.5 py-0.5 text-xs font-bold text-emerald-800">
                            60 días de prueba sin costo
                        </span>
                        <h3 id="hire-trial-title" className="mt-1 text-lg font-extrabold text-[#172554]">
                            Contratar {selectedPlan}
                        </h3>
                        <p className="text-xs text-slate-500 mt-0.5">
                            Tu solicitud llega directamente a <strong>contrataciones@hexalux.mx</strong> para activar
                            tu entorno guiado.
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

                <Form
                    action="/contratar"
                    method="post"
                    onSuccess={() => {
                        onSubmitted?.(selectedPlan);
                        setAcceptedTerms(false);
                        onClose();
                    }}
                    className="space-y-3"
                >
                    {({ processing, errors }) => (
                        <>
                            <input type="hidden" name="billing" value={selectedBilling} />
                            {configurationSummary && (
                                <div className="rounded-xl border border-teal-200 bg-teal-50/70 p-3 text-xs text-teal-950">
                                    <input type="hidden" name="notes" value={configurationSummary} />
                                    <div className="font-bold text-teal-900">Configuración seleccionada</div>
                                    <p className="mt-0.5 leading-relaxed">{configurationSummary}</p>
                                </div>
                            )}
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">Plan seleccionado</label>
                                <select
                                    name="plan"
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
                            <div className="inline-flex w-full rounded-lg border border-slate-200 bg-slate-50 p-1 text-xs font-bold">
                                <button
                                    type="button"
                                    onClick={() => setSelectedBilling('mensual')}
                                    className={`flex-1 rounded-md py-1.5 cursor-pointer ${
                                        selectedBilling === 'mensual' ? 'bg-[#172554] text-white' : 'text-slate-600'
                                    }`}
                                >
                                    Mensual
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setSelectedBilling('anual')}
                                    className={`flex-1 rounded-md py-1.5 cursor-pointer ${
                                        selectedBilling === 'anual' ? 'bg-teal-700 text-white' : 'text-slate-600'
                                    }`}
                                >
                                    Anual (-20%)
                                </button>
                            </div>
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">Nombre completo *</label>
                                <input
                                    name="name"
                                    required
                                    placeholder="Dr. / Lic. Nombre Apellido"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.name && <p className="mt-1 text-xs text-rose-600">{errors.name}</p>}
                            </div>
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">
                                    Consultorio, clínica u hospital *
                                </label>
                                <input
                                    name="clinic_name"
                                    required
                                    placeholder="Ej. Clínica Médica del Sur"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.clinic_name && (
                                    <p className="mt-1 text-xs text-rose-600">{errors.clinic_name}</p>
                                )}
                            </div>
                            <div className="grid grid-cols-2 gap-3">
                                <div>
                                    <label className="block text-xs font-semibold text-slate-700">Correo *</label>
                                    <input
                                        name="email"
                                        type="email"
                                        required
                                        placeholder="correo@clinica.mx"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.email && <p className="mt-1 text-xs text-rose-600">{errors.email}</p>}
                                </div>
                                <div>
                                    <label className="block text-xs font-semibold text-slate-700">Teléfono *</label>
                                    <input
                                        name="phone"
                                        required
                                        placeholder="961 123 4567"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                            </div>

                            <label className="flex items-start gap-2 rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs text-slate-700 cursor-pointer">
                                <input
                                    type="checkbox"
                                    name="accepted_terms"
                                    value="true"
                                    checked={acceptedTerms}
                                    onChange={(e) => setAcceptedTerms(e.target.checked)}
                                    required
                                    className="mt-0.5 size-4 rounded border-slate-300 text-teal-700"
                                />
                                <span>
                                    He leído y acepto los{' '}
                                    <Link href="/terminos" className="font-bold text-teal-700 underline" target="_blank">
                                        Términos y Condiciones
                                    </Link>{' '}
                                    y el{' '}
                                    <Link
                                        href="/privacidad"
                                        className="font-bold text-teal-700 underline"
                                        target="_blank"
                                    >
                                        Aviso de Privacidad
                                    </Link>{' '}
                                    de servicio.
                                </span>
                            </label>
                            {errors.accepted_terms && (
                                <p className="text-xs font-medium text-rose-600">{errors.accepted_terms}</p>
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
                                    disabled={processing || !acceptedTerms}
                                    className="rounded-lg bg-[#172554] px-5 py-2 text-xs font-bold text-white hover:bg-blue-900 disabled:opacity-50 cursor-pointer"
                                >
                                    {processing ? 'Enviando...' : 'Iniciar contratación'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
