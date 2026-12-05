import { usePage } from '@inertiajs/react';
import ClinicalLayout from '../layouts/ClinicalLayout';
import type { ModuleStatus, SharedProps } from '../types/app';

type DashboardProps = {
    rlsActive: boolean;
    modules: ModuleStatus[];
};

export default function Dashboard({ rlsActive, modules }: DashboardProps) {
    const { props } = usePage<SharedProps>();
    const user = props.auth?.user;
    const tenant = props.tenant;

    return (
        <ClinicalLayout title="Panel Clínico">
            <div className="space-y-6">
                {/* Summary cards */}
                <section className="grid gap-4 sm:grid-cols-3">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5">
                        <p className="text-xs font-medium uppercase tracking-wide text-slate-500">
                            Clínica / Tenant
                        </p>
                        <p className="mt-2 text-lg font-semibold text-slate-900">
                            {tenant?.name ?? 'Sin asignar'}
                        </p>
                        <p className="mt-1 text-xs text-slate-500">
                            ID #{tenant?.id ?? '—'} · Estado: {tenant?.estado ?? '—'}
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5">
                        <p className="text-xs font-medium uppercase tracking-wide text-slate-500">
                            Aislamiento PostgreSQL RLS
                        </p>
                        <p className="mt-2 flex items-center gap-2 text-lg font-semibold text-emerald-700">
                            <span className="inline-block size-2.5 rounded-full bg-emerald-500" />
                            {rlsActive ? 'Activo (SET LOCAL)' : 'Inactivo'}
                        </p>
                        <p className="mt-1 text-xs text-slate-500">
                            Transacción aislada por petición en pool pgx/v5
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5">
                        <p className="text-xs font-medium uppercase tracking-wide text-slate-500">
                            Sesión activa
                        </p>
                        <p className="mt-2 text-lg font-semibold text-slate-900">
                            {user?.name ?? '—'}
                        </p>
                        <p className="mt-1 text-xs text-slate-500">
                            Rol: {user?.role ?? '—'} · {user?.email ?? ''}
                        </p>
                    </div>
                </section>

                {/* Migration modules status */}
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">
                                Hoja de ruta de migración desde Omnia Medical
                            </h2>
                            <p className="text-sm text-slate-500">
                                Migración gradual por dominio sobre Laravel Go + React + TypeScript
                            </p>
                        </div>
                    </div>

                    <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                        {modules.map((mod) => (
                            <div
                                key={mod.key}
                                className="rounded-xl border border-slate-200 p-4 transition hover:border-slate-300"
                            >
                                <div className="flex items-center justify-between gap-2">
                                    <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                                        {mod.phase}
                                    </span>
                                    <span
                                        className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${
                                            mod.status === 'active'
                                                ? 'bg-emerald-100 text-emerald-800'
                                                : 'bg-slate-100 text-slate-600'
                                        }`}
                                    >
                                        {mod.status === 'active' ? 'Activo' : 'Planificado'}
                                    </span>
                                </div>
                                <h3 className="mt-2 text-sm font-semibold text-slate-900">{mod.name}</h3>
                                <p className="mt-1 text-xs leading-relaxed text-slate-600">
                                    {mod.description}
                                </p>
                            </div>
                        ))}
                    </div>
                </section>
            </div>
        </ClinicalLayout>
    );
}
