import { Form } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type ProfileUser = {
    id: number;
    name: string;
    email: string;
    role: string;
    email_verified_at: string | null;
};

export default function ProfileEdit({
    user,
    mustVerifyEmail = false,
}: {
    user: ProfileUser;
    mustVerifyEmail?: boolean;
}) {
    return (
        <ClinicalLayout title="Mi Perfil">
            <div className="max-w-2xl space-y-6">
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">Información de la cuenta</h2>
                    {mustVerifyEmail && (
                        <p className="mt-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800">
                            Tu correo electrónico aún no está verificado.
                        </p>
                    )}
                    <Form action="/profile" method="patch" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Nombre</label>
                                    <input
                                        name="name"
                                        defaultValue={user.name}
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Correo</label>
                                    <input
                                        name="email"
                                        type="email"
                                        defaultValue={user.email}
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.email && <p className="mt-1 text-xs text-red-600">{errors.email}</p>}
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    Guardar cambios
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">Cambiar contraseña</h2>
                    <Form action="/password" method="put" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input
                                    name="current_password"
                                    type="password"
                                    required
                                    placeholder="Contraseña actual"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.current_password && (
                                    <p className="text-xs text-red-600">{errors.current_password}</p>
                                )}
                                <input
                                    name="password"
                                    type="password"
                                    required
                                    minLength={8}
                                    placeholder="Nueva contraseña"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.password && <p className="text-xs text-red-600">{errors.password}</p>}
                                <input
                                    name="password_confirmation"
                                    type="password"
                                    required
                                    minLength={8}
                                    placeholder="Confirmar nueva contraseña"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
                                >
                                    Actualizar contraseña
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-2xl border border-red-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-red-700">Eliminar cuenta</h2>
                    <p className="mt-1 text-xs text-slate-500">
                        Ingresa tu contraseña actual para confirmar la eliminación permanente.
                    </p>
                    <Form action="/profile" method="delete" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input
                                    name="password"
                                    type="password"
                                    required
                                    placeholder="Contraseña actual"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.password && <p className="text-xs text-red-600">{errors.password}</p>}
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white hover:bg-red-700 disabled:opacity-60"
                                >
                                    Eliminar mi cuenta
                                </button>
                            </>
                        )}
                    </Form>
                </section>
            </div>
        </ClinicalLayout>
    );
}
