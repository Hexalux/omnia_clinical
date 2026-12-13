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
    totpEnabled = false,
    totpPending = false,
    pendingSecret = '',
    otpauthUri = '',
}: {
    user: ProfileUser;
    mustVerifyEmail?: boolean;
    totpEnabled?: boolean;
    totpPending?: boolean;
    pendingSecret?: string;
    otpauthUri?: string;
}) {
    return (
        <ClinicalLayout title="Mi Perfil">
            <div className="max-w-2xl space-y-6">
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">Información de la cuenta</h2>
                    {mustVerifyEmail && (
                        <div className="mt-2 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800">
                            <span>Tu correo electrónico aún no está verificado.</span>
                            <Form action="/email/verification-notification" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-amber-600 px-2.5 py-1 text-xs font-semibold text-white hover:bg-amber-700 disabled:opacity-50"
                                    >
                                        {processing ? 'Enviando...' : 'Enviar correo de verificación'}
                                    </button>
                                )}
                            </Form>
                        </div>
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
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">
                                Autenticación de dos factores (2FA / TOTP)
                            </h2>
                            <p className="mt-0.5 text-xs text-slate-500">
                                Protege tu cuenta médica con Google Authenticator, Authy o Microsoft Authenticator.
                            </p>
                        </div>
                        <span
                            className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${
                                totpEnabled
                                    ? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                                    : 'bg-amber-50 text-amber-700 border border-amber-200'
                            }`}
                        >
                            {totpEnabled ? '2FA Activo' : '2FA Inactivo'}
                        </span>
                    </div>

                    {totpEnabled ? (
                        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50/50 p-4">
                            <p className="text-xs text-emerald-900">
                                Tu cuenta solicita un código de 6 dígitos en cada inicio de sesión.
                            </p>
                            <Form action="/seguridad/totp" method="delete">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg border border-rose-200 bg-white px-3 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-50 disabled:opacity-50"
                                    >
                                        {processing ? 'Desactivando...' : 'Desactivar 2FA'}
                                    </button>
                                )}
                            </Form>
                        </div>
                    ) : totpPending ? (
                        <div className="mt-4 space-y-3 rounded-xl border border-sky-200 bg-sky-50/50 p-4">
                            <p className="text-xs text-slate-700">
                                1. Agrega esta clave secreta manualmente en tu app de autenticación (Google
                                Authenticator / Authy):
                            </p>
                            <div className="rounded-lg border border-slate-200 bg-white p-3 font-mono text-sm font-bold tracking-wider text-slate-900 select-all">
                                {pendingSecret}
                            </div>
                            {otpauthUri && (
                                <p className="text-[11px] text-slate-500 break-all">
                                    URI: <code className="font-mono">{otpauthUri}</code>
                                </p>
                            )}
                            <Form action="/seguridad/totp/confirm" method="post" className="flex flex-wrap gap-2 pt-1">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="flex-1 min-w-[180px]">
                                            <input
                                                name="code"
                                                type="text"
                                                inputMode="numeric"
                                                required
                                                minLength={6}
                                                maxLength={8}
                                                placeholder="Código de 6 dígitos"
                                                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            />
                                            {errors.code && (
                                                <p className="mt-1 text-xs text-red-600">{errors.code}</p>
                                            )}
                                        </div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                        >
                                            {processing ? 'Verificando...' : 'Confirmar y activar 2FA'}
                                        </button>
                                    </>
                                )}
                            </Form>
                        </div>
                    ) : (
                        <Form action="/seguridad/totp/enable" method="post" className="mt-4">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                >
                                    {processing ? 'Generando clave...' : 'Configurar 2FA en mi cuenta'}
                                </button>
                            )}
                        </Form>
                    )}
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
