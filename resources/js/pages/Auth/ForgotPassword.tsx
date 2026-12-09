import { Form, Head, Link, usePage } from '@inertiajs/react';
import type { SharedProps } from '../../types/app';

export default function ForgotPassword() {
    const { props } = usePage<SharedProps>();

    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Recuperar contraseña" />
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-10 rounded-xl shadow-xs shrink-0"
                    />
                    <div>
                        <h1 className="text-lg font-semibold text-slate-900">Recuperar contraseña</h1>
                        <p className="text-xs text-slate-500">
                            Ingresa tu correo registrado y te enviaremos un enlace de restablecimiento.
                        </p>
                    </div>
                </div>

                {typeof props.status === 'string' && props.status.length > 0 && (
                    <div className="mt-4 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-800">
                        {props.status}
                    </div>
                )}

                <Form action="/forgot-password" method="post" className="mt-5 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="email" className="block text-sm font-medium text-slate-700">
                                    Correo electrónico
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    required
                                    autoComplete="email"
                                    className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.email && <p className="mt-1 text-xs text-red-600">{errors.email}</p>}
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Enviando enlace...' : 'Enviar enlace de recuperación'}
                            </button>
                        </>
                    )}
                </Form>

                <p className="mt-4 text-center text-xs text-slate-500">
                    <Link href="/login" className="font-medium text-clinical-700 hover:underline">
                        Volver a iniciar sesión
                    </Link>
                </p>
            </div>
        </div>
    );
}
