import { Form } from '@inertiajs/react';
import { useEffect, useState } from 'react';

export type SupportGrant = {
    id: number;
    tenant_id: number;
    mode: 'support_read' | 'support_write' | string;
    duration_hours: number;
    ticket_ref?: string | null;
    note?: string | null;
    expires_at: string;
    granted_by_name?: string;
    created_at: string;
};

export type SupportSessionItem = {
    id: number;
    support_user_name?: string;
    mode: string;
    reason: string;
    mfa_verified: boolean;
    started_at: string;
    ended_at?: string | null;
    end_reason?: string | null;
    actions_count?: number;
};

type SessionAction = {
    id: number;
    action: string;
    entity_type?: string | null;
    entity_id?: string | null;
    created_at: string;
};

function formatCountdown(expiresAt: string, nowMs: number): string {
    const diff = new Date(expiresAt).getTime() - nowMs;
    if (diff <= 0) return 'Expirado';
    const totalMin = Math.floor(diff / 60000);
    const days = Math.floor(totalMin / (60 * 24));
    const hours = Math.floor((totalMin % (60 * 24)) / 60);
    const mins = totalMin % 60;
    if (days > 0) return `${days}d ${hours}h ${mins}m`;
    if (hours > 0) return `${hours}h ${mins}m`;
    return `${mins} min`;
}

export default function SupportAccessCard({
    grant,
    sessions = [],
    baseAction = '/seguridad/soporte',
}: {
    grant?: SupportGrant | null;
    sessions?: SupportSessionItem[] | null;
    baseAction?: string;
}) {
    const safeSessions = sessions ?? [];
    const [nowMs, setNowMs] = useState(() => Date.now());
    const [expandedSessionId, setExpandedSessionId] = useState<number | null>(null);
    const [sessionActions, setSessionActions] = useState<Record<number, SessionAction[]>>({});

    useEffect(() => {
        if (!grant) return;
        const timer = setInterval(() => setNowMs(Date.now()), 30000);
        return () => clearInterval(timer);
    }, [grant]);

    const toggleSessionActions = async (sessionId: number) => {
        if (expandedSessionId === sessionId) {
            setExpandedSessionId(null);
            return;
        }
        setExpandedSessionId(sessionId);
        if (!sessionActions[sessionId]) {
            try {
                const res = await fetch(`/seguridad/soporte/sesiones/${sessionId}/acciones`, {
                    headers: { Accept: 'application/json' },
                });
                if (res.ok) {
                    const data = await res.json();
                    setSessionActions((prev) => ({ ...prev, [sessionId]: data.actions ?? [] }));
                }
            } catch {
                // ignore network error in UI preview
            }
        }
    };

    return (
        <section className="rounded-2xl border border-slate-200 bg-white p-6 space-y-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 className="text-base font-semibold text-slate-900">
                        Permitir acceso al equipo de soporte técnico
                    </h2>
                    <p className="mt-0.5 text-xs text-slate-500">
                        Sin tu autorización activa nadie del equipo de soporte puede entrar a tu clínica. El acceso
                        siempre tiene fecha límite, nunca modifica usuarios/MFA/facturación ni accede a secretos CSD, y
                        recibirás un correo al instante cuando soporte ingrese.
                    </p>
                </div>
                {grant ? (
                    <span className="rounded-full bg-emerald-50 border border-emerald-200 px-3 py-1 text-xs font-semibold text-emerald-700">
                        Soporte habilitado · vence en {formatCountdown(grant.expires_at, nowMs)}
                    </span>
                ) : (
                    <span className="rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-600">
                        Desactivado (protegido)
                    </span>
                )}
            </div>

            {grant ? (
                <div className="rounded-xl border border-emerald-200 bg-emerald-50/60 p-4 flex flex-wrap items-center justify-between gap-3">
                    <div className="text-xs text-emerald-950 space-y-1">
                        <p>
                            <strong>Nivel autorizado:</strong>{' '}
                            {grant.mode === 'support_write'
                                ? 'Ver y corregir (escritura controlada)'
                                : 'Solo ver (solo lectura)'}
                        </p>
                        <p>
                            <strong>Expira:</strong> {new Date(grant.expires_at).toLocaleString('es-MX')} (
                            {formatCountdown(grant.expires_at, nowMs)})
                        </p>
                        {grant.ticket_ref && (
                            <p>
                                <strong>Ticket:</strong> {grant.ticket_ref}
                            </p>
                        )}
                        {grant.note && (
                            <p>
                                <strong>Nota:</strong> {grant.note}
                            </p>
                        )}
                    </div>
                    <Form action={`${baseAction}/revocar`} method="post">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-rose-600 px-4 py-2 text-xs font-semibold text-white hover:bg-rose-700 disabled:opacity-50"
                            >
                                {processing ? 'Revocando...' : 'Revocar ahora'}
                            </button>
                        )}
                    </Form>
                </div>
            ) : (
                <Form action={baseAction} method="post" className="grid gap-3 sm:grid-cols-4 items-end">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Duración máxima</label>
                                <select
                                    name="duration_hours"
                                    defaultValue="4"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                >
                                    <option value="4">4 horas</option>
                                    <option value="24">24 horas</option>
                                    <option value="72">72 horas (3 días)</option>
                                    <option value="168">7 días</option>
                                </select>
                                {errors.duration_hours && (
                                    <p className="mt-1 text-xs text-rose-600">{errors.duration_hours}</p>
                                )}
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Nivel de permiso</label>
                                <select
                                    name="mode"
                                    defaultValue="support_read"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                >
                                    <option value="support_read">Solo ver (recomendado)</option>
                                    <option value="support_write">Ver y corregir (escritura controlada)</option>
                                </select>
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Ticket o nota (opcional)
                                </label>
                                <input
                                    name="ticket_ref"
                                    placeholder="Ej. Ticket #402 - Revisar agenda"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                            >
                                {processing ? 'Activando...' : 'Autorizar acceso de soporte'}
                            </button>
                        </>
                    )}
                </Form>
            )}

            {/* Session History */}
            <div className="border-t border-slate-100 pt-4">
                <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                    Historial de sesiones de soporte ({safeSessions.length})
                </h3>
                {safeSessions.length === 0 ? (
                    <p className="mt-2 text-xs text-slate-400">
                        Aún no ha habido sesiones de soporte registradas en esta clínica.
                    </p>
                ) : (
                    <div className="mt-2 divide-y divide-slate-100">
                        {safeSessions.map((s) => (
                            <div key={s.id} className="py-2.5 text-xs">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <div>
                                        <span className="font-semibold text-slate-900">
                                            {s.support_user_name || 'Soporte Omnia'}
                                        </span>{' '}
                                        <span className="text-slate-500">
                                            · {s.mode === 'support_write' ? 'Ver y corregir' : 'Solo ver'} · Motivo:{' '}
                                            {s.reason}
                                        </span>
                                        <p className="text-[11px] text-slate-400">
                                            Inicio: {new Date(s.started_at).toLocaleString('es-MX')}
                                            {s.ended_at
                                                ? ` · Fin: ${new Date(s.ended_at).toLocaleString('es-MX')} (${s.end_reason || 'cerrada'})`
                                                : ' · En curso'}
                                        </p>
                                    </div>
                                    <button
                                        type="button"
                                        onClick={() => toggleSessionActions(s.id)}
                                        className="rounded-md border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                    >
                                        {expandedSessionId === s.id
                                            ? 'Ocultar bitácora'
                                            : `Ver acciones (${s.actions_count ?? 0})`}
                                    </button>
                                </div>
                                {expandedSessionId === s.id && (
                                    <div className="mt-2 rounded-lg bg-slate-50 p-2.5 space-y-1 text-[11px] text-slate-600">
                                        {(sessionActions[s.id] ?? []).length === 0 ? (
                                            <p className="text-slate-400">Sin modificaciones registradas en bitácora.</p>
                                        ) : (
                                            (sessionActions[s.id] ?? []).map((a) => (
                                                <div key={a.id} className="flex justify-between gap-2">
                                                    <span className="font-mono text-slate-800">
                                                        {a.action}
                                                        {a.entity_type ? ` (${a.entity_type})` : ''}
                                                    </span>
                                                    <span className="text-slate-400">
                                                        {new Date(a.created_at).toLocaleString('es-MX')}
                                                    </span>
                                                </div>
                                            ))
                                        )}
                                    </div>
                                )}
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </section>
    );
}
