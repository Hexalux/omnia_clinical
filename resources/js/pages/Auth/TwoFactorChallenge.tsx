import { Form, Head, Link, usePage } from '@inertiajs/react';
import type { SharedProps } from '../../types/app';

export default function TwoFactorChallenge() {
    const { props } = usePage<SharedProps>();

    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Verificación de dos factores" />

            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-10 rounded-xl shadow-xs shrink-0"
                    />
                    <div>
                        <h1 className="text-lg font-semibold tracking-tight text-slate-900">
                            {props.name}
                        </h1>
                        <p className="text-xs text-slate-500">
                            Ingresa el código de 6 dígitos de tu app autenticadora
                        </p>
                    </div>
                </div>

                <Form action="/two-factor-challenge" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label
                                    htmlFor="code"
                                    className="block text-sm font-medium text-slate-700"
                                >
                                    Código TOTP
                                </label>
                                <input
                                    id="code"
                                    name="code"
                                    type="text"
                                    inputMode="numeric"
                                    autoComplete="one-time-code"
                                    maxLength={8}
                                    required
                                    placeholder="000000"
                                    className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2.5 text-center font-mono text-lg tracking-[0.3em] text-slate-900 shadow-2xs focus:border-clinical-600 focus:ring-2 focus:ring-clinical-600/20 focus:outline-none"
                                />
                                {errors.code && (
                                    <p className="mt-1.5 text-xs text-red-600">{errors.code}</p>
                                )}
                            </div>

                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Verificando código...' : 'Confirmar y entrar'}
                            </button>

                            <div className="text-center">
                                <Link
                                    href="/login"
                                    className="text-xs font-medium text-slate-500 hover:text-slate-700"
                                >
                                    Volver al inicio de sesión
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
