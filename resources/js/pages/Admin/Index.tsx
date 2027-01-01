import { Form, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import AdminIntegrationsTab, { type PlatformIntegrationsData } from '../../components/AdminIntegrationsTab';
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

type Tenant = {
    id: number;
    owner_user_id?: number | null;
    owner_name?: string | null;
    owner_email?: string | null;
    name: string;
    rfc: string | null;
    email: string | null;
    is_active: boolean;
    estado: string | null;
    deshabilitado_en?: string | null;
    purgar_despues_de?: string | null;
};

type OwnershipCandidate = {
    id: number;
    tenant_id: number;
    name: string;
    email: string;
    role: string;
    is_active: boolean;
};

type Plan = {
    id: number;
    nombre: string;
    slug: string;
    descripcion: string | null;
    precio: number;
    limite_usuarios: number;
    limite_medicos: number | null;
    limite_consultorios: number | null;
    limite_camas: number | null;
    limite_camas_urgencias: number | null;
    limite_quirofanos: number | null;
    deployment_mode: string;
    is_active: boolean;
    modulos?: string[];
    modulo_slugs?: string[];
};

type TenantAddon = {
    id: number;
    tenant_id: number;
    addon_type: string;
    quantity: number;
    precio: number;
    is_active: boolean;
    expires_at: string | null;
};

type Suscripcion = {
    id: number;
    tenant_id: number;
    plan_id: number;
    estado: string;
    ciclo: string;
    fecha_inicio: string;
    fecha_fin: string | null;
    dias_gracia?: number;
    precio_pactado: number;
    moneda: string;
    estado_pago: string | null;
    renovacion_automatica: boolean;
    access_status?: 'unmanaged' | 'active' | 'due_soon' | 'grace' | 'read_only' | string;
    grace_ends_on?: string | null;
    days_left?: number | null;
};

type SubscriptionStats = {
    mrr_mxn: number;
    active: number;
    due_soon: number;
    grace: number;
    read_only: number;
    unmanaged: number;
};

type SubscriptionPayment = {
    id: number;
    tenant_id: number;
    suscripcion_id: number;
    monto_mxn: number;
    meses: number;
    fecha_fin_antes: string | null;
    fecha_fin_despues: string;
    metodo: string;
    referencia: string | null;
    notas: string | null;
    created_at: string;
};

type Licencia = {
    id: number;
    codigo_licencia: string;
    tenant_id: number;
    modulo_id: number;
    fecha_inicio: string | null;
    fecha_fin: string | null;
    limite_usuarios: number | null;
    is_active: boolean;
};

type Modulo = {
    id: number;
    nombre: string;
    slug: string;
    is_active: boolean;
};

type TenantModule = {
    id: number;
    tenant_id: number;
    module_key: string;
    enabled: boolean;
    expires_at: string | null;
};

type Backup = {
    id: number;
    filename: string;
    status: string;
    size_bytes: number | null;
    sha256: string | null;
    verify_ok: boolean | null;
    finished_at: string | null;
};

type AuditEntry = {
    id: number;
    tenant_id: number | null;
    user_id: number | null;
    action: string;
    resource: string | null;
    resource_id: number | null;
    ip_address: string | null;
    created_at: string;
};

type SystemInfo = {
    version: string;
    commit: string;
    app_env: string;
    deployment_mode?: string;
    is_on_premise?: boolean;
    multi_tenant_enabled?: boolean;
    pac_mode: string;
    mail_mailer: string;
    mail_effective?: string;
    gotenberg_configured: boolean;
};

type MailQueueFailure = {
    id: string;
    job: string;
    error: string;
    failed_at: string;
};

type MailQueueStatus = {
    effective_mailer: string;
    connection: string;
    async: boolean;
    pending: number;
    delayed: number;
    reserved: number;
    oldest_pending?: string;
    worker_stalled: boolean;
    failed_count: number;
    failures: MailQueueFailure[] | null;
    error?: string;
};

type SMTPConfig = {
    host: string;
    port: number;
    encryption: 'tls' | 'ssl' | 'none' | string;
    username: string;
    has_password: boolean;
    from_address: string;
    from_name: string;
    is_active: boolean;
    source: string;
    last_verified_at?: string | null;
    last_verify_status?: string;
    last_verify_message?: string;
};

type AdminSupportGrant = {
    id: number;
    tenant_id: number;
    tenant_name: string;
    granted_by_name?: string;
    mode: 'support_read' | 'support_write' | string;
    duration_hours: number;
    ticket_ref?: string | null;
    note?: string | null;
    expires_at: string;
    revoked_at?: string | null;
    created_at: string;
};

type Props = {
    overview: Overview;
    tenants?: Tenant[] | null;
    planes?: Plan[] | null;
    suscripciones?: Suscripcion[] | null;
    subscription_stats?: SubscriptionStats;
    licencias?: Licencia[] | null;
    modulos?: Modulo[] | null;
    tenant_modules?: TenantModule[] | null;
    addons?: TenantAddon[] | null;
    backups?: Backup[] | null;
    audit_logs?: AuditEntry[] | null;
    system_info?: SystemInfo;
    smtp_config?: SMTPConfig;
    mail_queue?: MailQueueStatus;
    platform_integrations?: PlatformIntegrationsData;
    support_grants?: AdminSupportGrant[] | null;
    ownership_candidates?: OwnershipCandidate[] | null;
    admin_has_mfa?: boolean;
};

type TabKey = 'tenants' | 'soporte' | 'licencias' | 'suscripciones' | 'planes' | 'integraciones' | 'sistema' | 'auditoria';

const CORE_MODULE_KEYS = [
    { key: 'agenda', label: 'Agenda y Citas' },
    { key: 'expediente', label: 'Expediente Clínico / Hospital' },
    { key: 'farmacia', label: 'Farmacia, POS y Compras' },
    { key: 'facturacion', label: 'Facturación CFDI 4.0 y Finanzas' },
    { key: 'seguridad', label: 'Seguridad, 2FA y Auditoría' },
    { key: 'integracion', label: 'API e Integraciones Externas' },
];

const ADDON_PRESETS: Record<string, { label: string; packs: number[] }> = {
    usuarios: { label: 'Usuarios (asientos)', packs: [1, 3, 5, 10] },
    consultorios: { label: 'Consultorios / Sedes', packs: [1, 3, 5, 10] },
    camas_hospitalizacion: { label: 'Camas Hospitalización', packs: [3, 6, 10] },
    camas_urgencias: { label: 'Camas Urgencias (Adultos/Pediatría)', packs: [3, 6, 10] },
    quirofanos: { label: 'Quirófanos', packs: [1, 3, 5] },
    storage_gb: { label: 'Almacenamiento Clínico (GB)', packs: [5, 10, 25, 50] },
};

const mxn = (n: number) =>
    new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(n ?? 0);

const fmtMB = (bytes: number | null) =>
    bytes && bytes > 0 ? `${(bytes / (1024 * 1024)).toFixed(2)} MB` : '—';

export default function AdminIndex({
    overview,
    tenants = [],
    planes = [],
    suscripciones = [],
    subscription_stats,
    licencias = [],
    modulos = [],
    tenant_modules = [],
    addons = [],
    backups = [],
    audit_logs = [],
    system_info,
    smtp_config,
    mail_queue,
    platform_integrations,
    support_grants = [],
    ownership_candidates = [],
    admin_has_mfa = false,
}: Props) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown; status?: unknown } }).flash;
    const toast =
        (typeof flash?.toast === 'string' && flash.toast) ||
        (typeof page.props.status === 'string' && page.props.status) ||
        null;

    const safeTenants = tenants ?? [];
    const safePlanes = planes ?? [];
    const safeSubs = suscripciones ?? [];
    const safeLics = licencias ?? [];
    const safeModulos = modulos ?? [];
    const safeTenantModules = tenant_modules ?? [];
    const safeAddons = addons ?? [];
    const safeBackups = backups ?? [];
    const safeAudits = audit_logs ?? [];
    const safeCandidates = ownership_candidates ?? [];
    const isOnPremiseSingleTenantLocked = Boolean(system_info?.is_on_premise) && safeTenants.length >= 1;

    const [activeTab, setActiveTab] = useState<TabKey>('tenants');
    const [tenantQuery, setTenantQuery] = useState('');
    const [editingTenantId, setEditingTenantId] = useState<number | null>(null);
    const [ownershipTenant, setOwnershipTenant] = useState<Tenant | null>(null);
    const [assignPlanTenant, setAssignPlanTenant] = useState<Tenant | null>(null);
    const [assignPlanId, setAssignPlanId] = useState<number>(0);
    const [assignCiclo, setAssignCiclo] = useState<'mensual' | 'anual' | 'prueba_60' | 'cortesia'>('mensual');
    const [assignFechaFin, setAssignFechaFin] = useState<string>('');
    const [assignDiasGracia, setAssignDiasGracia] = useState<number>(10);
    const [assignPrecio, setAssignPrecio] = useState<string>('');
    const [assignNotas, setAssignNotas] = useState<string>('');
    const [auditQuery, setAuditQuery] = useState('');
    const [planModuloIDs, setPlanModuloIDs] = useState<number[]>([]);
    const [addonType, setAddonType] = useState<string>('usuarios');
    const [addonQty, setAddonQty] = useState<number>(3);
    const [subFilter, setSubFilter] = useState<'all' | 'attention' | 'active' | 'grace' | 'read_only'>('all');
    const [paySub, setPaySub] = useState<Suscripcion | null>(null);
    const [payMonths, setPayMonths] = useState<number>(1);
    const [payAmount, setPayAmount] = useState<string>('');
    const [historySub, setHistorySub] = useState<Suscripcion | null>(null);
    const [historyPayments, setHistoryPayments] = useState<SubscriptionPayment[]>([]);
    const [historyLoading, setHistoryLoading] = useState<boolean>(false);

    const openPaymentModal = (sub: Suscripcion) => {
        const monthly = sub.ciclo === 'anual' ? sub.precio_pactado / 12 : sub.precio_pactado;
        setPaySub(sub);
        setPayMonths(1);
        setPayAmount(monthly > 0 ? monthly.toFixed(2) : '0.00');
    };

    const openHistoryModal = async (sub: Suscripcion) => {
        setHistorySub(sub);
        setHistoryPayments([]);
        setHistoryLoading(true);
        try {
            const resp = await fetch(`/admin/suscripciones/${sub.id}/pagos`, {
                headers: { Accept: 'application/json' },
            });
            if (resp.ok) {
                const data = (await resp.json()) as { payments?: SubscriptionPayment[] };
                setHistoryPayments(data.payments ?? []);
            }
        } finally {
            setHistoryLoading(false);
        }
    };

    const filteredSubs = useMemo(() => {
        return safeSubs.filter((s) => {
            const st = s.access_status ?? 'unmanaged';
            if (subFilter === 'all') return true;
            if (subFilter === 'attention') return st === 'due_soon' || st === 'grace' || st === 'read_only';
            return st === subFilter;
        });
    }, [safeSubs, subFilter]);

    const accessBadge = (st?: string, daysLeft?: number | null) => {
        switch (st) {
            case 'active':
                return <StatusPill label={`Al corriente${daysLeft != null ? ` (${daysLeft}d)` : ''}`} variant="emerald" />;
            case 'due_soon':
                return <StatusPill label={`Por vencer (${daysLeft ?? 0}d)`} variant="amber" />;
            case 'grace':
                return <StatusPill label={`En gracia (${daysLeft ?? 0}d)`} variant="amber" />;
            case 'read_only':
                return <StatusPill label="Solo lectura" variant="rose" />;
            default:
                return <StatusPill label="Sin vigencia" variant="slate" />;
        }
    };

    const tenantById = useMemo(
        () => new Map(safeTenants.map((t) => [t.id, t.name])),
        [safeTenants],
    );
    const planById = useMemo(
        () => new Map(safePlanes.map((p) => [p.id, p.nombre])),
        [safePlanes],
    );
    const subByTenant = useMemo(() => {
        const m = new Map<number, Suscripcion>();
        for (const s of suscripciones ?? []) {
            if (!m.has(s.tenant_id)) {
                m.set(s.tenant_id, s);
            }
        }
        return m;
    }, [suscripciones]);
    const calcDefaultFechaFin = (
        ciclo: 'mensual' | 'anual' | 'prueba_60' | 'cortesia',
    ) => {
        const d = new Date();
        if (ciclo === 'prueba_60') {
            d.setUTCDate(d.getUTCDate() + 60);
        } else if (ciclo === 'anual') {
            d.setUTCFullYear(d.getUTCFullYear() + 1);
        } else {
            d.setUTCMonth(d.getUTCMonth() + 1);
        }
        return d.toISOString().slice(0, 10);
    };
    const isStandaloneLegacyPlan = (slug?: string) =>
        slug === 'prueba-gratuita-60' || slug === 'cortesia';
    const openAssignPlan = (t: Tenant) => {
        const currentSub = subByTenant.get(t.id);
        const commercialPlans = safePlanes.filter(
            (p) => p.is_active && !isStandaloneLegacyPlan(p.slug),
        );
        const initialPlan =
            commercialPlans.find((p) => p.id === currentSub?.plan_id) ??
            commercialPlans[0] ??
            safePlanes[0];
        const initialCiclo: 'mensual' | 'anual' | 'prueba_60' | 'cortesia' =
            currentSub?.ciclo === 'anual'
                ? 'anual'
                : currentSub?.ciclo === 'prueba_60' &&
                    initialPlan?.slug !== 'corporativo-on-premise'
                  ? 'prueba_60'
                  : currentSub?.ciclo === 'cortesia'
                    ? 'cortesia'
                    : 'mensual';
        setAssignPlanTenant(t);
        setAssignPlanId(initialPlan?.id ?? 0);
        setAssignCiclo(initialCiclo);
        setAssignDiasGracia(currentSub?.dias_gracia ?? 10);
        setAssignFechaFin(
            currentSub?.fecha_fin
                ? currentSub.fecha_fin.slice(0, 10)
                : calcDefaultFechaFin(initialCiclo),
        );
        setAssignPrecio(
            initialCiclo === 'prueba_60' || initialCiclo === 'cortesia'
                ? '0'
                : currentSub && currentSub.precio_pactado > 0
                  ? String(currentSub.precio_pactado)
                  : '',
        );
        setAssignNotas('');
    };
    const selectedAssignPlan = useMemo(
        () => safePlanes.find((p) => p.id === assignPlanId) ?? null,
        [safePlanes, assignPlanId],
    );
    const previewRuntimeModules = useMemo(() => {
        const mapSlug: Record<string, string> = {
            salud: 'expediente',
            urgencias: 'expediente',
            hospitalizacion: 'expediente',
            quirofanos: 'expediente',
            diagnostico: 'expediente',
            agenda: 'agenda',
            farmacia: 'farmacia',
            facturacion: 'facturacion',
            cuentas: 'facturacion',
            rrhh: 'facturacion',
            nomina: 'facturacion',
            integracion: 'integracion',
            gobierno: 'seguridad',
            respaldo: 'seguridad',
        };
        const enabled = new Set<string>(['seguridad', 'integracion']);
        const sourceSlugs =
            selectedAssignPlan?.modulo_slugs && selectedAssignPlan.modulo_slugs.length > 0
                ? selectedAssignPlan.modulo_slugs
                : (selectedAssignPlan?.modulos ?? []);
        for (const raw of sourceSlugs) {
            const mapped = mapSlug[raw.toLowerCase().trim()];
            if (mapped) enabled.add(mapped);
        }
        return [
            { key: 'expediente', label: 'Expediente / Hospital' },
            { key: 'agenda', label: 'Agenda y Citas' },
            { key: 'farmacia', label: 'Farmacia y POS' },
            { key: 'facturacion', label: 'CFDI / Finanzas / RRHH' },
            { key: 'integracion', label: 'WhatsApp / IA / MP' },
            { key: 'seguridad', label: 'Seguridad y 2FA' },
        ].map((m) => ({ ...m, enabled: enabled.has(m.key) }));
    }, [selectedAssignPlan]);
    const moduloById = useMemo(
        () => new Map(safeModulos.map((m) => [m.id, m.nombre])),
        [safeModulos],
    );

    const filteredTenants = useMemo(() => {
        const q = tenantQuery.trim().toLowerCase();
        if (!q) return safeTenants;
        return safeTenants.filter(
            (t) =>
                t.name.toLowerCase().includes(q) ||
                (t.email ?? '').toLowerCase().includes(q) ||
                (t.rfc ?? '').toLowerCase().includes(q),
        );
    }, [safeTenants, tenantQuery]);

    const filteredAudits = useMemo(() => {
        const q = auditQuery.trim().toLowerCase();
        if (!q) return safeAudits;
        return safeAudits.filter(
            (a) =>
                a.action.toLowerCase().includes(q) ||
                (a.resource ?? '').toLowerCase().includes(q) ||
                String(a.tenant_id ?? '').includes(q),
        );
    }, [safeAudits, auditQuery]);

    const today = new Date().toISOString().slice(0, 10);
    const nextYear = new Date(Date.now() + 365 * 86400000).toISOString().slice(0, 10);

    const safeGrants = support_grants ?? [];
    const activeGrants = useMemo(
        () => safeGrants.filter((g) => !g.revoked_at && new Date(g.expires_at).getTime() > Date.now()),
        [safeGrants],
    );
    const activeGrantByTenant = useMemo(() => {
        const m = new Map<number, AdminSupportGrant>();
        for (const g of activeGrants) m.set(g.tenant_id, g);
        return m;
    }, [activeGrants]);
    const [enterSupportGrant, setEnterSupportGrant] = useState<AdminSupportGrant | null>(null);

    const fmtRemaining = (expiresAt: string) => {
        const mins = Math.max(1, Math.floor((new Date(expiresAt).getTime() - Date.now()) / 60000));
        if (mins >= 1440) return `${Math.floor(mins / 1440)} d`;
        if (mins >= 60) return `${Math.floor(mins / 60)} h`;
        return `${mins} min`;
    };

    const tabs: { key: TabKey; label: string; count?: number }[] = [
        { key: 'tenants', label: 'Clínicas', count: safeTenants.length },
        { key: 'soporte', label: 'Soporte Autorizado', count: activeGrants.length },
        { key: 'licencias', label: 'Licencias y Módulos', count: safeTenantModules.length + safeLics.length },
        { key: 'suscripciones', label: 'Suscripciones', count: safeSubs.length },
        { key: 'planes', label: 'Planes y Add-ons', count: safePlanes.length + safeAddons.length },
        { key: 'integraciones', label: 'Integraciones Globales' },
        { key: 'sistema', label: 'Respaldos y Correo', count: safeBackups.length },
        { key: 'auditoria', label: 'Auditoría', count: safeAudits.length },
    ];

    return (
        <ClinicalLayout title="Panel Super-Admin · Omnia Clinical">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard
                        label="Clínicas Activas"
                        value={`${overview.tenants_activos} / ${overview.tenants_total}`}
                        tone="clinical"
                    />
                    <StatCard
                        label="Suscripciones Activas"
                        value={overview.suscripciones_activas}
                        sub={`${overview.planes_activos} planes activos`}
                        tone="emerald"
                    />
                    <StatCard
                        label="Licencias Activas"
                        value={overview.licencias_activas}
                        sub={`${overview.licencias_vencidas} vencidas`}
                        tone={overview.licencias_vencidas > 0 ? 'amber' : 'emerald'}
                    />
                    <StatCard
                        label="Respaldos Verificados"
                        value={overview.backups_verificados}
                        sub="SHA-256 en platform_backups"
                    />
                </section>

                {/* Navegación por pestañas */}
                <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-3">
                    {tabs.map((tab) => {
                        const isActive = activeTab === tab.key;
                        return (
                            <button
                                key={tab.key}
                                type="button"
                                onClick={() => setActiveTab(tab.key)}
                                className={`inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-semibold transition ${
                                    isActive
                                        ? 'bg-slate-900 text-white shadow-xs'
                                        : 'bg-white text-slate-700 border border-slate-200 hover:bg-slate-50'
                                }`}
                            >
                                <span>{tab.label}</span>
                                {typeof tab.count === 'number' && (
                                    <span
                                        className={`rounded-full px-1.5 py-0.5 text-xs ${
                                            isActive ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'
                                        }`}
                                    >
                                        {tab.count}
                                    </span>
                                )}
                            </button>
                        );
                    })}
                </div>

                {/* ==================== TAB 1: CLÍNICAS ==================== */}
                {activeTab === 'tenants' && (
                    <SectionCard
                        title="Clínicas (Tenants)"
                        subtitle="Alta, edición, reenvío de activación 24h y suspensión inmediata"
                    >
                        {isOnPremiseSingleTenantLocked ? (
                            <div className="mb-4 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-2.5 text-xs text-amber-900">
                                Modo <strong>On-Premise</strong> activo: la creación de múltiples clínicas (multi-tenant) está deshabilitada en esta instancia.
                            </div>
                        ) : (
                            <Form action="/admin/tenants" method="post" className="mb-4 grid gap-2 sm:grid-cols-3 lg:grid-cols-6">
                                <input
                                    name="name"
                                    required
                                    placeholder="Nombre clínica"
                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <input
                                    name="email"
                                    type="email"
                                    required
                                    placeholder="admin@clinica.mx"
                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <input
                                    name="rfc"
                                    placeholder="RFC (opcional)"
                                    className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm uppercase"
                                />
                                <select
                                    name="plan_id"
                                    defaultValue=""
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="">Plan (opcional al alta)</option>
                                    {safePlanes
                                        .filter((p) => p.is_active)
                                        .map((p) => (
                                            <option key={p.id} value={p.id}>
                                                {p.nombre} ({mxn(p.precio)}/mes)
                                            </option>
                                        ))}
                                </select>
                                <select
                                    name="ciclo"
                                    defaultValue="mensual"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="mensual">Pago mensual</option>
                                    <option value="anual">Anual (-20%)</option>
                                </select>
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-3 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                >
                                    + Registrar Clínica
                                </button>
                            </Form>
                        )}

                        <div className="mb-3">
                            <input
                                value={tenantQuery}
                                onChange={(e) => setTenantQuery(e.target.value)}
                                placeholder="Buscar clínica por nombre, correo o RFC..."
                                className="w-full max-w-sm rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                            />
                        </div>

                        {filteredTenants.length > 0 ? (
                            <div className="space-y-2.5">
                                {filteredTenants.map((t) => (
                                    <div key={t.id} className="rounded-xl border border-slate-200 p-3.5">
                                        {editingTenantId === t.id ? (
                                            <Form
                                                action={`/admin/tenants/${t.id}`}
                                                method="post"
                                                onSuccess={() => setEditingTenantId(null)}
                                                className="grid gap-2 sm:grid-cols-4"
                                            >
                                                <input
                                                    name="name"
                                                    required
                                                    defaultValue={t.name}
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                                />
                                                <input
                                                    name="email"
                                                    type="email"
                                                    required
                                                    defaultValue={t.email ?? ''}
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                                />
                                                <input
                                                    name="rfc"
                                                    defaultValue={t.rfc ?? ''}
                                                    placeholder="RFC"
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 font-mono text-sm uppercase"
                                                />
                                                <div className="flex items-center gap-2">
                                                    <button
                                                        type="submit"
                                                        className="rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                                    >
                                                        Guardar
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setEditingTenantId(null)}
                                                        className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs text-slate-700"
                                                    >
                                                        Cancelar
                                                    </button>
                                                </div>
                                            </Form>
                                        ) : (
                                            <div className="flex flex-wrap items-center justify-between gap-3">
                                                <div>
                                                    <div className="text-sm font-semibold text-slate-900">
                                                        #{t.id} {t.name}
                                                    </div>
                                                    <div className="text-xs text-slate-500">
                                                        {t.email ?? '—'} · RFC: {t.rfc ?? '—'}
                                                    </div>
                                                    <div className="text-xs text-slate-500">
                                                        Titular:{' '}
                                                        <span className="font-medium text-slate-700">
                                                            {t.owner_name
                                                                ? `${t.owner_name} (${t.owner_email ?? '—'})`
                                                                : 'Sin titular asignado'}
                                                        </span>
                                                    </div>
                                                </div>
                                                <div className="flex flex-wrap items-center gap-2">
                                                    {activeGrantByTenant.has(t.id) && (
                                                        <button
                                                            type="button"
                                                            onClick={() =>
                                                                setEnterSupportGrant(activeGrantByTenant.get(t.id)!)
                                                            }
                                                            className="rounded-lg border border-amber-300 bg-amber-50 px-2.5 py-1 text-xs font-semibold text-amber-900 hover:bg-amber-100"
                                                        >
                                                            Soporte habilitado · vence en{' '}
                                                            {fmtRemaining(activeGrantByTenant.get(t.id)!.expires_at)} →
                                                            Entrar
                                                        </button>
                                                    )}
                                                    <StatusPill
                                                        label={t.is_active ? 'activo' : 'suspendido'}
                                                        variant={t.is_active ? 'emerald' : 'rose'}
                                                    />
                                                    {(() => {
                                                        const sub = subByTenant.get(t.id);
                                                        const pName = sub ? planById.get(sub.plan_id) : null;
                                                        const cycleTag =
                                                            sub?.ciclo === 'prueba_60'
                                                                ? ' · Prueba 60d'
                                                                : sub?.ciclo === 'cortesia'
                                                                  ? ' · Cortesía'
                                                                  : '';
                                                        return (
                                                            <StatusPill
                                                                label={
                                                                    pName
                                                                        ? `${pName}${cycleTag}${sub?.fecha_fin ? ` · ${sub.fecha_fin.slice(0, 10)}` : ''}`
                                                                        : 'Sin plan'
                                                                }
                                                                variant={
                                                                    !pName
                                                                        ? 'amber'
                                                                        : sub?.ciclo === 'prueba_60'
                                                                          ? 'emerald'
                                                                          : 'sky'
                                                                }
                                                            />
                                                        );
                                                    })()}
                                                    <button
                                                        type="button"
                                                        onClick={() => openAssignPlan(t)}
                                                        className="rounded-lg border border-teal-300 bg-teal-50 px-2.5 py-1 text-xs font-semibold text-teal-800 hover:bg-teal-100"
                                                    >
                                                        Plan
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setOwnershipTenant(t)}
                                                        className="rounded-lg border border-amber-300 bg-amber-50 px-2.5 py-1 text-xs font-medium text-amber-900 hover:bg-amber-100"
                                                    >
                                                        Titularidad
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setEditingTenantId(t.id)}
                                                        className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Editar
                                                    </button>
                                                    <Form
                                                        action={`/admin/tenants/${t.id}/reenviar-activacion`}
                                                        method="post"
                                                    >
                                                        <button
                                                            type="submit"
                                                            className="rounded-lg border border-sky-300 bg-sky-50 px-2.5 py-1 text-xs font-medium text-sky-800 hover:bg-sky-100"
                                                        >
                                                            Reenviar activación
                                                        </button>
                                                    </Form>
                                                    <Form action={`/admin/tenants/${t.id}/estado`} method="post">
                                                        <input
                                                            type="hidden"
                                                            name="is_active"
                                                            value={t.is_active ? 'false' : 'true'}
                                                        />
                                                        <button
                                                            type="submit"
                                                            className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            {t.is_active ? 'Inhabilitar' : 'Activar'}
                                                        </button>
                                                    </Form>
                                                    {!t.is_active && t.purgar_despues_de && (
                                                        new Date(t.purgar_despues_de).getTime() <= Date.now() ? (
                                                            <Form
                                                                action={`/admin/tenants/${t.id}/purgar`}
                                                                method="post"
                                                                className="flex items-center gap-1"
                                                            >
                                                                <input
                                                                    name="confirm_name"
                                                                    required
                                                                    placeholder={t.name}
                                                                    aria-label={`Confirmar borrado de ${t.name}`}
                                                                    className="w-32 rounded-lg border border-rose-300 px-2 py-1 text-xs"
                                                                />
                                                                <button
                                                                    type="submit"
                                                                    className="rounded-lg bg-rose-700 px-2.5 py-1 text-xs font-bold text-white hover:bg-rose-800"
                                                                >
                                                                    Borrar permanente
                                                                </button>
                                                            </Form>
                                                        ) : (
                                                            <span
                                                                title="Retención de 90 días antes del borrado definitivo"
                                                                className="rounded-lg border border-amber-200 bg-amber-50 px-2 py-1 text-xs font-medium text-amber-800"
                                                            >
                                                                Retención hasta{' '}
                                                                {new Date(t.purgar_despues_de).toLocaleDateString('es-MX')}
                                                            </span>
                                                        )
                                                    )}
                                                </div>
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin clínicas que coincidan con el filtro." />
                        )}
                    </SectionCard>
                )}

                {/* ==================== TAB 2: LICENCIAS Y MÓDULOS ==================== */}
                {activeTab === 'licencias' && (
                    <div className="grid gap-6 lg:grid-cols-2">
                        <SectionCard
                            title="Módulos habilitados por clínica (tenant_modules)"
                            subtitle="Control directo del middleware de licencias de Omnia Clinical"
                        >
                            <Form action="/admin/modulos/tenant" method="post" className="mb-4 grid gap-2 sm:grid-cols-2">
                                <select
                                    name="tenant_id"
                                    required
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="">Selecciona clínica...</option>
                                    {safeTenants.map((t) => (
                                        <option key={t.id} value={t.id}>
                                            #{t.id} {t.name}
                                        </option>
                                    ))}
                                </select>
                                <select
                                    name="module_key"
                                    required
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    {CORE_MODULE_KEYS.map((m) => (
                                        <option key={m.key} value={m.key}>
                                            {m.label} ({m.key})
                                        </option>
                                    ))}
                                </select>
                                <select
                                    name="enabled"
                                    defaultValue="true"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="true">Habilitado</option>
                                    <option value="false">Deshabilitado</option>
                                </select>
                                <input
                                    name="expires_at"
                                    type="date"
                                    defaultValue={nextYear}
                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <button
                                    type="submit"
                                    className="sm:col-span-2 rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                >
                                    Guardar módulo de clínica
                                </button>
                            </Form>

                            {safeTenantModules.length > 0 ? (
                                <div className="space-y-2 max-h-96 overflow-y-auto pr-1">
                                    {safeTenantModules.map((tm) => (
                                        <div
                                            key={tm.id}
                                            className="flex items-center justify-between gap-2 rounded-xl border border-slate-200 px-3 py-2 text-sm"
                                        >
                                            <div>
                                                <div className="font-medium text-slate-900">
                                                    {tenantById.get(tm.tenant_id) ?? `Clínica #${tm.tenant_id}`} ·{' '}
                                                    <span className="font-mono text-xs text-sky-700">
                                                        {tm.module_key}
                                                    </span>
                                                </div>
                                                <div className="text-xs text-slate-500">
                                                    Vence: {tm.expires_at ? tm.expires_at.slice(0, 10) : 'Sin vencimiento'}
                                                </div>
                                            </div>
                                            <div className="flex items-center gap-2">
                                                <StatusPill
                                                    label={tm.enabled ? 'activo' : 'inactivo'}
                                                    variant={tm.enabled ? 'emerald' : 'slate'}
                                                />
                                                <Form action="/admin/modulos/tenant" method="post">
                                                    <input type="hidden" name="tenant_id" value={tm.tenant_id} />
                                                    <input type="hidden" name="module_key" value={tm.module_key} />
                                                    <input
                                                        type="hidden"
                                                        name="enabled"
                                                        value={tm.enabled ? 'false' : 'true'}
                                                    />
                                                    <button
                                                        type="submit"
                                                        className="rounded-lg border border-slate-300 px-2 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        {tm.enabled ? 'Desactivar' : 'Activar'}
                                                    </button>
                                                </Form>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin módulos asignados en tenant_modules." />
                            )}
                        </SectionCard>

                        <SectionCard
                            title="Licencias formales (public.licencias)"
                            subtitle="Emisión y revocación con código UUID y límite de usuarios"
                        >
                            <Form action="/admin/licencias" method="post" className="mb-4 grid gap-2 sm:grid-cols-2">
                                <select
                                    name="tenant_id"
                                    required
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="">Selecciona clínica...</option>
                                    {safeTenants.map((t) => (
                                        <option key={t.id} value={t.id}>
                                            #{t.id} {t.name}
                                        </option>
                                    ))}
                                </select>
                                <select
                                    name="modulo_id"
                                    required
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    <option value="">Selecciona módulo...</option>
                                    {safeModulos.map((m) => (
                                        <option key={m.id} value={m.id}>
                                            {m.nombre} ({m.slug})
                                        </option>
                                    ))}
                                </select>
                                <input
                                    name="fecha_inicio"
                                    type="date"
                                    required
                                    defaultValue={today}
                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <input
                                    name="fecha_fin"
                                    type="date"
                                    required
                                    defaultValue={nextYear}
                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <input
                                    name="limite_usuarios"
                                    type="number"
                                    min={1}
                                    defaultValue={15}
                                    placeholder="Límite usuarios"
                                    className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                >
                                    + Emitir Licencia
                                </button>
                            </Form>

                            {safeLics.length > 0 ? (
                                <div className="space-y-2 max-h-96 overflow-y-auto pr-1">
                                    {safeLics.map((l) => (
                                        <div
                                            key={l.id}
                                            className="flex items-center justify-between gap-2 rounded-xl border border-slate-200 px-3 py-2 text-sm"
                                        >
                                            <div>
                                                <div className="font-medium text-slate-900">
                                                    {tenantById.get(l.tenant_id) ?? `Clínica #${l.tenant_id}`} ·{' '}
                                                    {moduloById.get(l.modulo_id) ?? `Módulo #${l.modulo_id}`}
                                                </div>
                                                <div className="font-mono text-xs text-slate-500">
                                                    {l.codigo_licencia.slice(0, 18)}… · {l.fecha_inicio ?? '—'} →{' '}
                                                    {l.fecha_fin ?? '—'}
                                                </div>
                                            </div>
                                            <div className="flex items-center gap-2">
                                                <StatusPill
                                                    label={l.is_active ? 'activa' : 'revocada'}
                                                    variant={l.is_active ? 'emerald' : 'rose'}
                                                />
                                                <Form action={`/admin/licencias/${l.id}/estado`} method="post">
                                                    <input
                                                        type="hidden"
                                                        name="is_active"
                                                        value={l.is_active ? 'false' : 'true'}
                                                    />
                                                    <button
                                                        type="submit"
                                                        className="rounded-lg border border-slate-300 px-2 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        {l.is_active ? 'Revocar' : 'Reactivar'}
                                                    </button>
                                                </Form>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin licencias formales emitidas todavía." />
                            )}
                        </SectionCard>
                    </div>
                )}

                {/* ==================== TAB 3: SUSCRIPCIONES ==================== */}
                {activeTab === 'suscripciones' && (
                    <SectionCard
                        title="Suscripciones Comerciales y Pagos"
                        subtitle="Vigencia, días de gracia (10 días), solo lectura automático, historial de pagos y exportación CSV"
                    >
                        {subscription_stats && (
                            <div className="mb-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                                <StatCard label="Ingreso mensual (MRR)" value={mxn(subscription_stats.mrr_mxn)} sub="Excluye solo lectura" />
                                <StatCard label="Al corriente" value={subscription_stats.active} tone="emerald" />
                                <StatCard label="Por vencer (≤5d)" value={subscription_stats.due_soon} tone="amber" />
                                <StatCard label="En gracia" value={subscription_stats.grace} tone="amber" />
                                <StatCard label="Solo lectura" value={subscription_stats.read_only} tone="rose" />
                            </div>
                        )}

                        <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                            <div className="flex flex-wrap gap-1.5">
                                {(
                                    [
                                        { key: 'all', label: 'Todas' },
                                        { key: 'attention', label: 'Requieren atención' },
                                        { key: 'active', label: 'Al corriente' },
                                        { key: 'grace', label: 'En gracia' },
                                        { key: 'read_only', label: 'Solo lectura' },
                                    ] as const
                                ).map((opt) => (
                                    <button
                                        key={opt.key}
                                        type="button"
                                        onClick={() => setSubFilter(opt.key)}
                                        className={`rounded-full px-3 py-1 text-xs font-semibold transition ${
                                            subFilter === opt.key
                                                ? 'bg-slate-900 text-white'
                                                : 'border border-slate-200 bg-white text-slate-600 hover:bg-slate-50'
                                        }`}
                                    >
                                        {opt.label}
                                    </button>
                                ))}
                            </div>
                            <a
                                href="/admin/suscripciones/export"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                            >
                                Exportar CSV
                            </a>
                        </div>

                        <Form action="/admin/suscripciones" method="post" className="mb-5 grid gap-2 sm:grid-cols-3 lg:grid-cols-6">
                            <select
                                name="tenant_id"
                                required
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                <option value="">Clínica...</option>
                                {safeTenants.map((t) => (
                                    <option key={t.id} value={t.id}>
                                        #{t.id} {t.name}
                                    </option>
                                ))}
                            </select>
                            <select
                                name="plan_id"
                                required
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                <option value="">Plan...</option>
                                {safePlanes.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.nombre} ({mxn(p.precio)})
                                    </option>
                                ))}
                            </select>
                            <select
                                name="ciclo"
                                defaultValue="mensual"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                <option value="mensual">Mensual</option>
                                <option value="anual">Anual</option>
                            </select>
                            <input
                                name="fecha_inicio"
                                type="date"
                                required
                                defaultValue={today}
                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                            <input
                                name="fecha_fin"
                                type="date"
                                required
                                defaultValue={nextYear}
                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                            <div className="flex gap-2">
                                <input
                                    name="precio_pactado"
                                    type="number"
                                    step="0.01"
                                    required
                                    placeholder="MXN"
                                    className="w-24 rounded-lg border border-slate-300 px-2.5 py-2 text-sm"
                                />
                                <button
                                    type="submit"
                                    className="flex-1 rounded-lg bg-clinical-600 px-3 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                >
                                    + Alta
                                </button>
                            </div>
                        </Form>

                        {filteredSubs.length > 0 ? (
                            <div className="space-y-2">
                                {filteredSubs.map((s) => (
                                    <div
                                        key={s.id}
                                        className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 p-3"
                                    >
                                        <div>
                                            <div className="text-sm font-semibold text-slate-900">
                                                #{s.id} · {tenantById.get(s.tenant_id) ?? `Clínica #${s.tenant_id}`} —{' '}
                                                {planById.get(s.plan_id) ?? `Plan #${s.plan_id}`}
                                            </div>
                                            <div className="text-xs text-slate-500">
                                                {mxn(s.precio_pactado)} ({s.ciclo}) · {s.fecha_inicio} →{' '}
                                                {s.fecha_fin ?? '—'}
                                                {s.grace_ends_on ? ` · gracia hasta ${s.grace_ends_on}` : ''}
                                            </div>
                                        </div>
                                        <div className="flex flex-wrap items-center gap-2">
                                            {accessBadge(s.access_status, s.days_left)}
                                            <StatusPill
                                                label={s.estado}
                                                variant={s.estado === 'activa' ? 'emerald' : 'rose'}
                                            />
                                            <button
                                                type="button"
                                                onClick={() => openPaymentModal(s)}
                                                className="rounded-lg bg-emerald-600 px-2.5 py-1 text-xs font-semibold text-white hover:bg-emerald-700"
                                            >
                                                Registrar pago
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => void openHistoryModal(s)}
                                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                            >
                                                Historial
                                            </button>
                                            <Form action={`/admin/suscripciones/${s.id}/renovar`} method="post">
                                                <input type="hidden" name="months" value="1" />
                                                <button
                                                    type="submit"
                                                    className="rounded-lg border border-sky-300 bg-sky-50 px-2.5 py-1 text-xs font-medium text-sky-800 hover:bg-sky-100"
                                                >
                                                    Renovar +1 mes
                                                </button>
                                            </Form>
                                            <Form action={`/admin/suscripciones/${s.id}/estado`} method="post">
                                                <input
                                                    type="hidden"
                                                    name="estado"
                                                    value={s.estado === 'activa' ? 'suspendida' : 'activa'}
                                                />
                                                <button
                                                    type="submit"
                                                    className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                >
                                                    {s.estado === 'activa' ? 'Suspender' : 'Reactivar'}
                                                </button>
                                            </Form>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin suscripciones comerciales registradas." />
                        )}
                    </SectionCard>
                )}

                {/* ==================== TAB 4: PLANES DINÁMICOS Y ADD-ONS ==================== */}
                {activeTab === 'planes' && (
                    <div className="space-y-6">
                        <div className="grid gap-6 lg:grid-cols-2">
                            <SectionCard
                                title="Constructor Dinámico de Plan"
                                subtitle="Crea paquetes SaaS o Corporativo On-Premise con topes y módulos a la medida"
                            >
                                <Form action="/admin/planes" method="post" className="space-y-3">
                                    <div className="grid gap-2 sm:grid-cols-3">
                                        <input
                                            name="nombre"
                                            required
                                            placeholder="Nombre del plan"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="slug"
                                            required
                                            placeholder="slug-plan"
                                            className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                        />
                                        <select
                                            name="deployment_mode"
                                            defaultValue="saas"
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="saas">Cloud SaaS</option>
                                            <option value="on_premise">Corporativo On-Premise</option>
                                        </select>
                                    </div>
                                    <input
                                        name="descripcion"
                                        placeholder="Descripción comercial del paquete"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <div className="grid gap-2 grid-cols-2 sm:grid-cols-4">
                                        <input
                                            name="precio"
                                            type="number"
                                            step="0.01"
                                            placeholder="Precio MXN"
                                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                                        />
                                        <input
                                            name="limite_usuarios"
                                            type="number"
                                            min={0}
                                            defaultValue={3}
                                            placeholder="Usuarios (0=∞)"
                                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                                        />
                                        <input
                                            name="limite_medicos"
                                            type="number"
                                            min={0}
                                            placeholder="Médicos (vacío=∞)"
                                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                                        />
                                        <input
                                            name="limite_consultorios"
                                            type="number"
                                            min={0}
                                            placeholder="Consultorios"
                                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                                        />
                                        <input
                                            name="limite_camas"
                                            type="number"
                                            min={0}
                                            placeholder="Camas Hosp."
                                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                                        />
                                        <input
                                            name="limite_camas_urgencias"
                                            type="number"
                                            min={0}
                                            placeholder="Camas Urg."
                                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                                        />
                                        <input
                                            name="limite_quirofanos"
                                            type="number"
                                            min={0}
                                            placeholder="Quirófanos"
                                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <p className="mb-1.5 text-xs font-semibold text-slate-600">
                                            Módulos incluidos ({planModuloIDs.length}):
                                        </p>
                                        <div className="flex flex-wrap gap-1.5">
                                            {safeModulos.map((m) => {
                                                const checked = planModuloIDs.includes(m.id);
                                                return (
                                                    <button
                                                        key={m.id}
                                                        type="button"
                                                        onClick={() =>
                                                            setPlanModuloIDs((prev) =>
                                                                checked
                                                                    ? prev.filter((id) => id !== m.id)
                                                                    : [...prev, m.id],
                                                            )
                                                        }
                                                        className={`rounded-md border px-2 py-1 text-xs font-medium ${
                                                            checked
                                                                ? 'border-sky-600 bg-sky-50 text-sky-900'
                                                                : 'border-slate-200 bg-white text-slate-600'
                                                        }`}
                                                    >
                                                        {m.nombre}
                                                    </button>
                                                );
                                            })}
                                        </div>
                                        <input type="hidden" name="modulo_ids" value={planModuloIDs.join(',')} />
                                    </div>
                                    <button
                                        type="submit"
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                    >
                                        + Crear Plan Dinámico
                                    </button>
                                </Form>
                            </SectionCard>

                            <SectionCard
                                title="Paquetes Add-on de Capacidad"
                                subtitle="Banderas rápidas: +1/3/5/10 usuarios o médicos · +3/6/10 camas · +1/3/5 quirófanos"
                            >
                                <Form action="/admin/addons" method="post" className="space-y-3">
                                    <div className="grid gap-2 sm:grid-cols-2">
                                        <select
                                            name="tenant_id"
                                            required
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="">Selecciona clínica...</option>
                                            {safeTenants.map((t) => (
                                                <option key={t.id} value={t.id}>
                                                    #{t.id} {t.name}
                                                </option>
                                            ))}
                                        </select>
                                        <select
                                            name="addon_type"
                                            value={addonType}
                                            onChange={(e) => {
                                                const next = e.target.value;
                                                setAddonType(next);
                                                setAddonQty(ADDON_PRESETS[next]?.packs[0] ?? 1);
                                            }}
                                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            {Object.entries(ADDON_PRESETS).map(([k, v]) => (
                                                <option key={k} value={k}>
                                                    {v.label}
                                                </option>
                                            ))}
                                        </select>
                                    </div>

                                    <div>
                                        <span className="block text-xs font-semibold text-slate-600 mb-1.5">
                                            Paquete rápido:
                                        </span>
                                        <div className="flex flex-wrap gap-2">
                                            {(ADDON_PRESETS[addonType]?.packs ?? [1, 3, 5, 10]).map((qty) => (
                                                <button
                                                    key={qty}
                                                    type="button"
                                                    onClick={() => setAddonQty(qty)}
                                                    className={`rounded-lg border px-3 py-1.5 font-mono text-xs font-semibold ${
                                                        addonQty === qty
                                                            ? 'border-slate-900 bg-slate-900 text-white'
                                                            : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-50'
                                                    }`}
                                                >
                                                    +{qty}
                                                </button>
                                            ))}
                                        </div>
                                        <input type="hidden" name="quantity" value={addonQty} />
                                    </div>

                                    <div className="grid gap-2 sm:grid-cols-2">
                                        <input
                                            name="precio"
                                            type="number"
                                            step="0.01"
                                            defaultValue={0}
                                            placeholder="Precio MXN / mes"
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <input
                                            name="expires_at"
                                            type="date"
                                            defaultValue={nextYear}
                                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>

                                    <button
                                        type="submit"
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                    >
                                        + Asignar Paquete Add-on (+{addonQty})
                                    </button>
                                </Form>

                                {safeAddons.length > 0 && (
                                    <div className="mt-4 space-y-2 border-t border-slate-100 pt-3 max-h-56 overflow-y-auto">
                                        {safeAddons.map((a) => (
                                            <div
                                                key={a.id}
                                                className="flex items-center justify-between gap-2 rounded-lg border border-slate-200 px-3 py-2 text-xs"
                                            >
                                                <div>
                                                    <span className="font-semibold text-slate-900">
                                                        {tenantById.get(a.tenant_id) ?? `Clínica #${a.tenant_id}`}
                                                    </span>{' '}
                                                    · <span className="font-mono font-bold text-sky-700">+{a.quantity}</span>{' '}
                                                    {ADDON_PRESETS[a.addon_type]?.label ?? a.addon_type}
                                                </div>
                                                <div className="flex items-center gap-2">
                                                    <StatusPill
                                                        label={a.is_active ? 'activo' : 'inactivo'}
                                                        variant={a.is_active ? 'emerald' : 'slate'}
                                                    />
                                                    <Form action={`/admin/addons/${a.id}/estado`} method="post">
                                                        <input
                                                            type="hidden"
                                                            name="is_active"
                                                            value={a.is_active ? 'false' : 'true'}
                                                        />
                                                        <button
                                                            type="submit"
                                                            className="rounded border border-slate-300 px-2 py-0.5 text-xs text-slate-700 hover:bg-slate-50"
                                                        >
                                                            {a.is_active ? 'Quitar' : 'Reactivar'}
                                                        </button>
                                                    </Form>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </SectionCard>
                        </div>

                        <SectionCard
                            title="Planes Comerciales Activos"
                            subtitle="Paquetes SaaS y Corporativo On-Premise con módulos y topes"
                        >
                            {safePlanes.length > 0 ? (
                                <div className="space-y-2.5">
                                    {safePlanes.map((p) => (
                                        <div
                                            key={p.id}
                                            className="flex flex-wrap items-start justify-between gap-3 rounded-xl border border-slate-200 p-3.5"
                                        >
                                            <div className="space-y-1.5">
                                                <div className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
                                                    <span>{p.nombre}</span>
                                                    <span className="font-mono text-xs text-slate-500">({p.slug})</span>
                                                    <span
                                                        className={`rounded-full px-2 py-0.5 text-xs font-semibold uppercase ${
                                                            p.deployment_mode === 'on_premise'
                                                                ? 'bg-indigo-100 text-indigo-800'
                                                                : 'bg-slate-100 text-slate-700'
                                                        }`}
                                                    >
                                                        {p.deployment_mode === 'on_premise' ? 'On-Premise' : 'SaaS'}
                                                    </span>
                                                </div>
                                                {p.descripcion && (
                                                    <p className="text-xs text-slate-600 max-w-2xl">{p.descripcion}</p>
                                                )}
                                                <div className="text-xs text-slate-500">
                                                    {p.precio > 0 ? `${mxn(p.precio)} / mes` : 'Precio personalizado'} ·{' '}
                                                    {p.limite_usuarios > 0 ? `${p.limite_usuarios} usuarios` : 'Usuarios a medida'} ·{' '}
                                                    {p.limite_medicos !== null ? `${p.limite_medicos} médicos` : 'Médicos ∞'} ·{' '}
                                                    {p.limite_consultorios !== null ? `${p.limite_consultorios} consultorios` : 'Consultorios ∞'} ·{' '}
                                                    Camas Hosp: {p.limite_camas !== null ? p.limite_camas : '∞'} ·{' '}
                                                    Camas Urg: {p.limite_camas_urgencias !== null ? p.limite_camas_urgencias : '∞'} ·{' '}
                                                    Quirófanos: {p.limite_quirofanos !== null ? p.limite_quirofanos : '∞'}
                                                </div>
                                                {(p.modulos?.length ?? 0) > 0 && (
                                                    <div className="flex flex-wrap gap-1 pt-1">
                                                        {p.modulos!.map((m) => (
                                                            <span
                                                                key={m}
                                                                className="rounded-md bg-sky-50 border border-sky-200 px-2 py-0.5 text-xs font-medium text-sky-800"
                                                            >
                                                                {m}
                                                            </span>
                                                        ))}
                                                    </div>
                                                )}
                                            </div>
                                            <div className="flex items-center gap-2">
                                                <StatusPill
                                                    label={p.is_active ? 'activo' : 'inactivo'}
                                                    variant={p.is_active ? 'emerald' : 'slate'}
                                                />
                                                <Form action={`/admin/planes/${p.id}/estado`} method="post">
                                                    <input
                                                        type="hidden"
                                                        name="is_active"
                                                        value={p.is_active ? 'false' : 'true'}
                                                    />
                                                    <button
                                                        type="submit"
                                                        className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        {p.is_active ? 'Desactivar' : 'Activar'}
                                                    </button>
                                                </Form>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin planes comerciales configurados." />
                            )}
                        </SectionCard>
                    </div>
                )}

                {/* ==================== TAB: INTEGRACIONES GLOBALES ==================== */}
                {activeTab === 'integraciones' && (
                    <AdminIntegrationsTab data={platform_integrations} />
                )}

                {/* ==================== TAB 5: RESPALDOS, CORREO Y SISTEMA ==================== */}
                {activeTab === 'sistema' && (
                    <div className="space-y-6">
                        <SectionCard
                            title="Servidor de Correo SMTP"
                            subtitle="Configura el servidor SMTP desde el cual salen los correos de verificación, activación de clínicas y recuperación de contraseña"
                        >
                            <div className="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-xs">
                                <div className="flex flex-wrap items-center gap-2">
                                    <span className="font-semibold text-slate-700">Estado SMTP:</span>
                                    {smtp_config?.last_verify_status === 'ok' ? (
                                        <span className="rounded-full bg-emerald-50 border border-emerald-200 px-2.5 py-0.5 font-semibold text-emerald-700">
                                            Conexión verificada
                                        </span>
                                    ) : smtp_config?.last_verify_status === 'error' ? (
                                        <span className="rounded-full bg-rose-50 border border-rose-200 px-2.5 py-0.5 font-semibold text-rose-700">
                                            Error de conexión
                                        </span>
                                    ) : (
                                        <span className="rounded-full bg-slate-200 px-2.5 py-0.5 font-medium text-slate-700">
                                            Sin verificar
                                        </span>
                                    )}
                                    {smtp_config?.last_verify_message && (
                                        <span className="text-slate-600">{smtp_config.last_verify_message}</span>
                                    )}
                                </div>
                                <Form
                                    action="/admin/mail/smtp/verify"
                                    method="post"
                                    options={{ preserveState: true, preserveScroll: true }}
                                >
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing || !smtp_config?.host}
                                            className="rounded-lg border border-sky-300 bg-sky-50 px-3 py-1.5 text-xs font-semibold text-sky-700 hover:bg-sky-100 disabled:opacity-50"
                                        >
                                            {processing ? 'Verificando...' : 'Verificar conexión'}
                                        </button>
                                    )}
                                </Form>
                            </div>

                            <Form
                                key={`smtp-${smtp_config?.host ?? ''}-${smtp_config?.port ?? 587}-${smtp_config?.username ?? ''}-${smtp_config?.from_address ?? ''}-${smtp_config?.is_active ? '1' : '0'}`}
                                action="/admin/mail/smtp"
                                method="post"
                                options={{ preserveState: true, preserveScroll: true }}
                                className="grid gap-3 sm:grid-cols-3"
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Servidor SMTP (Host)
                                            </label>
                                            <input
                                                name="host"
                                                defaultValue={smtp_config?.host ?? ''}
                                                required
                                                autoComplete="off"
                                                placeholder="smtp.hostinger.com"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            {errors.host && <p className="mt-1 text-xs text-rose-600">{errors.host}</p>}
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">Puerto</label>
                                            <input
                                                name="port"
                                                type="number"
                                                defaultValue={smtp_config?.port ?? 587}
                                                required
                                                min={1}
                                                max={65535}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            {errors.port && <p className="mt-1 text-xs text-rose-600">{errors.port}</p>}
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">Cifrado</label>
                                            <select
                                                name="encryption"
                                                defaultValue={smtp_config?.encryption ?? 'tls'}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            >
                                                <option value="tls">STARTTLS (Puerto 587)</option>
                                                <option value="ssl">SSL / TLS implícito (Puerto 465)</option>
                                                <option value="none">Sin cifrado (Puerto 25)</option>
                                            </select>
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Usuario SMTP
                                            </label>
                                            <input
                                                name="username"
                                                defaultValue={smtp_config?.username ?? ''}
                                                autoComplete="off"
                                                placeholder="notificaciones@hexalux.mx"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Contraseña SMTP {smtp_config?.has_password ? '(cifrada)' : ''}
                                            </label>
                                            <input
                                                name="password"
                                                type="password"
                                                autoComplete="new-password"
                                                placeholder={
                                                    smtp_config?.has_password
                                                        ? '•••••••• (dejar vacío para conservar)'
                                                        : 'Contraseña o App Password'
                                                }
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Correo remitente (From)
                                            </label>
                                            <input
                                                name="from_address"
                                                type="email"
                                                defaultValue={smtp_config?.from_address ?? ''}
                                                placeholder="notificaciones@hexalux.mx"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Nombre remitente
                                            </label>
                                            <input
                                                name="from_name"
                                                defaultValue={smtp_config?.from_name || 'Omnia Clinical'}
                                                placeholder="Omnia Clinical"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div className="flex items-end pb-2">
                                            <label className="flex items-center gap-2 text-xs font-medium text-slate-700 cursor-pointer">
                                                <input
                                                    type="checkbox"
                                                    name="is_active"
                                                    value="true"
                                                    defaultChecked={smtp_config?.is_active ?? true}
                                                    className="rounded border-slate-300"
                                                />
                                                Activar servidor SMTP
                                            </label>
                                        </div>
                                        <div className="flex items-end justify-end">
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="w-full sm:w-auto rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                            >
                                                {processing ? 'Guardando...' : 'Guardar configuración SMTP'}
                                            </button>
                                        </div>
                                    </>
                                )}
                            </Form>
                            <p className="mt-3 text-xs text-slate-500">
                                La contraseña se almacena cifrada (AES-256-GCM). Mientras esta configuración esté
                                marcada como activa, los correos de verificación, activación de clínicas y
                                recuperación salen por este servidor, aunque el{' '}
                                <code className="font-mono text-slate-700">.env</code> tenga{' '}
                                <code className="font-mono text-slate-700">MAIL_MAILER=resend</code> o{' '}
                                <code className="font-mono text-slate-700">ses</code>.
                            </p>
                        </SectionCard>

                        <div className="grid gap-6 lg:grid-cols-2">
                        <SectionCard
                            title="Diagnóstico y Correo de Prueba"
                            subtitle="Verifica configuración activa del servidor y envío SMTP/Resend"
                        >
                            {system_info && (
                                <div className="mb-4 grid grid-cols-2 gap-2 rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs">
                                    <div>
                                        <span className="text-slate-500">Versión:</span>{' '}
                                        <span className="font-mono font-semibold text-slate-900">
                                            {system_info.version}
                                        </span>
                                    </div>
                                    <div>
                                        <span className="text-slate-500">Entorno:</span>{' '}
                                        <span className="font-mono font-semibold text-slate-900">
                                            {system_info.app_env}
                                        </span>
                                    </div>
                                    <div>
                                        <span className="text-slate-500">PAC CFDI:</span>{' '}
                                        <span className="font-mono font-semibold text-slate-900">
                                            {system_info.pac_mode || 'no configurado'}
                                        </span>
                                    </div>
                                    <div>
                                        <span className="text-slate-500">Mailer:</span>{' '}
                                        <span className="font-mono font-semibold text-slate-900">
                                            {system_info.mail_mailer}
                                        </span>
                                    </div>
                                    <div className="col-span-2">
                                        <span className="text-slate-500">Los correos salen por:</span>{' '}
                                        <span className="font-semibold text-slate-900">
                                            {system_info.mail_effective || system_info.mail_mailer}
                                        </span>
                                    </div>
                                    <div>
                                        <span className="text-slate-500">Gotenberg PDF:</span>{' '}
                                        <span className="font-semibold text-slate-900">
                                            {system_info.gotenberg_configured ? 'Conectado' : 'Fallback HTML'}
                                        </span>
                                    </div>
                                    <div>
                                        <span className="text-slate-500">Healthcheck:</span>{' '}
                                        <a
                                            href="/api/readyz"
                                            target="_blank"
                                            rel="noreferrer"
                                            className="font-mono text-sky-700 underline"
                                        >
                                            /api/readyz
                                        </a>
                                    </div>
                                </div>
                            )}

                            <Form action="/admin/mail/test" method="post" className="flex flex-wrap gap-2">
                                <input
                                    name="email"
                                    type="email"
                                    required
                                    placeholder="tu-correo@hexalux.mx"
                                    className="flex-1 rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                >
                                    Enviar correo de prueba
                                </button>
                            </Form>

                            {mail_queue && <MailQueuePanel queue={mail_queue} />}
                        </SectionCard>

                        <SectionCard
                            title="Respaldos de Plataforma"
                            subtitle="Registro verificado SHA-256 en public.platform_backups"
                        >
                            {safeBackups.length > 0 ? (
                                <div className="space-y-2 max-h-80 overflow-y-auto pr-1">
                                    {safeBackups.map((b) => (
                                        <div
                                            key={b.id}
                                            className="flex items-center justify-between gap-2 rounded-xl border border-slate-200 p-3 text-sm"
                                        >
                                            <div>
                                                <div className="font-mono text-xs font-medium text-slate-900">
                                                    {b.filename}
                                                </div>
                                                <div className="text-xs text-slate-500">
                                                    {fmtMB(b.size_bytes)} ·{' '}
                                                    {b.sha256 ? `SHA256: ${b.sha256.slice(0, 12)}…` : 'Sin hash'}
                                                </div>
                                            </div>
                                            <StatusPill
                                                label={b.verify_ok ? 'SHA-256 OK' : b.status}
                                                variant={b.verify_ok ? 'emerald' : 'amber'}
                                            />
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin respaldos registrados en platform_backups." />
                            )}
                        </SectionCard>
                        </div>
                    </div>
                )}

                {/* ==================== TAB 6: AUDITORÍA GLOBAL ==================== */}
                {activeTab === 'auditoria' && (
                    <SectionCard
                        title="Auditoría Global de Plataforma"
                        subtitle="Últimos 60 eventos registrados en public.audit_logs"
                    >
                        <div className="mb-3">
                            <input
                                value={auditQuery}
                                onChange={(e) => setAuditQuery(e.target.value)}
                                placeholder="Filtrar por acción, recurso o ID de clínica..."
                                className="w-full max-w-sm rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                            />
                        </div>

                        {filteredAudits.length > 0 ? (
                            <div className="overflow-x-auto">
                                <table className="w-full text-left text-xs">
                                    <thead>
                                        <tr className="border-b border-slate-200 text-slate-500 uppercase">
                                            <th className="py-2 pr-3">Fecha UTC</th>
                                            <th className="py-2 pr-3">Acción</th>
                                            <th className="py-2 pr-3">Recurso</th>
                                            <th className="py-2 pr-3">Clínica</th>
                                            <th className="py-2">IP</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-slate-100">
                                        {filteredAudits.map((a) => (
                                            <tr key={a.id}>
                                                <td className="py-2 pr-3 font-mono text-slate-500 whitespace-nowrap">
                                                    {a.created_at.replace('T', ' ').slice(0, 19)}
                                                </td>
                                                <td className="py-2 pr-3 font-mono font-semibold text-slate-900">
                                                    {a.action}
                                                </td>
                                                <td className="py-2 pr-3 text-slate-600">
                                                    {a.resource ?? '—'}
                                                    {a.resource_id ? ` #${a.resource_id}` : ''}
                                                </td>
                                                <td className="py-2 pr-3 text-slate-600">
                                                    {a.tenant_id
                                                        ? tenantById.get(a.tenant_id) ?? `#${a.tenant_id}`
                                                        : 'Plataforma'}
                                                </td>
                                                <td className="py-2 font-mono text-slate-500">
                                                    {a.ip_address ?? '—'}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        ) : (
                            <EmptyState message="Sin registros de auditoría que coincidan." />
                        )}
                    </SectionCard>
                )}

                {/* ==================== TAB SOPORTE AUTORIZADO ==================== */}
                {activeTab === 'soporte' && (
                    <div className="space-y-6">
                        <SectionCard
                            title="Consola de Soporte Autorizado por Clientes"
                            subtitle="Solo puedes ingresar a clínicas que tengan un consentimiento temporal activo. Sin permiso vigente el acceso está bloqueado a nivel aplicación y RLS."
                        >
                            {activeGrants.length > 0 ? (
                                <div className="space-y-3">
                                    {activeGrants.map((g) => (
                                        <div
                                            key={g.id}
                                            className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50/50 p-4"
                                        >
                                            <div className="space-y-0.5">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="text-sm font-semibold text-slate-900">
                                                        {g.tenant_name || `Clínica #${g.tenant_id}`}
                                                    </span>
                                                    <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-semibold text-emerald-800">
                                                        Soporte habilitado · vence en {fmtRemaining(g.expires_at)}
                                                    </span>
                                                    <span className="rounded-full bg-white border border-slate-200 px-2.5 py-0.5 text-xs font-medium text-slate-700">
                                                        {g.mode === 'support_write'
                                                            ? 'Ver y corregir (escritura)'
                                                            : 'Solo lectura'}
                                                    </span>
                                                </div>
                                                <p className="text-xs text-slate-600">
                                                    Autorizado por {g.granted_by_name || 'Admin clínica'} · Expira:{' '}
                                                    {new Date(g.expires_at).toLocaleString('es-MX')}
                                                    {g.ticket_ref ? ` · Ticket: ${g.ticket_ref}` : ''}
                                                </p>
                                            </div>
                                            <button
                                                type="button"
                                                onClick={() => setEnterSupportGrant(g)}
                                                className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                                            >
                                                Entrar en modo soporte
                                            </button>
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Ninguna clínica tiene permiso de soporte activo en este momento." />
                            )}
                        </SectionCard>

                        {safeGrants.length > activeGrants.length && (
                            <SectionCard
                                title="Historial reciente de autorizaciones"
                                subtitle="Permisos expirados o revocados por las clínicas"
                            >
                                <div className="divide-y divide-slate-100 text-xs">
                                    {safeGrants
                                        .filter((g) => !activeGrantByTenant.has(g.tenant_id) || activeGrantByTenant.get(g.tenant_id)?.id !== g.id)
                                        .slice(0, 15)
                                        .map((g) => (
                                            <div key={g.id} className="flex flex-wrap items-center justify-between gap-2 py-2.5">
                                                <div>
                                                    <span className="font-semibold text-slate-800">
                                                        {g.tenant_name || `Clínica #${g.tenant_id}`}
                                                    </span>{' '}
                                                    · {g.mode === 'support_write' ? 'Ver y corregir' : 'Solo lectura'} ·{' '}
                                                    {g.duration_hours} h
                                                    {g.ticket_ref ? ` · ${g.ticket_ref}` : ''}
                                                </div>
                                                <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs text-slate-600">
                                                    {g.revoked_at ? 'Revocado' : 'Expirado'}
                                                </span>
                                            </div>
                                        ))}
                                </div>
                            </SectionCard>
                        )}
                    </div>
                )}
            </div>

            {/* Modal: Entrar en modo soporte (Motivo + MFA / Contraseña) */}
            {enterSupportGrant && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4">
                    <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl space-y-4">
                        <div className="flex items-start justify-between gap-2">
                            <div>
                                <h3 className="text-base font-semibold text-slate-900">
                                    Entrar en modo soporte · {enterSupportGrant.tenant_name}
                                </h3>
                                <p className="text-xs text-slate-500 mt-0.5">
                                    Nivel autorizado:{' '}
                                    <strong>
                                        {enterSupportGrant.mode === 'support_write'
                                            ? 'Ver y corregir (escritura controlada)'
                                            : 'Solo lectura'}
                                    </strong>{' '}
                                    · Vence en {fmtRemaining(enterSupportGrant.expires_at)}
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setEnterSupportGrant(null)}
                                className="text-slate-400 hover:text-slate-600 text-sm"
                            >
                                ✕
                            </button>
                        </div>

                        <Form
                            action={`/admin/soporte/${enterSupportGrant.tenant_id}/entrar`}
                            method="post"
                            className="space-y-3"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Motivo o número de ticket
                                        </label>
                                        <input
                                            name="reason"
                                            required
                                            minLength={4}
                                            defaultValue={enterSupportGrant.ticket_ref ?? ''}
                                            placeholder="Ej. Ticket #402 - Revisar configuración de agenda"
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        {errors.reason && <p className="mt-1 text-xs text-rose-600">{errors.reason}</p>}
                                    </div>

                                    {admin_has_mfa ? (
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Confirma tu identidad con tu código 2FA (6 dígitos)
                                            </label>
                                            <input
                                                name="totp_code"
                                                required
                                                inputMode="numeric"
                                                maxLength={8}
                                                autoComplete="one-time-code"
                                                placeholder="123456"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm tracking-widest"
                                            />
                                            {errors.totp_code && (
                                                <p className="mt-1 text-xs text-rose-600">{errors.totp_code}</p>
                                            )}
                                        </div>
                                    ) : (
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Confirma tu contraseña actual (recomendamos activar 2FA en /profile)
                                            </label>
                                            <input
                                                name="password"
                                                type="password"
                                                required
                                                autoComplete="current-password"
                                                placeholder="Tu contraseña de Super-Admin"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            {errors.password && (
                                                <p className="mt-1 text-xs text-rose-600">{errors.password}</p>
                                            )}
                                        </div>
                                    )}

                                    <p className="rounded-lg bg-amber-50 border border-amber-200 p-2.5 text-xs text-amber-900">
                                        Se enviará un correo automático al dueño de la clínica notificando tu ingreso.
                                        La sesión expira tras 90 min de inactividad o al instante si la clínica revoca
                                        el permiso.
                                    </p>

                                    <div className="flex justify-end gap-2 pt-1">
                                        <button
                                            type="button"
                                            onClick={() => setEnterSupportGrant(null)}
                                            className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-medium text-slate-700"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                        >
                                            {processing ? 'Entrando...' : 'Confirmar y entrar'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
            {assignPlanTenant && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4">
                    <div className="w-full max-w-xl rounded-2xl bg-white p-6 shadow-xl">
                        <div className="flex items-start justify-between gap-3">
                            <div>
                                <h3 className="text-base font-bold text-slate-900">
                                    Plan de {assignPlanTenant.name}
                                </h3>
                                <p className="mt-1 text-xs text-slate-500">
                                    Asigna o cambia el plan. Al guardar se actualiza la suscripción vigente y se
                                    sincronizan automáticamente todos los módulos.
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setAssignPlanTenant(null)}
                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-xs text-slate-600 hover:bg-slate-50"
                            >
                                Cerrar
                            </button>
                        </div>

                        <Form
                            action={`/admin/tenants/${assignPlanTenant.id}/plan`}
                            method="post"
                            className="mt-4 space-y-3"
                            onSuccess={() => setAssignPlanTenant(null)}
                        >
                            {({ processing }) => (
                                <>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-700">
                                                Plan
                                            </label>
                                            <select
                                                name="plan_id"
                                                value={assignPlanId}
                                                onChange={(e) => {
                                                    const nextId = Number(e.target.value);
                                                    setAssignPlanId(nextId);
                                                    const nextPlan = safePlanes.find((p) => p.id === nextId);
                                                    if (
                                                        nextPlan?.slug === 'corporativo-on-premise' &&
                                                        assignCiclo === 'prueba_60'
                                                    ) {
                                                        setAssignCiclo('mensual');
                                                        setAssignFechaFin(calcDefaultFechaFin('mensual'));
                                                        setAssignPrecio('');
                                                    }
                                                }}
                                                required
                                                className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                            >
                                                {safePlanes
                                                    .filter(
                                                        (p) =>
                                                            p.is_active &&
                                                            !isStandaloneLegacyPlan(p.slug),
                                                    )
                                                    .map((p) => (
                                                        <option key={p.id} value={p.id}>
                                                            {p.nombre}{' '}
                                                            {p.precio > 0
                                                                ? `($${p.precio.toLocaleString('es-MX')}/mes)`
                                                                : '($0 MXN)'}
                                                        </option>
                                                    ))}
                                            </select>
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-700">
                                                Ciclo de pago
                                            </label>
                                            <select
                                                name="ciclo"
                                                value={assignCiclo}
                                                onChange={(e) => {
                                                    const raw = e.target.value;
                                                    const next:
                                                        | 'mensual'
                                                        | 'anual'
                                                        | 'prueba_60'
                                                        | 'cortesia' =
                                                        raw === 'anual'
                                                            ? 'anual'
                                                            : raw === 'prueba_60'
                                                              ? 'prueba_60'
                                                              : raw === 'cortesia'
                                                                ? 'cortesia'
                                                                : 'mensual';
                                                    setAssignCiclo(next);
                                                    setAssignFechaFin(calcDefaultFechaFin(next));
                                                    if (next === 'prueba_60' || next === 'cortesia') {
                                                        setAssignPrecio('0');
                                                    } else if (assignPrecio === '0') {
                                                        setAssignPrecio('');
                                                    }
                                                }}
                                                className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                            >
                                                <option value="mensual">Pago mensual</option>
                                                <option value="anual">Pago anual (-20% contado)</option>
                                                {selectedAssignPlan?.slug !== 'corporativo-on-premise' && (
                                                    <option value="prueba_60">
                                                        Prueba gratuita (60 días · $0 MXN)
                                                    </option>
                                                )}
                                                <option value="cortesia">
                                                    Cortesía ($0 MXN hasta cambiar)
                                                </option>
                                            </select>
                                        </div>
                                    </div>

                                    {assignCiclo === 'prueba_60' && (
                                        <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs text-emerald-900">
                                            Durante <strong>60 días</strong> el costo es <strong>$0 MXN</strong>.
                                            Al finalizar, la clínica conserva su plan{' '}
                                            <strong>{selectedAssignPlan?.nombre}</strong> y sus módulos, y se cobra
                                            el valor normal del plan al pasar a pago mensual o anual.
                                        </div>
                                    )}
                                    {assignCiclo === 'cortesia' && (
                                        <div className="rounded-xl border border-sky-200 bg-sky-50 px-3 py-2 text-xs text-sky-900">
                                            En <strong>Cortesía</strong> el plan{' '}
                                            <strong>{selectedAssignPlan?.nombre}</strong> permanece en{' '}
                                            <strong>$0 MXN</strong> hasta que cambies el ciclo a mensual o anual.
                                        </div>
                                    )}

                                    <div className="grid gap-3 sm:grid-cols-3">
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-700">
                                                Precio pactado (MXN)
                                            </label>
                                            <input
                                                type="number"
                                                step="0.01"
                                                min="0"
                                                name="precio_pactado"
                                                value={
                                                    assignCiclo === 'prueba_60' ||
                                                    assignCiclo === 'cortesia'
                                                        ? '0'
                                                        : assignPrecio
                                                }
                                                disabled={
                                                    assignCiclo === 'prueba_60' ||
                                                    assignCiclo === 'cortesia'
                                                }
                                                onChange={(e) => setAssignPrecio(e.target.value)}
                                                required={
                                                    assignCiclo !== 'prueba_60' &&
                                                    assignCiclo !== 'cortesia' &&
                                                    selectedAssignPlan?.slug === 'corporativo-on-premise'
                                                }
                                                placeholder={
                                                    assignCiclo === 'prueba_60' ||
                                                    assignCiclo === 'cortesia'
                                                        ? '$0 MXN'
                                                        : selectedAssignPlan?.slug === 'corporativo-on-premise'
                                                          ? 'Obligatorio'
                                                          : 'Auto según plan'
                                                }
                                                className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm disabled:bg-slate-100 disabled:text-slate-500"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-700">
                                                Pagado hasta
                                            </label>
                                            <input
                                                type="date"
                                                name="fecha_fin"
                                                value={assignFechaFin}
                                                onChange={(e) => setAssignFechaFin(e.target.value)}
                                                required
                                                className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="mb-1 block text-xs font-semibold text-slate-700">
                                                Días de gracia
                                            </label>
                                            <input
                                                type="number"
                                                min="0"
                                                max="60"
                                                name="dias_gracia"
                                                value={assignDiasGracia}
                                                onChange={(e) => setAssignDiasGracia(Number(e.target.value))}
                                                className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>

                                    <input
                                        type="hidden"
                                        name="has_precio"
                                        value={assignPrecio.trim() !== '' ? 'true' : 'false'}
                                    />

                                    <div>
                                        <label className="mb-1 block text-xs font-semibold text-slate-700">
                                            Notas (opcional)
                                        </label>
                                        <textarea
                                            name="notas"
                                            rows={2}
                                            value={assignNotas}
                                            onChange={(e) => setAssignNotas(e.target.value)}
                                            placeholder="Ej. Prueba gratuita acordada, cortesía interna o transferencia externa"
                                            className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3">
                                        <div className="text-xs font-bold uppercase tracking-wide text-slate-600">
                                            Vista previa de módulos al guardar
                                        </div>
                                        <div className="mt-2 flex flex-wrap gap-1.5">
                                            {previewRuntimeModules.map((m) => (
                                                <span
                                                    key={m.key}
                                                    className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${
                                                        m.enabled
                                                            ? 'bg-emerald-100 text-emerald-800'
                                                            : 'bg-slate-200 text-slate-500 line-through'
                                                    }`}
                                                >
                                                    {m.enabled ? '✓ ' : '✕ '}
                                                    {m.label}
                                                </span>
                                            ))}
                                        </div>
                                    </div>

                                    <div className="flex justify-end gap-2 pt-2">
                                        <button
                                            type="button"
                                            onClick={() => setAssignPlanTenant(null)}
                                            className="rounded-xl border border-slate-300 px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing || assignPlanId <= 0}
                                            className="rounded-xl bg-teal-700 px-4 py-2 text-xs font-bold text-white hover:bg-teal-800 disabled:opacity-50"
                                        >
                                            {processing ? 'Guardando...' : 'Guardar plan y activar módulos'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
            {ownershipTenant && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4">
                    <div className="w-full max-w-lg rounded-2xl bg-white p-6 shadow-xl">
                        <div className="flex items-start justify-between gap-3">
                            <div>
                                <h3 className="text-base font-bold text-slate-900">
                                    Cambiar titularidad — {ownershipTenant.name}
                                </h3>
                                <p className="mt-0.5 text-xs text-slate-500">
                                    Titular actual:{' '}
                                    {ownershipTenant.owner_name
                                        ? `${ownershipTenant.owner_name} (${ownershipTenant.owner_email ?? '—'})`
                                        : 'Sin asignar'}
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setOwnershipTenant(null)}
                                className="rounded-lg px-2 py-1 text-xs text-slate-500 hover:bg-slate-100"
                            >
                                ✕
                            </button>
                        </div>

                        {(() => {
                            const candidates = safeCandidates.filter(
                                (u) => u.tenant_id === ownershipTenant.id && u.id !== ownershipTenant.owner_user_id,
                            );
                            if (candidates.length === 0) {
                                return (
                                    <div className="mt-4 space-y-3">
                                        <p className="rounded-lg border border-slate-200 bg-slate-50 p-3 text-xs text-slate-600">
                                            Esta clínica no tiene otros usuarios activos elegibles para recibir la titularidad.
                                        </p>
                                        <div className="flex justify-end">
                                            <button
                                                type="button"
                                                onClick={() => setOwnershipTenant(null)}
                                                className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-medium text-slate-700"
                                            >
                                                Cerrar
                                            </button>
                                        </div>
                                    </div>
                                );
                            }
                            return (
                                <Form
                                    action={`/admin/tenants/${ownershipTenant.id}/titularidad`}
                                    method="post"
                                    onSuccess={() => setOwnershipTenant(null)}
                                    className="mt-4 space-y-3"
                                >
                                    {({ processing }) => (
                                        <>
                                            <div>
                                                <label className="block text-xs font-medium text-slate-700">
                                                    Nuevo titular (pasará a Tenant Admin conservando su acceso clínico)
                                                </label>
                                                <select
                                                    name="to_user_id"
                                                    required
                                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                >
                                                    <option value="">Selecciona médico o usuario...</option>
                                                    {candidates.map((u) => (
                                                        <option key={u.id} value={u.id}>
                                                            {u.name} · {u.email} ({u.role})
                                                        </option>
                                                    ))}
                                                </select>
                                            </div>
                                            <div>
                                                <label className="block text-xs font-medium text-slate-700">
                                                    Rol para el titular anterior
                                                </label>
                                                <select
                                                    name="previous_owner_new_role"
                                                    defaultValue="medico"
                                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                >
                                                    <option value="medico">Médico (conserva agenda y expediente)</option>
                                                    <option value="admin">Administrador operativo</option>
                                                    <option value="tenant_admin">Co-administrador (Tenant Admin)</option>
                                                    <option value="recepcion">Recepción</option>
                                                    <option value="suspendido">Suspender cuenta anterior</option>
                                                </select>
                                            </div>
                                            <div>
                                                <label className="block text-xs font-medium text-slate-700">
                                                    Motivo del traspaso (mín. 10 caracteres)
                                                </label>
                                                <input
                                                    name="reason"
                                                    required
                                                    minLength={10}
                                                    placeholder="Ej. Solicitud formal del representante legal de la clínica"
                                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                />
                                            </div>
                                            <div>
                                                <label className="block text-xs font-medium text-slate-700">
                                                    Confirma tu contraseña de Super-Admin
                                                </label>
                                                <input
                                                    name="password"
                                                    type="password"
                                                    required
                                                    placeholder="Tu contraseña de Super-Admin"
                                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                />
                                            </div>
                                            <label className="flex items-center gap-2 text-xs text-slate-700">
                                                <input type="checkbox" name="update_tenant_email" value="true" />
                                                Actualizar el correo institucional de la clínica al del nuevo titular
                                            </label>
                                            <div className="flex justify-end gap-2 pt-2">
                                                <button
                                                    type="button"
                                                    onClick={() => setOwnershipTenant(null)}
                                                    className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-medium text-slate-700"
                                                >
                                                    Cancelar
                                                </button>
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded-lg bg-amber-600 px-4 py-2 text-xs font-semibold text-white hover:bg-amber-700 disabled:opacity-60"
                                                >
                                                    {processing ? 'Transfiriendo...' : 'Confirmar cambio de titularidad'}
                                                </button>
                                            </div>
                                        </>
                                    )}
                                </Form>
                            );
                        })()}
                    </div>
                </div>
            )}
            {/* Modal Registrar Pago */}
            {paySub && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4">
                    <div className="w-full max-w-md space-y-4 rounded-2xl bg-white p-6 shadow-2xl">
                        <div className="flex items-center justify-between">
                            <div>
                                <h3 className="text-sm font-bold text-slate-900">
                                    Registrar pago · {tenantById.get(paySub.tenant_id) ?? `Clínica #${paySub.tenant_id}`}
                                </h3>
                                <p className="text-xs text-slate-500">
                                    {planById.get(paySub.plan_id) ?? `Plan #${paySub.plan_id}`} · Vence:{' '}
                                    {paySub.fecha_fin ?? 'sin fecha'}
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setPaySub(null)}
                                className="text-xs text-slate-500 hover:text-slate-800"
                            >
                                ✕
                            </button>
                        </div>
                        <Form
                            action={`/admin/suscripciones/${paySub.id}/pagos`}
                            method="post"
                            onSuccess={() => setPaySub(null)}
                            className="space-y-3"
                        >
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="has_amount" value="true" />
                                    <div className="grid grid-cols-2 gap-3">
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">Meses</label>
                                            <input
                                                name="months"
                                                type="number"
                                                min={1}
                                                max={24}
                                                required
                                                value={payMonths}
                                                onChange={(e) => {
                                                    const m = Math.max(1, Math.min(24, Number(e.target.value) || 1));
                                                    setPayMonths(m);
                                                    const monthly =
                                                        paySub.ciclo === 'anual'
                                                            ? paySub.precio_pactado / 12
                                                            : paySub.precio_pactado;
                                                    if (monthly > 0) setPayAmount((monthly * m).toFixed(2));
                                                }}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Monto (MXN)
                                            </label>
                                            <input
                                                name="monto_mxn"
                                                type="number"
                                                step="0.01"
                                                min={0}
                                                required
                                                value={payAmount}
                                                onChange={(e) => setPayAmount(e.target.value)}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">Método</label>
                                        <select
                                            name="metodo"
                                            defaultValue="transferencia"
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="transferencia">Transferencia SPEI</option>
                                            <option value="mercadopago">Mercado Pago</option>
                                            <option value="tarjeta">Tarjeta</option>
                                            <option value="efectivo">Efectivo</option>
                                            <option value="otro">Otro</option>
                                        </select>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">Referencia</label>
                                        <input
                                            name="referencia"
                                            placeholder="Folio SPEI, recibo, ID MP..."
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">Notas</label>
                                        <textarea
                                            name="notas"
                                            rows={2}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div className="flex justify-end gap-2">
                                        <button
                                            type="button"
                                            onClick={() => setPaySub(null)}
                                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-emerald-600 px-4 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                                        >
                                            {processing ? 'Guardando...' : 'Guardar pago y extender vigencia'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}

            {/* Modal Historial de Pagos */}
            {historySub && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4">
                    <div className="w-full max-w-lg space-y-4 rounded-2xl bg-white p-6 shadow-2xl">
                        <div className="flex items-center justify-between">
                            <div>
                                <h3 className="text-sm font-bold text-slate-900">
                                    Historial de pagos ·{' '}
                                    {tenantById.get(historySub.tenant_id) ?? `Clínica #${historySub.tenant_id}`}
                                </h3>
                                <p className="text-xs text-slate-500">
                                    Suscripción #{historySub.id} · Vigente hasta {historySub.fecha_fin ?? '—'}
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setHistorySub(null)}
                                className="text-xs text-slate-500 hover:text-slate-800"
                            >
                                ✕
                            </button>
                        </div>
                        {historyLoading ? (
                            <p className="text-xs text-slate-500">Cargando pagos...</p>
                        ) : historyPayments.length === 0 ? (
                            <EmptyState message="Aún no hay pagos registrados para esta suscripción." />
                        ) : (
                            <div className="max-h-80 space-y-2 overflow-y-auto">
                                {historyPayments.map((p) => (
                                    <div key={p.id} className="rounded-xl border border-slate-200 p-3 text-xs">
                                        <div className="flex items-center justify-between font-semibold text-slate-900">
                                            <span>
                                                {mxn(p.monto_mxn)} · {p.meses} mes(es) ({p.metodo})
                                            </span>
                                            <span className="font-mono text-emerald-700">
                                                → {p.fecha_fin_despues}
                                            </span>
                                        </div>
                                        <div className="mt-1 text-slate-500">
                                            {p.referencia ? `Ref: ${p.referencia} · ` : ''}
                                            {new Date(p.created_at).toLocaleString('es-MX')}
                                        </div>
                                        {p.notas && <p className="mt-1 text-slate-600">{p.notas}</p>}
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>
                </div>
            )}
        </ClinicalLayout>
    );
}

function MailQueuePanel({ queue }: { queue: MailQueueStatus }) {
    const failures = queue.failures ?? [];
    const fmtDate = (iso?: string) => (iso ? new Date(iso).toLocaleString('es-MX') : '—');

    return (
        <div className="mt-4 rounded-xl border border-slate-200 p-3 text-xs">
            <div className="mb-2 flex items-center justify-between gap-2">
                <span className="text-sm font-semibold text-slate-900">Cola de correos</span>
                <span className="font-mono text-slate-500">
                    {queue.async ? `conexión ${queue.connection}` : 'envío inmediato (sin cola)'}
                </span>
            </div>

            {queue.error && <p className="mb-2 text-rose-700">{queue.error}</p>}

            {queue.async && (
                <div className="mb-2 grid grid-cols-3 gap-2 text-center">
                    <div className="rounded-lg bg-slate-50 p-2">
                        <div className="text-lg font-semibold text-slate-900">{queue.pending}</div>
                        <div className="text-slate-500">En espera</div>
                    </div>
                    <div className="rounded-lg bg-slate-50 p-2">
                        <div className="text-lg font-semibold text-slate-900">{queue.reserved}</div>
                        <div className="text-slate-500">Enviándose</div>
                    </div>
                    <div className="rounded-lg bg-slate-50 p-2">
                        <div className="text-lg font-semibold text-slate-900">{queue.failed_count}</div>
                        <div className="text-slate-500">Fallidos</div>
                    </div>
                </div>
            )}

            {queue.worker_stalled && (
                <p className="mb-2 rounded-lg bg-amber-50 p-2 text-amber-800">
                    Hay correos esperando desde {fmtDate(queue.oldest_pending)} y nadie los está enviando. Revisa que
                    el servicio <code className="font-mono">omnia-clinical-queue</code> esté corriendo en el
                    servidor.
                </p>
            )}

            {failures.length > 0 && (
                <div className="space-y-1">
                    {failures.map((f) => (
                        <div key={f.id} className="rounded-lg border border-rose-200 bg-rose-50 p-2">
                            <div className="flex justify-between gap-2 font-semibold text-rose-800">
                                <span>{f.job || 'Correo'}</span>
                                <span className="font-normal">{fmtDate(f.failed_at)}</span>
                            </div>
                            <div className="text-rose-700">{f.error}</div>
                        </div>
                    ))}
                    <Form action="/admin/mail/cola/reintentar" method="post">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="mt-1 rounded-lg border border-rose-300 px-3 py-1.5 font-semibold text-rose-700 hover:bg-rose-100 disabled:opacity-50"
                            >
                                {processing ? 'Reintentando...' : 'Reintentar correos fallidos'}
                            </button>
                        )}
                    </Form>
                </div>
            )}

            {queue.async && !queue.error && failures.length === 0 && !queue.worker_stalled && (
                <p className="text-slate-500">Sin correos atorados ni fallidos.</p>
            )}
        </div>
    );
}
