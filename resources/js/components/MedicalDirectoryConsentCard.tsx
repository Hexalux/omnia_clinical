import { Form } from '@inertiajs/react';
import { SectionCard, StatusPill } from './UiPrimitives';

export type DirectoryProfileData = {
    public_code: string;
    display_name: string;
    specialty: string;
    cedula: string | null;
    city: string | null;
    address: string | null;
    consultation_price: string | null;
    bio: string | null;
    is_published: boolean;
    consent_accepted_at: string | null;
    consent_revoked_at: string | null;
};

type Props = {
    eligible: boolean;
    planName: string;
    profile?: DirectoryProfileData | null;
    legalText: string;
};

export default function MedicalDirectoryConsentCard({ eligible, planName, profile, legalText }: Props) {
    const isPublished = Boolean(profile?.is_published);

    return (
        <SectionCard
            title="Directorio Médico Público (Agendamiento en Línea)"
            subtitle="Exclusivo para los 2 primeros planes (Consultorio Esencial e Integral) · Publicación solo con consentimiento legal revocable"
        >
            <div className="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 bg-slate-50 px-4 py-3 text-xs">
                <div>
                    <span className="font-semibold text-slate-800">Plan actual:</span> {planName}{' '}
                    {isPublished && profile?.public_code && (
                        <>
                            · Código de consultorio:{' '}
                            <a
                                href={`/directorio/${profile.public_code}`}
                                target="_blank"
                                rel="noreferrer"
                                className="font-mono font-bold text-clinical-700 underline"
                            >
                                {profile.public_code}
                            </a>
                        </>
                    )}
                </div>
                <StatusPill
                    label={isPublished ? 'Publicado en Directorio' : eligible ? 'No publicado' : 'No incluido en plan'}
                    variant={isPublished ? 'emerald' : eligible ? 'amber' : 'slate'}
                />
            </div>

            {!eligible ? (
                <p className="rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs text-slate-600">
                    El Directorio Médico público está reservado exclusivamente para consultorios en los 2 primeros
                    planes (<strong>Consultorio Esencial</strong> y <strong>Consultorio Integral</strong>).
                </p>
            ) : (
                <div className="space-y-4">
                    <Form action="/administracion/directorio/publicar" method="post" className="space-y-3">
                        {({ processing }) => (
                            <>
                                <div className="grid gap-2.5 sm:grid-cols-3">
                                    <input
                                        name="display_name"
                                        required
                                        defaultValue={profile?.display_name ?? ''}
                                        placeholder="Nombre profesional (ej. Dra. Ana López)"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input
                                        name="specialty"
                                        required
                                        defaultValue={profile?.specialty ?? ''}
                                        placeholder="Especialidad (ej. Nutrición, Ginecología)"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input
                                        name="cedula"
                                        defaultValue={profile?.cedula ?? ''}
                                        placeholder="Cédula profesional"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input
                                        name="city"
                                        defaultValue={profile?.city ?? ''}
                                        placeholder="Ciudad"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input
                                        name="address"
                                        defaultValue={profile?.address ?? ''}
                                        placeholder="Dirección del consultorio"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <input
                                        name="consultation_price"
                                        defaultValue={profile?.consultation_price ?? ''}
                                        placeholder="Costo consulta (ej. $700 MXN)"
                                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <textarea
                                    name="bio"
                                    rows={2}
                                    defaultValue={profile?.bio ?? ''}
                                    placeholder="Breve semblanza profesional visible a pacientes"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                />
                                <div className="rounded-xl border border-amber-200 bg-amber-50/60 p-3 text-[11px] text-amber-950">
                                    <div className="font-semibold">Documento legal de consentimiento publicitario:</div>
                                    <p className="mt-1 leading-relaxed">{legalText}</p>
                                    <label className="mt-2 flex items-start gap-2 font-semibold">
                                        <input type="checkbox" name="accept_legal_consent" value="true" required className="mt-0.5" />
                                        <span>
                                            He leído y acepto expresamente que mi perfil sea publicado en el Directorio
                                            Médico de Omnia Clinical.
                                        </span>
                                    </label>
                                </div>
                                <div className="flex flex-wrap items-center justify-end gap-2">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                                    >
                                        {isPublished ? 'Actualizar publicación' : 'Aceptar consentimiento y publicar'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>

                    {isPublished && (
                        <Form
                            action="/administracion/directorio/revocar"
                            method="post"
                            className="flex items-center justify-between rounded-xl border border-rose-200 bg-rose-50/60 px-4 py-3 text-xs"
                        >
                            <span className="text-rose-900">
                                Puedes retirar tu perfil del Directorio Médico en cualquier momento.
                            </span>
                            <button
                                type="submit"
                                className="rounded-lg bg-rose-600 px-3 py-1.5 font-semibold text-white hover:bg-rose-700"
                            >
                                Revocar consentimiento y despublicar
                            </button>
                        </Form>
                    )}
                </div>
            )}
        </SectionCard>
    );
}
