import { Form, Link, usePage } from '@inertiajs/react';
import { MapPinIcon } from '../../components/UiIcons';
import type { SharedProps } from '../../types/app';

type DirectoryProfile = {
    clinic_name: string;
    public_code: string;
    display_name: string;
    specialty: string;
    subspecialty?: string | null;
    cedula: string | null;
    city: string | null;
    address: string | null;
    consultation_price: string | null;
    bio: string | null;
    photo_url?: string | null;
};

export default function DirectoryDoctorShow({ profile }: { profile: DirectoryProfile }) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    return (
        <>
            <div className="min-h-screen bg-slate-50 px-4 py-10 text-slate-900">
                <div className="mx-auto max-w-2xl space-y-6">
                    <div className="flex items-center justify-between">
                        <Link href="/directorio" className="text-xs font-semibold text-clinical-700 hover:underline">
                            ← Volver al Directorio Médico
                        </Link>
                        <span className="font-mono text-xs text-slate-400">Código: {profile.public_code}</span>
                    </div>

                    {toast && (
                        <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-medium text-emerald-900">
                            {toast}
                        </div>
                    )}

                    <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
                        <div className="flex flex-wrap items-center gap-4">
                            {profile.photo_url ? (
                                <img
                                    src={profile.photo_url}
                                    alt={profile.display_name}
                                    className="h-20 w-20 shrink-0 rounded-full object-cover border border-slate-200"
                                />
                            ) : (
                                <div className="flex h-20 w-20 shrink-0 items-center justify-center rounded-full bg-clinical-100 text-clinical-800 text-xl font-bold">
                                    {profile.display_name
                                        .trim()
                                        .split(/\s+/)
                                        .slice(0, 2)
                                        .map((w) => w[0]?.toUpperCase() ?? '')
                                        .join('')}
                                </div>
                            )}
                            <div className="min-w-0 flex-1">
                                <span className="rounded-full bg-clinical-50 px-2.5 py-0.5 text-xs font-semibold text-clinical-800">
                                    {profile.specialty}
                                    {profile.subspecialty ? ` · ${profile.subspecialty}` : ''}
                                </span>
                                <h1 className="mt-1.5 text-2xl font-bold text-slate-900">{profile.display_name}</h1>
                                <p className="text-xs text-slate-500">
                                    {profile.clinic_name}{' '}
                                    {profile.cedula ? `· Cédula Profesional: ${profile.cedula}` : ''}
                                </p>
                            </div>
                        </div>
                        {profile.city && (
                            <p className="mt-2 inline-flex items-center gap-1.5 text-xs text-slate-600">
                                <MapPinIcon className="h-3.5 w-3.5 shrink-0 text-clinical-700" />
                                <span>
                                    {profile.city} {profile.address ? `— ${profile.address}` : ''}
                                </span>
                            </p>
                        )}
                        {profile.consultation_price && (
                            <p className="mt-1 text-xs font-semibold text-emerald-700">
                                Costo de consulta: {profile.consultation_price}
                            </p>
                        )}
                        {profile.bio && <p className="mt-3 text-sm text-slate-600">{profile.bio}</p>}
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
                        <h2 className="text-base font-bold text-slate-900">Agendar cita en línea</h2>
                        <Form action={`/directorio/${profile.public_code}/agendar`} method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Nombre completo
                                            </label>
                                            <input
                                                name="patient_name"
                                                required
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                WhatsApp / Teléfono (10 dígitos)
                                            </label>
                                            <input
                                                name="patient_phone"
                                                required
                                                placeholder="961 123 4567"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Correo electrónico (opcional)
                                            </label>
                                            <input
                                                name="patient_email"
                                                type="email"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Fecha y hora deseada
                                            </label>
                                            <input
                                                name="starts_at"
                                                type="datetime-local"
                                                required
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Motivo de consulta (opcional)
                                        </label>
                                        <input
                                            name="reason"
                                            placeholder="Primera consulta / Seguimiento"
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <label className="flex items-start gap-2 rounded-xl border border-emerald-200 bg-emerald-50/50 p-3 text-xs text-slate-700">
                                        <input type="checkbox" name="whatsapp_optin" value="true" className="mt-0.5" />
                                        <span>
                                            <strong>Acepto recibir por WhatsApp</strong> la confirmación de mi cita y el
                                            recordatorio 24 horas antes. Puedo cancelar estos mensajes en cualquier
                                            momento respondiendo <strong>BAJA</strong>.
                                        </span>
                                    </label>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-xl bg-clinical-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                    >
                                        {processing ? 'Agendando...' : 'Confirmar cita'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            </div>
        </>
    );
}
