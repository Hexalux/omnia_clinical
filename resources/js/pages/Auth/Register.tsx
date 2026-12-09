import { Form, Head } from '@inertiajs/react';

export default function Register() {
    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <Head title="Registro inicial de Super-Admin" />
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="flex items-center gap-3">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-10 rounded-xl shadow-xs shrink-0"
                    />
                    <div>
                        <h1 className="text-lg font-semibold text-slate-900">Configuración inicial</h1>
                        <p className="text-xs text-slate-500">
                            Crea la cuenta inicial de Super-Admin. Esta ruta se deshabilitará automáticamente después.
                        </p>
                    </div>
                </div>

                <Form action="/register" method="post" className="mt-5 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="name" className="block text-sm font-medium text-slate-700">
                                    Nombre completo
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    required
                                    className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                            </div>
                            <div>
                                <label htmlFor="email" className="block text-sm font-medium text-slate-700">
                                    Correo electrónico
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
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
                                    className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-clinical-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Creando cuenta...' : 'Crear Super-Admin'}
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
