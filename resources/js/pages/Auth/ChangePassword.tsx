import { Form, Head } from '@inertiajs/react';

export default function ChangePassword({
    requiresTermsAcceptance = false,
    termsScope = 'tenant',
    termsVersion = '2026-12-v1',
}: {
    requiresTermsAcceptance?: boolean;
    termsScope?: string;
    termsVersion?: string;
}) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Cambio obligatorio de contraseña" />
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-10 rounded-xl shadow-xs shrink-0"
                    />
                    <div>
                        <h1 className="text-lg font-semibold text-slate-900">Actualiza tu contraseña temporal</h1>
                        <p className="text-xs text-slate-500">
                            Por seguridad, debes cambiar tu contraseña temporal antes de continuar.
                        </p>
                    </div>
                </div>

                <Form action="/password/cambiar" method="put" className="mt-5 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="current_password" className="block text-sm font-medium text-slate-700">
                                    Contraseña temporal actual
                                </label>
                                <input
                                    id="current_password"
                                    name="current_password"
                                    type="password"
                                    required
                                    autoComplete="current-password"
                                    className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.current_password && (
                                    <p className="mt-1 text-xs text-red-600">{errors.current_password}</p>
                                )}
                            </div>
                            <div>
                                <label htmlFor="password" className="block text-sm font-medium text-slate-700">
                                    Nueva contraseña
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
                                    Confirmar nueva contraseña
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
                                            <span className="text-slate-400">
                                                ({termsVersion}
                                                {termsScope === 'platform' ? ' · Licencia On-Premise' : ''})
                                            </span>
                                            .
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
                                {processing ? 'Actualizando...' : 'Guardar nueva contraseña'}
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
