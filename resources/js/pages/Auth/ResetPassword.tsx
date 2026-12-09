import { Form, Head, Link } from '@inertiajs/react';

export default function ResetPassword({
    token,
    email,
    tokenExpired = false,
}: {
    token: string;
    email: string;
    tokenExpired?: boolean;
}) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Restablecer contraseña" />
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-10 rounded-xl shadow-xs shrink-0"
                    />
                    <div>
                        <h1 className="text-lg font-semibold text-slate-900">Restablecer contraseña</h1>
                        <p className="text-xs text-slate-500">Define una nueva contraseña segura para tu cuenta.</p>
                    </div>
                </div>

                {tokenExpired ? (
                    <div className="mt-4 space-y-4">
                        <p className="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800">
                            Este enlace expiró o ya fue utilizado. Solicita uno nuevo.
                        </p>
                        <Link
                            href="/forgot-password"
                            className="block w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-center text-sm font-semibold text-white hover:bg-clinical-700"
                        >
                            Solicitar nuevo enlace
                        </Link>
                    </div>
                ) : (
                    <Form action="/reset-password" method="post" className="mt-5 space-y-4">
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
                                        readOnly={email.length > 0}
                                        autoComplete="username"
                                        required
                                        className="mt-1.5 block w-full rounded-lg border border-slate-300 bg-slate-50 px-3 py-2 text-sm"
                                    />
                                    {errors.email && <p className="mt-1 text-xs text-red-600">{errors.email}</p>}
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
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    {processing ? 'Guardando...' : 'Restablecer contraseña'}
                                </button>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </div>
    );
}
