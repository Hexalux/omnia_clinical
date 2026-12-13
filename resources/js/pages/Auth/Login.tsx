import { Form, Head, Link, usePage } from '@inertiajs/react';
import type { SharedProps } from '../../types/app';

export default function Login() {
    const { props } = usePage<SharedProps>();

    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Iniciar sesión" />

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
                            Acceso seguro multi-tenant con aislamiento RLS
                        </p>
                    </div>
                </div>

                {typeof props.status === 'string' && props.status.length > 0 && (
                    <div className="mt-5 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-800">
                        {props.status}
                    </div>
                )}

                <Form action="/login" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label
                                    htmlFor="email"
                                    className="block text-sm font-medium text-slate-700"
                                >
                                    Correo electrónico
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    autoComplete="email"
                                    required
                                    placeholder="admin@omnia.clinical"
                                    className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900 shadow-2xs focus:border-clinical-600 focus:ring-2 focus:ring-clinical-600/20 focus:outline-none"
                                />
                                {errors.email && (
                                    <p className="mt-1.5 text-xs text-red-600">{errors.email}</p>
                                )}
                            </div>

                            <div>
                                <label
                                    htmlFor="password"
                                    className="block text-sm font-medium text-slate-700"
                                >
                                    Contraseña
                                </label>
                                <input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900 shadow-2xs focus:border-clinical-600 focus:ring-2 focus:ring-clinical-600/20 focus:outline-none"
                                />
                                {errors.password && (
                                    <p className="mt-1.5 text-xs text-red-600">{errors.password}</p>
                                )}
                            </div>

                            <div className="flex items-center justify-between text-sm">
                                <label className="flex items-center gap-2 text-slate-600">
                                    <input
                                        type="checkbox"
                                        name="remember"
                                        value="1"
                                        className="size-4 rounded border-slate-300 text-clinical-600 focus:ring-clinical-600"
                                    />
                                    Mantener sesión iniciada
                                </label>
                                <Link
                                    href="/forgot-password"
                                    className="text-xs font-medium text-clinical-700 hover:underline"
                                >
                                    ¿Olvidaste tu contraseña?
                                </Link>
                            </div>

                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Verificando acceso...' : 'Entrar al expediente'}
                            </button>
                        </>
                    )}
                </Form>

                <div className="mt-6 flex items-center justify-center gap-4 border-t border-slate-100 pt-4 text-xs text-slate-500">
                    <Link href="/terminos" className="hover:text-clinical-700 hover:underline">
                        Términos y Condiciones
                    </Link>
                    <span>·</span>
                    <Link href="/privacidad" className="hover:text-clinical-700 hover:underline">
                        Aviso de Privacidad
                    </Link>
                </div>
            </div>
        </div>
    );
}
