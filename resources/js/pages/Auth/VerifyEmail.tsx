import { Form, Head, usePage } from '@inertiajs/react';
import type { SharedProps } from '../../types/app';

export default function VerifyEmail({ email }: { email: string }) {
    const { props } = usePage<SharedProps>();

    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Verificar correo electrónico" />
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-10 rounded-xl shadow-xs shrink-0"
                    />
                    <h1 className="text-lg font-semibold text-slate-900">Verifica tu correo electrónico</h1>
                </div>
                <p className="mt-2 text-sm text-slate-600">
                    Enviamos un enlace de verificación a <span className="font-medium text-slate-900">{email}</span>.
                    Haz clic en el enlace para activar tu cuenta.
                </p>

                {typeof props.status === 'string' && props.status.length > 0 && (
                    <div className="mt-4 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-800">
                        {props.status}
                    </div>
                )}

                <div className="mt-6 flex items-center justify-between gap-3">
                    <Form action="/email/verification-notification" method="post">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Enviando...' : 'Reenviar enlace'}
                            </button>
                        )}
                    </Form>
                    <Form action="/logout" method="post">
                        {() => (
                            <button type="submit" className="text-xs font-medium text-slate-500 hover:text-slate-800">
                                Cerrar sesión
                            </button>
                        )}
                    </Form>
                </div>
            </div>
        </div>
    );
}
