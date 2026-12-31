import { Link, usePage } from '@inertiajs/react';
import { SectionCard, StatCard, StatusPill } from '../components/UiPrimitives';
import { BuildingIcon, GridIcon, ShieldIcon, UserIcon } from '../components/UiIcons';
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
                {/* Quick actions strip */}
                <section className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-teal-200 bg-gradient-to-br from-teal-50/70 via-white to-sky-50/60 p-4 shadow-xs sm:p-5">
                    <div className="min-w-0">
                        <h2 className="truncate text-base font-bold text-slate-900">
                            Hola, {user?.name ?? 'Equipo Clínico'}
                        </h2>
                        <p className="mt-0.5 text-xs text-slate-600">
                            Accesos directos para comenzar tu jornada clínica
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Link
                            href="/consultas"
                            className="rounded-xl bg-clinical-600 px-3.5 py-2 text-xs font-semibold text-white shadow-xs transition hover:bg-clinical-700"
                        >
                            Consultas del Día →
                        </Link>
                        <Link
                            href="/agenda"
                            className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-50"
                        >
                            Agenda y Citas
                        </Link>
                        <Link
                            href="/expediente"
                            className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-50"
                        >
                            Expediente Clínico
                        </Link>
                    </div>
                </section>

                {/* Summary cards */}
                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    <StatCard
                        label="Clínica / Tenant"
                        value={tenant?.name ?? 'Sin asignar'}
                        sub={`ID #${tenant?.id ?? '—'} · Estado: ${tenant?.estado ?? '—'}`}
                        icon={<BuildingIcon className="h-4 w-4" />}
                    />
                    <StatCard
                        label="Aislamiento PostgreSQL RLS"
                        value={rlsActive ? 'Activo' : 'Inactivo'}
                        sub="Transacción aislada por petición (SET LOCAL)"
                        tone={rlsActive ? 'emerald' : 'rose'}
                        icon={<ShieldIcon className="h-4 w-4" />}
                    />
                    <StatCard
                        label="Sesión activa"
                        value={user?.role ?? '—'}
                        sub={user?.email ?? ''}
                        tone="clinical"
                        icon={<UserIcon className="h-4 w-4" />}
                    />
                </section>

                {/* Operational modules */}
                <SectionCard
                    title="Módulos operativos de Omnia Clinical"
                    subtitle="Plataforma clínica integral sobre Laravel Go + React + TypeScript"
                    icon={<GridIcon className="h-4 w-4" />}
                >
                    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                        {modules.map((mod) => (
                            <div
                                key={mod.key}
                                className="flex h-full flex-col justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-xs transition hover:border-clinical-200"
                            >
                                <div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="text-xs font-bold uppercase tracking-wide text-slate-500">
                                            {mod.phase}
                                        </span>
                                        <StatusPill
                                            label={mod.status === 'active' ? 'Activo' : 'Planeado'}
                                            variant={mod.status === 'active' ? 'emerald' : 'slate'}
                                            dot={mod.status === 'active'}
                                        />
                                    </div>
                                    <h3 className="mt-2 text-sm font-semibold text-slate-900">{mod.name}</h3>
                                    <p className="mt-1 text-xs leading-relaxed text-slate-500">{mod.description}</p>
                                </div>
                            </div>
                        ))}
                    </div>
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
