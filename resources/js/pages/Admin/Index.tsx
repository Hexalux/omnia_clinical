import { Form, usePage } from '@inertiajs/react';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Overview = {
    tenants_total: number;
    tenants_activos: number;
    planes_activos: number;
    suscripciones_activas: number;
    licencias_activas: number;
    licencias_vencidas: number;
    backups_verificados: number;
};
type Tenant = { id: number; name: string; rfc: string | null; email: string | null; is_active: boolean; estado: string | null };
type Plan = { id: number; nombre: string; slug: string; precio: number; limite_usuarios: number; is_active: boolean };
type Backup = { id: number; filename: string; status: string; verify_ok: boolean | null };

type Props = {
    overview: Overview;
    tenants: Tenant[];
    planes: Plan[];
    backups: Backup[];
};

const mxn = (n: number) =>
    new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(n ?? 0);

export default function AdminIndex({ overview, tenants = [], planes = [], backups = [] }: Props) {
    const page = usePage<SharedProps>();
    const toast = (page as unknown as { flash?: { toast?: unknown } }).flash?.toast;

    return (
        <ClinicalLayout title="Panel Super-Admin · Plataforma Omnia">
            <div className="space-y-6">
                {typeof toast === 'string' && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard label="Clínicas Activas" value={`${overview.tenants_activos} / ${overview.tenants_total}`} tone="clinical" />
                    <StatCard label="Suscripciones Activas" value={overview.suscripciones_activas} sub={`${overview.planes_activos} planes activos`} tone="emerald" />
                    <StatCard
                        label="Licencias Activas"
                        value={overview.licencias_activas}
                        sub={`${overview.licencias_vencidas} vencidas`}
                        tone={overview.licencias_vencidas > 0 ? 'amber' : 'emerald'}
                    />
                    <StatCard label="Respaldos Verificados" value={overview.backups_verificados} sub="SHA-256 en platform_backups" />
                </section>

                <div className="grid gap-6 lg:grid-cols-2">
                    <SectionCard title="Clínicas (Tenants)" subtitle="Alta y activación/suspensión inmediata en omnia_medical">
                        <Form action="/admin/tenants" method="post" className="mb-4 grid gap-2 sm:grid-cols-4">
                            <input name="name" required placeholder="Nombre clínica" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm" />
                            <input name="email" type="email" required placeholder="contacto@clinica.mx" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm" />
                            <input name="rfc" placeholder="RFC" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm uppercase" />
                            <button type="submit" className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700">
                                + Clínica
                            </button>
                        </Form>
                        {tenants.length > 0 ? (
                            <div className="space-y-2">
                                {tenants.map((t) => (
                                    <div key={t.id} className="flex items-center justify-between gap-2 rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-medium text-slate-900">#{t.id} {t.name}</div>
                                            <div className="text-xs text-slate-500">{t.email ?? '—'} · RFC: {t.rfc ?? '—'}</div>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            <StatusPill label={t.is_active ? 'activo' : 'suspendido'} variant={t.is_active ? 'emerald' : 'rose'} />
                                            <Form action={`/admin/tenants/${t.id}/estado`} method="post">
                                                <input type="hidden" name="is_active" value={t.is_active ? 'false' : 'true'} />
                                                <button type="submit" className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50">
                                                    {t.is_active ? 'Suspender' : 'Activar'}
                                                </button>
                                            </Form>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin clínicas registradas en omnia_medical." />
                        )}
                    </SectionCard>

                    <SectionCard title="Planes Comerciales" subtitle="Paquetes de usuarios, médicos y consultorios">
                        <Form action="/admin/planes" method="post" className="mb-4 grid gap-2 sm:grid-cols-4">
                            <input name="nombre" required placeholder="Nombre plan" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm" />
                            <input name="slug" required placeholder="slug-plan" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm" />
                            <input name="precio" type="number" step="0.01" required placeholder="Precio MXN" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm" />
                            <button type="submit" className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700">
                                + Plan
                            </button>
                        </Form>
                        {planes.length > 0 ? (
                            <div className="space-y-2">
                                {planes.map((p) => (
                                    <div key={p.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-medium text-slate-900">{p.nombre} <span className="font-mono text-xs text-slate-500">({p.slug})</span></div>
                                            <div className="text-xs text-slate-500">{mxn(p.precio)} / mes · Hasta {p.limite_usuarios} usuarios</div>
                                        </div>
                                        <StatusPill label={p.is_active ? 'activo' : 'inactivo'} variant={p.is_active ? 'emerald' : 'slate'} />
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin planes comerciales configurados." />
                        )}
                    </SectionCard>
                </div>

                <SectionCard title="Respaldos de Plataforma" subtitle="Registro verificado en public.platform_backups">
                    {backups.length > 0 ? (
                        <div className="space-y-2">
                            {backups.map((b) => (
                                <div key={b.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3 text-sm">
                                    <span className="font-mono text-xs text-slate-800">{b.filename}</span>
                                    <StatusPill label={b.verify_ok ? 'verificado' : b.status} variant={b.verify_ok ? 'emerald' : 'amber'} />
                                </div>
                            ))}
                        </div>
                    ) : (
                        <EmptyState message="Sin respaldos registrados aún. Ejecuta `omnia:backup --execute` para generar el primero." />
                    )}
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
