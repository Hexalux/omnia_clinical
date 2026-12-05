import { Form } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type Appointment = {
    id: number;
    patient_name: string;
    patient_phone: string | null;
    starts_at: string;
    ends_at: string;
    status: string;
    reason: string | null;
};

export default function AgendaIndex({ appointments }: { appointments: Appointment[] }) {
    return (
        <ClinicalLayout title="Agenda y Citas">
            <div className="grid gap-6 lg:grid-cols-3">
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">Nueva cita</h2>
                    <Form action="/agenda" method="post" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Paciente</label>
                                    <input
                                        name="patient_name"
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        placeholder="Nombre completo"
                                    />
                                    {errors.patient_name && (
                                        <p className="mt-1 text-xs text-red-600">{errors.patient_name}</p>
                                    )}
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Teléfono</label>
                                    <input
                                        name="patient_phone"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        placeholder="55 1234 5678"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Fecha y hora (YYYY-MM-DDTHH:MM)
                                    </label>
                                    <input
                                        name="starts_at"
                                        type="datetime-local"
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.starts_at && (
                                        <p className="mt-1 text-xs text-red-600">{errors.starts_at}</p>
                                    )}
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Duración (minutos)
                                    </label>
                                    <input
                                        name="duration_min"
                                        type="number"
                                        defaultValue={30}
                                        min={10}
                                        max={240}
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Motivo</label>
                                    <input
                                        name="reason"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        placeholder="Consulta general"
                                    />
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    {processing ? 'Agendando...' : 'Agendar cita'}
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-2xl border border-slate-200 bg-white p-6 lg:col-span-2">
                    <h2 className="text-base font-semibold text-slate-900">
                        Citas programadas ({appointments.length})
                    </h2>
                    <div className="mt-4 divide-y divide-slate-100">
                        {appointments.length === 0 ? (
                            <p className="py-8 text-center text-sm text-slate-400">
                                No hay citas registradas en esta clínica.
                            </p>
                        ) : (
                            appointments.map((appt) => (
                                <div
                                    key={appt.id}
                                    className="flex flex-wrap items-center justify-between gap-3 py-3"
                                >
                                    <div>
                                        <p className="text-sm font-semibold text-slate-900">{appt.patient_name}</p>
                                        <p className="text-xs text-slate-500">
                                            {appt.starts_at} {appt.reason ? `· ${appt.reason}` : ''}
                                        </p>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700">
                                            {appt.status}
                                        </span>
                                        {appt.status === 'scheduled' && (
                                            <Form action={`/agenda/${appt.id}`} method="patch">
                                                {() => (
                                                    <>
                                                        <input type="hidden" name="status" value="confirmed" />
                                                        <button
                                                            type="submit"
                                                            className="rounded-md border border-clinical-600 px-2.5 py-1 text-xs font-medium text-clinical-700 hover:bg-clinical-50"
                                                        >
                                                            Confirmar
                                                        </button>
                                                    </>
                                                )}
                                            </Form>
                                        )}
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </section>
            </div>
        </ClinicalLayout>
    );
}
