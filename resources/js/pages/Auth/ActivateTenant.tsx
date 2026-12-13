import { Form, Head, Link } from '@inertiajs/react';

export default function ActivateTenant({
    token,
    email,
    tokenExpired = false,
    requiresTermsAcceptance = true,
    termsVersion = '2026-12-v1',
}: {
    token: string;
    email: string;
    tokenExpired?: boolean;
    requiresTermsAcceptance?: boolean;
    termsVersion?: string;
}) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Activar cuenta de clínica" />
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-10 rounded-xl shadow-xs shrink-0"
                    />
                    <div>
                        <h1 className="text-lg font-semibold text-slate-900">Activar cuenta de clínica</h1>
                        <p className="text-xs text-slate-500">
                            Define tu contraseña inicial para activar el acceso de administrador.
                        </p>
                    </div>
                </div>

                {tokenExpired ? (
                    <div className="mt-4 space-y-4">
                        <p className="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800">
                            El enlace de activación no es válido o expiró (vigencia de 24 horas). Solicita uno nuevo al
                            administrador de plataforma.
                        </p>
                        <Link
                            href="/login"
                            className="block w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-center text-sm font-semibold text-white"
                        >
                            Ir a iniciar sesión
                        </Link>
                    </div>
                ) : (
                    <Form action="/activar-cuenta" method="post" className="mt-5 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="token" value={token} />
                                <div>
                                    <label htmlFor="email" className="block text-sm font-medium text-slate-700">
                                        Correo electrónico
                                    </label>
                                    <input
                                        id="email"
                                        name="email"
                                        type="email"
                                        defaultValue={email}
                                        required
                                        className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.email && <p className="mt-1 text-xs text-red-600">{errors.email}</p>}
                                </div>
                                <div>
                                    <label htmlFor="password" className="block text-sm font-medium text-slate-700">
                                        Contraseña
                                    </label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        required
                                        minLength={8}
                                        autoComplete="new-password"
                                        className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.password && <p className="mt-1 text-xs text-red-600">{errors.password}</p>}
                                </div>
                                <div>
                                    <label
                                        htmlFor="password_confirmation"
                                        className="block text-sm font-medium text-slate-700"
                                    >
                                        Confirmar contraseña
                                    </label>
                                    <input
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        type="password"
                                        required
                                        minLength={8}
                                        autoComplete="new-password"
                                        className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                {requiresTermsAcceptance && (
                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3">
                                        <label className="flex items-start gap-2.5 text-xs text-slate-700 cursor-pointer">
                                            <input
                                                type="checkbox"
                                                name="accept_terms"
                                                value="true"
                                                required
                                                className="mt-0.5 rounded border-slate-300 text-clinical-600 focus:ring-clinical-500"
                                            />
                                            <span>
                                                He leído y acepto obligatoriamente los{' '}
                                                <a
                                                    href="/terminos"
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="font-semibold text-clinical-600 underline"
                                                >
                                                    Términos y Condiciones
                                                </a>{' '}
                                                y el{' '}
                                                <a
                                                    href="/privacidad"
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="font-semibold text-clinical-600 underline"
                                                >
                                                    Aviso de Privacidad Integral (LFPDPPP)
                                                </a>{' '}
                                                <span className="text-slate-400">({termsVersion})</span>.
                                            </span>
                                        </label>
                                        {errors.accept_terms && (
                                            <p className="mt-1.5 text-xs text-red-600">{errors.accept_terms}</p>
                                        )}
                                    </div>
                                )}
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    {processing ? 'Activando clínica...' : 'Activar cuenta'}
                                </button>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </div>
    );
}
