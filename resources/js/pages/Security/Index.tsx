import { Form } from '@inertiajs/react';
import SupportAccessCard, { type SupportGrant, type SupportSessionItem } from '../../components/SupportAccessCard';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import { permissionLabel } from '../../lib/permissions';

type SecurityIndexProps = {
    totpEnabled: boolean;
    totpPending: boolean;
    pendingSecret?: string;
    otpauthUri?: string;
    licenses: string[];
    permissions: string[];
    support_grant?: SupportGrant | null;
    support_sessions?: SupportSessionItem[] | null;
};

export default function SecurityIndex({
    totpEnabled,
    totpPending,
    pendingSecret,
    otpauthUri,
    licenses,
    permissions,
    support_grant,
    support_sessions,
}: SecurityIndexProps) {
    return (
        <ClinicalLayout title="Seguridad, 2FA y Licencias">
            <div className="space-y-6">
                {/* Delegated Support Access Section */}
                <SupportAccessCard grant={support_grant} sessions={support_sessions} baseAction="/seguridad/soporte" />

                {/* TOTP Section */}
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">
                                Autenticación de dos factores (TOTP)
                            </h2>
                            <p className="text-sm text-slate-500">
                                Protege tu cuenta clínica con códigos temporales RFC 6238 (Google Authenticator,
                                Authy, 1Password).
                            </p>
                        </div>
                        <span
                            className={`rounded-full px-3 py-1 text-xs font-semibold ${
                                totpEnabled
                                    ? 'bg-emerald-100 text-emerald-800'
                                    : totpPending
                                      ? 'bg-amber-100 text-amber-800'
                                      : 'bg-slate-100 text-slate-600'
                            }`}
                        >
                            {totpEnabled ? 'Activo' : totpPending ? 'Pendiente de confirmación' : 'Desactivado'}
                        </span>
                    </div>

                    {!totpEnabled && !totpPending && (
                        <Form action="/seguridad/totp/enable" method="post" className="mt-5">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    {processing ? 'Generando clave...' : 'Activar TOTP'}
                                </button>
                            )}
                        </Form>
                    )}

                    {totpPending && pendingSecret && (
                        <div className="mt-5 space-y-4 rounded-xl border border-amber-200 bg-amber-50/60 p-4">
                            <div>
                                <p className="text-xs font-semibold uppercase tracking-wide text-amber-900">
                                    Paso 1: Agrega esta clave a tu app autenticadora
                                </p>
                                <p className="mt-2 select-all rounded-lg border border-amber-200 bg-white px-3 py-2 font-mono text-sm font-semibold tracking-wider text-slate-900">
                                    {pendingSecret}
                                </p>
                                {otpauthUri && (
                                    <p className="mt-1.5 break-all font-mono text-[11px] text-slate-500">
                                        {otpauthUri}
                                    </p>
                                )}
                            </div>

                            <Form action="/seguridad/totp/confirm" method="post" className="flex flex-wrap items-end gap-3">
                                {({ errors, processing }) => (
                                    <>
                                        <div>
                                            <label
                                                htmlFor="confirm-code"
                                                className="block text-xs font-semibold uppercase tracking-wide text-amber-900"
                                            >
                                                Paso 2: Código de 6 dígitos
                                            </label>
                                            <input
                                                id="confirm-code"
                                                name="code"
                                                type="text"
                                                inputMode="numeric"
                                                maxLength={8}
                                                required
                                                placeholder="123456"
                                                className="mt-1 block w-44 rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-sm tracking-widest text-slate-900 focus:border-clinical-600 focus:outline-none"
                                            />
                                            {errors.code && (
                                                <p className="mt-1 text-xs text-red-600">{errors.code}</p>
                                            )}
                                        </div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                        >
                                            {processing ? 'Confirmando...' : 'Confirmar 2FA'}
                                        </button>
                                    </>
                                )}
                            </Form>
                        </div>
                    )}

                    {totpEnabled && (
                        <Form action="/seguridad/totp" method="delete" className="mt-5">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg border border-red-200 bg-red-50 px-4 py-2 text-sm font-semibold text-red-700 transition hover:bg-red-100 disabled:opacity-60"
                                >
                                    {processing ? 'Desactivando...' : 'Desactivar TOTP'}
                                </button>
                            )}
                        </Form>
                    )}
                </section>

                {/* Licenses & Permissions */}
                <div className="grid gap-6 md:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">
                            Licencias activas de la clínica
                        </h2>
                        <p className="mt-1 text-xs text-slate-500">
                            Validadas en backend por middleware en cada petición.
                        </p>
                        <div className="mt-4 flex flex-wrap gap-2">
                            {licenses.length > 0 ? (
                                licenses.map((mod) => (
                                    <span
                                        key={mod}
                                        className="rounded-full border border-clinical-100 bg-clinical-50 px-3 py-1 font-mono text-xs font-medium text-clinical-900"
                                    >
                                        {mod}
                                    </span>
                                ))
                            ) : (
                                <p className="text-sm text-slate-400">Sin módulos licenciados.</p>
                            )}
                        </div>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Permisos del usuario</h2>
                        <p className="mt-1 text-xs text-slate-500">
                            Autorización granular validada en backend.
                        </p>
                        <div className="mt-4 flex flex-wrap gap-2">
                            {permissions.length > 0 ? (
                                permissions.map((perm) => (
                                    <span
                                        key={perm}
                                        title={perm}
                                        className="rounded-full border border-slate-200 bg-slate-50 px-3 py-1 text-xs font-medium text-slate-700"
                                    >
                                        {permissionLabel(perm)}
                                    </span>
                                ))
                            ) : (
                                <p className="text-sm text-slate-400">Sin permisos asignados.</p>
                            )}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
