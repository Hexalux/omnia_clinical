import { Form } from '@inertiajs/react';
import { EmptyState, SectionCard, StatusPill } from './UiPrimitives';

export type OwnershipTransferItem = {
    id: number;
    tenant_id: number;
    from_user_id: number | null;
    from_user_name: string | null;
    to_user_id: number;
    to_user_name: string | null;
    to_user_email: string | null;
    actor_user_id: number | null;
    actor_name: string | null;
    actor_type: string;
    previous_owner_new_role: string;
    reason: string;
    ip_address: string | null;
    created_at: string;
};

type CandidateUser = {
    id: number;
    name: string;
    email: string;
    role: string;
    is_active: boolean;
};

type Props = {
    ownerUserId?: number | null;
    isCurrentOwner?: boolean;
    users: CandidateUser[];
    transfers?: OwnershipTransferItem[] | null;
};

const PREV_ROLE_OPTIONS = [
    { value: 'medico', label: 'Médico (conserva agenda y expediente)' },
    { value: 'admin', label: 'Administrador operativo' },
    { value: 'tenant_admin', label: 'Co-administrador (Tenant Admin)' },
    { value: 'recepcion', label: 'Recepción' },
    { value: 'suspendido', label: 'Suspender cuenta anterior' },
];

export default function OwnershipTransferCard({
    ownerUserId,
    isCurrentOwner = false,
    users,
    transfers = [],
}: Props) {
    const safeTransfers = transfers ?? [];
    const currentOwner = users.find((u) => u.id === ownerUserId) ?? null;
    const eligibleCandidates = users.filter(
        (u) => u.is_active && u.id !== ownerUserId && u.role !== 'superadmin' && u.role !== 'super_admin',
    );

    return (
        <SectionCard
            title="Titularidad de la clínica (Tenant Admin)"
            subtitle="Solo el titular actual (o el Super-Admin en SaaS / CLI en On-Premise) puede transferir la titularidad administrativa"
        >
            <div className="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50 px-4 py-3 text-sm">
                <div>
                    <div className="text-xs font-medium uppercase tracking-wide text-slate-500">Titular actual</div>
                    <div className="font-semibold text-slate-900">
                        {currentOwner ? `${currentOwner.name} (${currentOwner.email})` : 'No asignado explícitamente'}
                    </div>
                </div>
                <StatusPill
                    label={isCurrentOwner ? 'Eres el titular' : 'Solo lectura'}
                    variant={isCurrentOwner ? 'emerald' : 'slate'}
                />
            </div>

            {isCurrentOwner ? (
                eligibleCandidates.length > 0 ? (
                    <Form action="/administracion/titularidad" method="post" className="mb-5 space-y-3 rounded-xl border border-amber-200 bg-amber-50/40 p-4">
                        {({ processing }) => (
                            <>
                                <div className="text-xs font-semibold text-amber-900">
                                    Transferir titularidad a otro usuario activo de la clínica
                                </div>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Nuevo titular (pasará a Tenant Admin conservando su acceso clínico)
                                        </label>
                                        <select
                                            name="to_user_id"
                                            required
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="">Selecciona usuario...</option>
                                            {eligibleCandidates.map((u) => (
                                                <option key={u.id} value={u.id}>
                                                    {u.name} · {u.email} ({u.role})
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Rol para el titular anterior tras el traspaso
                                        </label>
                                        <select
                                            name="previous_owner_new_role"
                                            defaultValue="medico"
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            {PREV_ROLE_OPTIONS.map((opt) => (
                                                <option key={opt.value} value={opt.value}>
                                                    {opt.label}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                </div>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Motivo del cambio (mín. 10 caracteres)
                                        </label>
                                        <input
                                            name="reason"
                                            required
                                            minLength={10}
                                            placeholder="Ej. Cambio de dirección médica / administración"
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Confirma tu contraseña actual
                                        </label>
                                        <input
                                            name="password"
                                            type="password"
                                            required
                                            placeholder="Contraseña del titular actual"
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        />
                                    </div>
                                </div>
                                <label className="flex items-center gap-2 text-xs text-slate-700">
                                    <input type="checkbox" name="update_tenant_email" value="true" />
                                    Actualizar también el correo institucional de la clínica al del nuevo titular
                                </label>
                                <div className="flex justify-end">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-amber-600 px-4 py-2 text-xs font-semibold text-white hover:bg-amber-700 disabled:opacity-60"
                                    >
                                        {processing ? 'Transfiriendo...' : 'Transferir titularidad'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                ) : (
                    <p className="mb-4 rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-xs text-slate-600">
                        No hay otros usuarios activos en la clínica para recibir la titularidad. Registra primero al médico o usuario destino en la pestaña Usuarios.
                    </p>
                )
            ) : null}

            <div className="text-xs font-semibold uppercase tracking-wide text-slate-500 mb-2">
                Historial auditable de cambios de titularidad
            </div>
            {safeTransfers.length > 0 ? (
                <div className="space-y-2">
                    {safeTransfers.map((tr) => (
                        <div
                            key={tr.id}
                            className="rounded-xl border border-slate-200 px-3.5 py-2.5 text-xs text-slate-700"
                        >
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <span className="font-semibold text-slate-900">
                                    {tr.from_user_name ?? 'Sin titular previo'} → {tr.to_user_name ?? `Usuario #${tr.to_user_id}`}
                                </span>
                                <StatusPill label={tr.actor_type} variant="slate" />
                            </div>
                            <div className="mt-1 text-slate-600">Motivo: {tr.reason}</div>
                            <div className="mt-0.5 text-[11px] text-slate-500">
                                Ejecutado por: {tr.actor_name ?? tr.actor_type} · Rol anterior: {tr.previous_owner_new_role} ·{' '}
                                {new Date(tr.created_at).toLocaleString('es-MX')}
                            </div>
                        </div>
                    ))}
                </div>
            ) : (
                <EmptyState message="Sin cambios de titularidad registrados en esta clínica." />
            )}
        </SectionCard>
    );
}
