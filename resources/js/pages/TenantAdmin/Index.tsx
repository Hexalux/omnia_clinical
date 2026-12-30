import { Form, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import MedicalDirectoryConsentCard, { type DirectoryProfileData } from '../../components/MedicalDirectoryConsentCard';
import OwnershipTransferCard, { type OwnershipTransferItem } from '../../components/OwnershipTransferCard';
import SupportAccessCard, { type SupportGrant, type SupportSessionItem } from '../../components/SupportAccessCard';
import WhatsAppOptInCard, { type WhatsAppConsentItem, type WhatsAppLogItem } from '../../components/WhatsAppOptInCard';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import { permissionLabel, ROLE_PERMISSION_PRESETS } from '../../lib/permissions';
import type { SharedProps } from '../../types/app';

type TenantUserItem = {
    id: number;
    tenant_id: number;
    sucursal_id: number | null;
    name: string;
    email: string;
    role: string;
    mfa_enabled: boolean;
    is_active: boolean;
    password_change_required: boolean;
    created_at: string | null;
    permissions: string[];
};

type TenantAddon = {
    id: number;
    addon_type: string;
    quantity: number;
    precio: number;
    is_active: boolean;
    expires_at: string | null;
};

type TenantCapacity = {
    plan_name: string;
    deployment_mode: string;
    users_used: number;
    users_limit: number;
    medicos_used: number;
    medicos_limit: number;
    sedes_used?: number;
    sedes_limit?: number;
    consultorios_used: number;
    consultorios_limit: number;
    camas_hosp_used: number;
    camas_hosp_limit: number;
    camas_urg_used: number;
    camas_urg_limit: number;
    quirofanos_used: number;
    quirofanos_limit: number;
};

type TenantSucursal = {
    id: number;
    tenant_id: number;
    nombre: string;
    tipo_sede?: 'clinica' | 'cedis' | 'farmacia' | 'laboratorio' | string;
    direccion: string | null;
    telefono: string | null;
    clues: string | null;
    responsable_sanitario: string | null;
    cedula_responsable: string | null;
    is_active: boolean;
};

const TIPO_SEDE_LABELS: Record<string, { label: string; cls: string }> = {
    clinica: { label: 'Clínica / Consultorio', cls: 'bg-sky-50 text-sky-700 border-sky-200' },
    cedis: { label: 'CEDIS / Almacén', cls: 'bg-amber-50 text-amber-800 border-amber-200' },
    farmacia: { label: 'Farmacia', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' },
    laboratorio: { label: 'Laboratorio', cls: 'bg-violet-50 text-violet-700 border-violet-200' },
};

type TenantConsultorio = {
    id: number;
    tenant_id: number;
    sucursal_id: number | null;
    nombre: string;
    codigo: string | null;
    especialidad: string | null;
    activo: boolean;
};

type SpecialtyCatalogItem = {
    key: string;
    label: string;
    norma_ref: string;
};

type TenantModule = {
    id: number;
    tenant_id: number;
    module_key: string;
    enabled: boolean;
    expires_at: string | null;
};

type TenantLicencia = {
    id: number;
    codigo_licencia: string;
    tenant_id: number;
    modulo_id: number;
    fecha_inicio: string | null;
    fecha_fin: string | null;
    limite_usuarios: number | null;
    is_active: boolean;
};

type ModuloCatalog = {
    id: number;
    nombre: string;
    slug: string;
};

type Props = {
    users?: TenantUserItem[] | null;
    sucursales?: TenantSucursal[] | null;
    consultorios?: TenantConsultorio[] | null;
    specialty_catalog?: SpecialtyCatalogItem[] | null;
    modules?: TenantModule[] | null;
    licencias?: TenantLicencia[] | null;
    addons?: TenantAddon[] | null;
    modulos_catalog?: ModuloCatalog[] | null;
    capacity?: TenantCapacity;
    available_permissions?: string[] | null;
    owner_user_id?: number | null;
    is_current_owner?: boolean;
    ownership_transfers?: OwnershipTransferItem[] | null;
    whatsapp_qr_link?: string;
    whatsapp_configured?: boolean;
    whatsapp_consents?: WhatsAppConsentItem[] | null;
    whatsapp_logs?: WhatsAppLogItem[] | null;
    directory_eligible?: boolean;
    directory_plan_name?: string;
    directory_profile?: DirectoryProfileData | null;
    directory_legal_text?: string;
    support_grant?: SupportGrant | null;
    support_sessions?: SupportSessionItem[] | null;
};

type TabKey = 'usuarios' | 'sucursales' | 'licencias';

const ROLE_OPTIONS = [
    { value: 'tenant_admin', label: 'Administrador de Clínica' },
    { value: 'medico', label: 'Médico' },
    { value: 'enfermeria', label: 'Enfermería' },
    { value: 'recepcion', label: 'Recepción' },
    { value: 'farmacia', label: 'Farmacia / Almacén' },
    { value: 'caja', label: 'Caja / Facturación' },
    { value: 'laboratorio', label: 'Laboratorio' },
];

export default function TenantAdminIndex({
    users = [],
    sucursales = [],
    consultorios = [],
    specialty_catalog = [],
    modules = [],
    licencias = [],
    addons = [],
    modulos_catalog = [],
    capacity,
    available_permissions = [],
    owner_user_id = null,
    is_current_owner = false,
    ownership_transfers = [],
    whatsapp_qr_link = '',
    whatsapp_configured = false,
    whatsapp_consents = [],
    whatsapp_logs = [],
    directory_eligible = false,
    directory_plan_name = '',
    directory_profile = null,
    directory_legal_text = '',
    support_grant,
    support_sessions = [],
}: Props) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast =
        (typeof flash?.toast === 'string' && flash.toast) ||
        (typeof page.props.status === 'string' && page.props.status) ||
        null;

    const safeUsers = users ?? [];
    const safeSucursales = sucursales ?? [];
    const safeConsultorios = consultorios ?? [];
    const safeSpecialties = specialty_catalog ?? [];
    const safeModules = modules ?? [];
    const safeLics = licencias ?? [];
    const safeAddons = addons ?? [];
    const safeCatalog = modulos_catalog ?? [];
    const fmtCap = (used: number, limit?: number) =>
        limit === undefined || limit < 0 ? `${used} / ∞` : `${used} / ${limit}`;
    const safeAllPerms = available_permissions ?? [];

    const [activeTab, setActiveTab] = useState<TabKey>('usuarios');
    const [newUserPerms, setNewUserPerms] = useState<string[]>(['agenda.read', 'expediente.read']);
    const [editingUserId, setEditingUserId] = useState<number | null>(null);
    const [editPerms, setEditPerms] = useState<string[]>([]);
    const [editingSucursalId, setEditingSucursalId] = useState<number | null>(null);

    const sucursalById = useMemo(
        () => new Map(safeSucursales.map((s) => [s.id, s.nombre])),
        [safeSucursales],
    );
    const specialtyByKey = useMemo(
        () => new Map(safeSpecialties.map((sp) => [sp.key, sp])),
        [safeSpecialties],
    );
    const moduloById = useMemo(
        () => new Map(safeCatalog.map((m) => [m.id, m.nombre])),
        [safeCatalog],
    );

    const toggleInList = (list: string[], perm: string) =>
        list.includes(perm) ? list.filter((p) => p !== perm) : [...list, perm];

    const activeSucursales = safeSucursales.filter((s) => s.is_active).length;
    const activeModules = safeModules.filter((m) => m.enabled).length;

    return (
        <ClinicalLayout title="Administración de la Clínica">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard
                        label="Asientos de Usuario"
                        value={fmtCap(capacity?.users_used ?? safeUsers.filter((u) => u.is_active).length, capacity?.users_limit)}
                        sub={capacity ? `${capacity.plan_name} (${capacity.deployment_mode})` : 'Usuarios activos'}
                        tone={
                            capacity && capacity.users_limit >= 0 && capacity.users_used >= capacity.users_limit
                                ? 'amber'
                                : 'clinical'
                        }
                    />
                    <StatCard
                        label="Sedes / Consultorios"
                        value={`${fmtCap(capacity?.sedes_used ?? activeSucursales, capacity?.sedes_limit)} · ${fmtCap(capacity?.consultorios_used ?? safeConsultorios.filter((c) => c.activo).length, capacity?.consultorios_limit)}`}
                        sub="Ubicaciones físicas · Salas de consulta"
                        tone="emerald"
                    />
                    <StatCard
                        label="Camas Hosp. / Urgencias"
                        value={`${fmtCap(capacity?.camas_hosp_used ?? 0, capacity?.camas_hosp_limit)} · ${fmtCap(capacity?.camas_urg_used ?? 0, capacity?.camas_urg_limit)}`}
                        sub={`Quirófanos límite: ${capacity && capacity.quirofanos_limit >= 0 ? capacity.quirofanos_limit : '∞'}`}
                    />
                    <StatCard
                        label="Módulos y Add-ons"
                        value={activeModules}
                        sub={`${safeAddons.filter((a) => a.is_active).length} paquetes add-on activos`}
                    />
                </section>

                <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-3">
                    {(
                        [
                            { key: 'usuarios', label: 'Usuarios y Permisos', count: safeUsers.length },
                            { key: 'sucursales', label: 'Sucursales, Salas y CLUES', count: safeSucursales.length + safeConsultorios.length },
                            { key: 'licencias', label: 'Mi Plan y Licencias', count: activeModules },
                        ] as { key: TabKey; label: string; count: number }[]
                    ).map((tab) => {
                        const isActive = activeTab === tab.key;
                        return (
                            <button
                                key={tab.key}
                                type="button"
                                onClick={() => setActiveTab(tab.key)}
                                className={`inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-semibold transition ${
                                    isActive
                                        ? 'bg-slate-900 text-white shadow-xs'
                                        : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                                }`}
                            >
                                <span>{tab.label}</span>
                                <span
                                    className={`rounded-full px-1.5 py-0.5 text-[10px] ${
                                        isActive ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'
                                    }`}
                                >
                                    {tab.count}
                                </span>
                            </button>
                        );
                    })}
                </div>

                {/* ==================== TAB 1: USUARIOS Y PERMISOS ==================== */}
                {activeTab === 'usuarios' && (
                    <div className="space-y-6">
                        <SectionCard
                            title="Alta de usuario en la clínica"
                            subtitle="Se creará con cambio obligatorio de contraseña temporal al primer ingreso"
                        >
                            <Form
                                action="/administracion/usuarios"
                                method="post"
                                className="space-y-4"
                            >
                                {({ processing }) => (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                                            <input
                                                name="name"
                                                required
                                                placeholder="Nombre completo"
                                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            <input
                                                name="email"
                                                type="email"
                                                required
                                                autoComplete="off"
                                                placeholder="medico@clinica.mx"
                                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            <input
                                                name="password"
                                                type="password"
                                                required
                                                minLength={8}
                                                autoComplete="new-password"
                                                placeholder="Contraseña temporal (8+)"
                                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            <select
                                                name="role"
                                                defaultValue="medico"
                                                onChange={(e) => {
                                                    const preset = ROLE_PERMISSION_PRESETS[e.target.value];
                                                    if (preset) setNewUserPerms(preset);
                                                }}
                                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            >
                                                {ROLE_OPTIONS.map((r) => (
                                                    <option key={r.value} value={r.value}>
                                                        {r.label}
                                                    </option>
                                                ))}
                                            </select>
                                            <select
                                                name="sucursal_id"
                                                defaultValue=""
                                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            >
                                                <option value="">Todas / Matriz</option>
                                                {safeSucursales.map((s) => (
                                                    <option key={s.id} value={s.id}>
                                                        {s.nombre}
                                                    </option>
                                                ))}
                                            </select>
                                        </div>

                                        <div>
                                            <p className="mb-1.5 text-xs font-semibold text-slate-600">
                                                Permisos iniciales ({newUserPerms.length} seleccionados):
                                            </p>
                                            <div className="flex flex-wrap gap-1.5">
                                                {safeAllPerms.map((p) => {
                                                    const checked = newUserPerms.includes(p);
                                                    return (
                                                        <button
                                                            key={p}
                                                            type="button"
                                                            title={p}
                                                            onClick={() =>
                                                                setNewUserPerms((prev) => toggleInList(prev, p))
                                                            }
                                                            className={`rounded-md border px-2.5 py-1 text-xs transition ${
                                                                checked
                                                                    ? 'border-sky-600 bg-sky-50 font-semibold text-sky-900'
                                                                    : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'
                                                            }`}
                                                        >
                                                            {permissionLabel(p)}
                                                        </button>
                                                    );
                                                })}
                                            </div>
                                            <input type="hidden" name="permissions" value={newUserPerms.join(',')} />
                                        </div>

                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                        >
                                            {processing ? 'Creando...' : '+ Crear usuario'}
                                        </button>
                                    </>
                                )}
                            </Form>
                        </SectionCard>

                        <SectionCard
                            title="Equipo registrado en la clínica"
                            subtitle="Edita rol, sucursal asignada y permisos granulares"
                        >
                            {safeUsers.length > 0 ? (
                                <div className="space-y-3">
                                    {safeUsers.map((u) => {
                                        const isEditing = editingUserId === u.id;
                                        return (
                                            <div key={u.id} className="rounded-xl border border-slate-200 p-4">
                                                <div className="flex flex-wrap items-center justify-between gap-2">
                                                    <div>
                                                        <div className="text-sm font-semibold text-slate-900">
                                                            {u.name}{' '}
                                                            <span className="font-normal text-slate-500">
                                                                ({u.email})
                                                            </span>
                                                        </div>
                                                        <div className="mt-0.5 text-xs text-slate-500">
                                                            Rol: <strong className="text-slate-700">{u.role}</strong> ·
                                                            Sucursal:{' '}
                                                            {u.sucursal_id
                                                                ? sucursalById.get(u.sucursal_id) ?? `#${u.sucursal_id}`
                                                                : 'General'}{' '}
                                                            · 2FA: {u.mfa_enabled ? 'Activo' : 'Pendiente'}
                                                        </div>
                                                    </div>
                                                    <div className="flex flex-wrap items-center gap-2">
                                                        <StatusPill
                                                            label={u.is_active ? 'Asiento activo' : 'Suspendido'}
                                                            variant={u.is_active ? 'emerald' : 'rose'}
                                                        />
                                                        {u.password_change_required && (
                                                            <StatusPill label="Clave temporal" variant="amber" />
                                                        )}
                                                        <Form
                                                            action={`/administracion/usuarios/${u.id}/estado`}
                                                            method="post"
                                                        >
                                                            <input
                                                                type="hidden"
                                                                name="is_active"
                                                                value={u.is_active ? 'false' : 'true'}
                                                            />
                                                            <button
                                                                type="submit"
                                                                className={`rounded-lg border px-2.5 py-1 text-xs font-medium ${
                                                                    u.is_active
                                                                        ? 'border-red-200 text-red-700 hover:bg-red-50'
                                                                        : 'border-emerald-300 bg-emerald-50 text-emerald-800 hover:bg-emerald-100'
                                                                }`}
                                                            >
                                                                {u.is_active ? 'Liberar asiento' : 'Reactivar acceso'}
                                                            </button>
                                                        </Form>
                                                        <button
                                                            type="button"
                                                            onClick={() => {
                                                                if (isEditing) {
                                                                    setEditingUserId(null);
                                                                } else {
                                                                    setEditingUserId(u.id);
                                                                    setEditPerms(u.permissions ?? []);
                                                                }
                                                            }}
                                                            className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            {isEditing ? 'Cerrar' : 'Editar accesos'}
                                                        </button>
                                                    </div>
                                                </div>

                                                {!isEditing && (u.permissions?.length ?? 0) > 0 && (
                                                    <div className="mt-2 flex flex-wrap gap-1">
                                                        {u.permissions.map((p) => (
                                                            <span
                                                                key={p}
                                                                title={p}
                                                                className="rounded bg-slate-100 px-2 py-0.5 text-[11px] text-slate-700"
                                                            >
                                                                {permissionLabel(p)}
                                                            </span>
                                                        ))}
                                                    </div>
                                                )}

                                                {isEditing && (
                                                    <Form
                                                        action={`/administracion/usuarios/${u.id}/permisos`}
                                                        method="post"
                                                        onSuccess={() => setEditingUserId(null)}
                                                        className="mt-3 space-y-3 border-t border-slate-100 pt-3"
                                                    >
                                                        <div className="grid gap-2 sm:grid-cols-2">
                                                            <select
                                                                name="role"
                                                                defaultValue={u.role}
                                                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                                                            >
                                                                {ROLE_OPTIONS.map((r) => (
                                                                    <option key={r.value} value={r.value}>
                                                                        {r.label}
                                                                    </option>
                                                                ))}
                                                            </select>
                                                            <select
                                                                name="sucursal_id"
                                                                defaultValue={u.sucursal_id ?? ''}
                                                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                                                            >
                                                                <option value="">Todas / Matriz</option>
                                                                {safeSucursales.map((s) => (
                                                                    <option key={s.id} value={s.id}>
                                                                        {s.nombre}
                                                                    </option>
                                                                ))}
                                                            </select>
                                                        </div>
                                                        <div className="flex flex-wrap gap-1.5">
                                                            {safeAllPerms.map((p) => {
                                                                const checked = editPerms.includes(p);
                                                                return (
                                                                    <button
                                                                        key={p}
                                                                        type="button"
                                                                        title={p}
                                                                        onClick={() =>
                                                                            setEditPerms((prev) =>
                                                                                toggleInList(prev, p),
                                                                            )
                                                                        }
                                                                        className={`rounded-md border px-2.5 py-1 text-xs ${
                                                                            checked
                                                                                ? 'border-sky-600 bg-sky-50 font-semibold text-sky-900'
                                                                                : 'border-slate-200 bg-white text-slate-600'
                                                                        }`}
                                                                    >
                                                                        {permissionLabel(p)}
                                                                    </button>
                                                                );
                                                            })}
                                                        </div>
                                                        <input
                                                            type="hidden"
                                                            name="permissions"
                                                            value={editPerms.join(',')}
                                                        />
                                                        <button
                                                            type="submit"
                                                            className="rounded-lg bg-clinical-600 px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                                        >
                                                            Guardar cambios
                                                        </button>
                                                    </Form>
                                                )}
                                            </div>
                                        );
                                    })}
                                </div>
                            ) : (
                                <EmptyState message="Sin usuarios adicionales registrados." />
                            )}
                        </SectionCard>
                    </div>
                )}

                {/* ==================== TAB 2: SUCURSALES Y CONSULTORIOS ==================== */}
                {activeTab === 'sucursales' && (
                    <div className="space-y-6">
                    <SectionCard
                        title="Sedes y Sucursales (Clínicas, CEDIS, Farmacias)"
                        subtitle="Las sedes asistenciales (Clínica) llevan CLUES y Responsable Sanitario para NOM-024; los CEDIS / Almacenes no requieren CLUES ni consultorios."
                    >
                        <Form action="/administracion/sucursales" method="post" className="mb-5 grid gap-2 sm:grid-cols-3">
                            <input
                                name="nombre"
                                required
                                placeholder="Nombre sede (ej. Matriz Norte o CEDIS Central)"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                            <select
                                name="tipo_sede"
                                defaultValue="clinica"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                <option value="clinica">Clínica / Consultorio / Hospital</option>
                                <option value="cedis">CEDIS / Almacén y Distribución</option>
                                <option value="farmacia">Farmacia / Punto de venta</option>
                                <option value="laboratorio">Laboratorio / Imagen</option>
                            </select>
                            <input
                                name="direccion"
                                placeholder="Dirección completa"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                            <input
                                name="telefono"
                                placeholder="Teléfono"
                                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                            <input
                                name="clues"
                                placeholder="Clave CLUES (solo clínica / opcional)"
                                className="rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm uppercase"
                            />
                            <div className="flex gap-2">
                                <input
                                    name="responsable_sanitario"
                                    placeholder="Responsable sanitario"
                                    className="min-w-0 flex-1 rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <input
                                    name="cedula_responsable"
                                    placeholder="Cédula"
                                    className="w-24 rounded-lg border border-slate-300 px-2.5 py-2 font-mono text-sm"
                                />
                            </div>
                            <div className="sm:col-span-3">
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700"
                                >
                                    + Registrar sede / sucursal
                                </button>
                            </div>
                        </Form>

                        {safeSucursales.length > 0 ? (
                            <div className="space-y-2.5">
                                {safeSucursales.map((s) => (
                                    <div key={s.id} className="rounded-xl border border-slate-200 p-3.5">
                                        {editingSucursalId === s.id ? (
                                            <Form
                                                action={`/administracion/sucursales/${s.id}`}
                                                method="post"
                                                onSuccess={() => setEditingSucursalId(null)}
                                                className="grid gap-2 sm:grid-cols-3"
                                            >
                                                <input
                                                    name="nombre"
                                                    required
                                                    defaultValue={s.nombre}
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                                />
                                                <select
                                                    name="tipo_sede"
                                                    defaultValue={s.tipo_sede || 'clinica'}
                                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
                                                >
                                                    <option value="clinica">Clínica / Consultorio / Hospital</option>
                                                    <option value="cedis">CEDIS / Almacén y Distribución</option>
                                                    <option value="farmacia">Farmacia / Punto de venta</option>
                                                    <option value="laboratorio">Laboratorio / Imagen</option>
                                                </select>
                                                <input
                                                    name="direccion"
                                                    defaultValue={s.direccion ?? ''}
                                                    placeholder="Dirección"
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                                />
                                                <input
                                                    name="telefono"
                                                    defaultValue={s.telefono ?? ''}
                                                    placeholder="Teléfono"
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                                />
                                                <input
                                                    name="clues"
                                                    defaultValue={s.clues ?? ''}
                                                    placeholder="CLUES"
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 font-mono text-sm uppercase"
                                                />
                                                <input
                                                    name="responsable_sanitario"
                                                    defaultValue={s.responsable_sanitario ?? ''}
                                                    placeholder="Responsable sanitario"
                                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                                                />
                                                <div className="flex gap-2">
                                                    <input
                                                        name="cedula_responsable"
                                                        defaultValue={s.cedula_responsable ?? ''}
                                                        placeholder="Cédula"
                                                        className="w-28 rounded-lg border border-slate-300 px-2.5 py-1.5 font-mono text-sm"
                                                    />
                                                    <button
                                                        type="submit"
                                                        className="rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white"
                                                    >
                                                        Guardar
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setEditingSucursalId(null)}
                                                        className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                                                    >
                                                        Cancelar
                                                    </button>
                                                </div>
                                            </Form>
                                        ) : (
                                            <div className="flex flex-wrap items-center justify-between gap-2">
                                                <div>
                                                    <div className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
                                                        <span>{s.nombre}</span>
                                                        {(() => {
                                                            const meta =
                                                                TIPO_SEDE_LABELS[s.tipo_sede || 'clinica'] ??
                                                                TIPO_SEDE_LABELS.clinica;
                                                            return (
                                                                <span
                                                                    className={`rounded-full border px-2 py-0.5 text-[11px] font-medium ${meta.cls}`}
                                                                >
                                                                    {meta.label}
                                                                </span>
                                                            );
                                                        })()}
                                                        {s.clues && (
                                                            <span className="font-mono text-xs text-sky-700">
                                                                CLUES: {s.clues}
                                                            </span>
                                                        )}
                                                    </div>
                                                    <div className="text-xs text-slate-500">
                                                        {s.direccion ?? 'Sin dirección'} · Tel: {s.telefono ?? '—'}
                                                        {s.responsable_sanitario
                                                            ? ` · Resp.: ${s.responsable_sanitario} (${s.cedula_responsable ?? 's/céd'})`
                                                            : ''}
                                                    </div>
                                                </div>
                                                <div className="flex items-center gap-2">
                                                    <StatusPill
                                                        label={s.is_active ? 'activa' : 'inactiva'}
                                                        variant={s.is_active ? 'emerald' : 'slate'}
                                                    />
                                                    <button
                                                        type="button"
                                                        onClick={() => setEditingSucursalId(s.id)}
                                                        className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Editar
                                                    </button>
                                                    <Form
                                                        action={`/administracion/sucursales/${s.id}/estado`}
                                                        method="post"
                                                    >
                                                        <input
                                                            type="hidden"
                                                            name="is_active"
                                                            value={s.is_active ? 'false' : 'true'}
                                                        />
                                                        <button
                                                            type="submit"
                                                            className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            {s.is_active ? 'Desactivar' : 'Activar'}
                                                        </button>
                                                    </Form>
                                                </div>
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin sucursales registradas todavía." />
                        )}
                    </SectionCard>

                    <SectionCard
                        title="Consultorios / Salas y Especialidad NOM vinculada"
                        subtitle="Al asignar una especialidad NOM a una sala, el expediente clínico preseleccionará automáticamente su plantilla estructurada para los pacientes atendidos ahí."
                    >
                        <Form
                            action="/administracion/consultorios"
                            method="post"
                            className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-5"
                        >
                            {({ processing }) => (
                                <>
                                    <input
                                        name="nombre"
                                        required
                                        placeholder="Nombre de sala (ej. Consultorio 1 · Nutrición)"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm lg:col-span-2"
                                    />
                                    <input
                                        name="codigo"
                                        required
                                        placeholder="Código (ej. C-101)"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-sm uppercase"
                                    />
                                    <select
                                        name="especialidad"
                                        required
                                        defaultValue={safeSpecialties[0]?.key ?? 'nutricion'}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        {safeSpecialties.map((sp) => (
                                            <option key={sp.key} value={sp.key}>
                                                {sp.label} ({sp.norma_ref})
                                            </option>
                                        ))}
                                    </select>
                                    <select
                                        name="sucursal_id"
                                        defaultValue=""
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="">Sede asistencial (opcional)</option>
                                        {safeSucursales
                                            .filter((s) => s.is_active && (s.tipo_sede || 'clinica') !== 'cedis')
                                            .map((s) => (
                                                <option key={s.id} value={s.id}>
                                                    {s.nombre}
                                                </option>
                                            ))}
                                    </select>
                                    <div className="sm:col-span-2 lg:col-span-5">
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                        >
                                            Crear consultorio / sala con plantilla NOM
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>

                        {safeConsultorios.length > 0 ? (
                            <div className="space-y-2.5">
                                {safeConsultorios.map((c) => {
                                    const spec = c.especialidad ? specialtyByKey.get(c.especialidad) : undefined;
                                    const sedeName = c.sucursal_id ? sucursalById.get(c.sucursal_id) : null;
                                    return (
                                        <div
                                            key={c.id}
                                            className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3.5"
                                        >
                                            <div>
                                                <div className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
                                                    <span>{c.nombre}</span>
                                                    {c.codigo && (
                                                        <span className="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[11px] text-slate-700">
                                                            {c.codigo}
                                                        </span>
                                                    )}
                                                </div>
                                                <div className="mt-0.5 text-xs text-slate-500">
                                                    {spec
                                                        ? `Plantilla vinculada: ${spec.label} (${spec.norma_ref})`
                                                        : c.especialidad
                                                          ? `Especialidad: ${c.especialidad}`
                                                          : 'Sin especialidad NOM vinculada'}
                                                    {sedeName ? ` · Sede: ${sedeName}` : ''}
                                                </div>
                                            </div>
                                            <div className="flex items-center gap-2">
                                                {spec && (
                                                    <span className="rounded-full bg-sky-50 px-2.5 py-0.5 text-[11px] font-semibold text-sky-700">
                                                        {spec.norma_ref}
                                                    </span>
                                                )}
                                                <StatusPill
                                                    label={c.activo ? 'activo' : 'inactivo'}
                                                    variant={c.activo ? 'emerald' : 'slate'}
                                                />
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        ) : (
                            <EmptyState message="Sin consultorios o salas registrados todavía. Crea uno arriba para vincular una especialidad NOM." />
                        )}
                    </SectionCard>
                    </div>
                )}

                {/* ==================== TAB 3: MI PLAN Y LICENCIAS ==================== */}
                {activeTab === 'licencias' && (
                    <div className="space-y-6">
                        {capacity && (
                            <SectionCard
                                title={`Cupos efectivos del plan: ${capacity.plan_name}`}
                                subtitle={`Modalidad ${capacity.deployment_mode === 'on_premise' ? 'Corporativo On-Premise' : 'Cloud SaaS'} · Incluye plan base + paquetes add-on activos`}
                            >
                                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                    {[
                                        { label: 'Usuarios (asientos)', used: capacity.users_used, limit: capacity.users_limit },
                                        { label: 'Médicos', used: capacity.medicos_used, limit: capacity.medicos_limit },
                                        { label: 'Consultorios / Sedes', used: capacity.consultorios_used, limit: capacity.consultorios_limit },
                                        { label: 'Camas Hospitalización', used: capacity.camas_hosp_used, limit: capacity.camas_hosp_limit },
                                        { label: 'Camas Urgencias', used: capacity.camas_urg_used, limit: capacity.camas_urg_limit },
                                        { label: 'Quirófanos activos', used: capacity.quirofanos_used, limit: capacity.quirofanos_limit },
                                    ].map((item) => {
                                        const atCap = item.limit >= 0 && item.used >= item.limit;
                                        return (
                                            <div
                                                key={item.label}
                                                className={`rounded-xl border p-3.5 ${
                                                    atCap ? 'border-amber-300 bg-amber-50/70' : 'border-slate-200 bg-slate-50/60'
                                                }`}
                                            >
                                                <div className="text-xs font-medium text-slate-600">{item.label}</div>
                                                <div className="mt-1 flex items-baseline justify-between">
                                                    <span className="font-mono text-lg font-bold text-slate-900">
                                                        {fmtCap(item.used, item.limit)}
                                                    </span>
                                                    <StatusPill
                                                        label={item.limit < 0 ? 'Ilimitado' : atCap ? 'Tope alcanzado' : 'Disponible'}
                                                        variant={item.limit < 0 ? 'emerald' : atCap ? 'amber' : 'emerald'}
                                                    />
                                                </div>
                                            </div>
                                        );
                                    })}
                                </div>
                            </SectionCard>
                        )}
                        <div className="grid gap-6 lg:grid-cols-2">
                        <SectionCard
                            title="Módulos habilitados en esta clínica"
                            subtitle="Estado en tiempo real de tus módulos contratados"
                        >
                            {safeModules.length > 0 ? (
                                <div className="space-y-2">
                                    {safeModules.map((m) => (
                                        <div
                                            key={m.id}
                                            className="flex items-center justify-between rounded-xl border border-slate-200 px-3.5 py-2.5 text-sm"
                                        >
                                            <div>
                                                <div className="font-mono font-semibold text-slate-900">
                                                    {m.module_key}
                                                </div>
                                                <div className="text-xs text-slate-500">
                                                    Vigencia:{' '}
                                                    {m.expires_at ? m.expires_at.slice(0, 10) : 'Sin vencimiento'}
                                                </div>
                                            </div>
                                            <StatusPill
                                                label={m.enabled ? 'habilitado' : 'inactivo'}
                                                variant={m.enabled ? 'emerald' : 'slate'}
                                            />
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin módulos asignados todavía. Contacta al Super-Admin." />
                            )}
                        </SectionCard>

                        <SectionCard
                            title="Historial de licencias"
                            subtitle="Códigos UUID emitidos por la plataforma"
                        >
                            {safeLics.length > 0 ? (
                                <div className="space-y-2">
                                    {safeLics.map((l) => (
                                        <div
                                            key={l.id}
                                            className="flex items-center justify-between rounded-xl border border-slate-200 px-3.5 py-2.5 text-sm"
                                        >
                                            <div>
                                                <div className="font-medium text-slate-900">
                                                    {moduloById.get(l.modulo_id) ?? `Módulo #${l.modulo_id}`}
                                                </div>
                                                <div className="font-mono text-[11px] text-slate-500">
                                                    {l.codigo_licencia.slice(0, 20)}… · {l.fecha_inicio ?? '—'} →{' '}
                                                    {l.fecha_fin ?? '—'}
                                                </div>
                                            </div>
                                            <StatusPill
                                                label={l.is_active ? 'vigente' : 'inactiva'}
                                                variant={l.is_active ? 'emerald' : 'rose'}
                                            />
                                        </div>
                                    ))}
                                </div>
                            ) : (
                                <EmptyState message="Sin licencias registradas." />
                            )}
                        </SectionCard>
                    </div>
                    <OwnershipTransferCard
                        ownerUserId={owner_user_id}
                        isCurrentOwner={is_current_owner}
                        users={safeUsers}
                        transfers={ownership_transfers}
                    />
                    <WhatsAppOptInCard
                        qrLink={whatsapp_qr_link}
                        configured={whatsapp_configured}
                        consents={whatsapp_consents}
                        logs={whatsapp_logs}
                    />
                    <MedicalDirectoryConsentCard
                        eligible={directory_eligible}
                        planName={directory_plan_name}
                        profile={directory_profile}
                        legalText={directory_legal_text}
                    />
                    <SupportAccessCard
                        grant={support_grant}
                        sessions={support_sessions}
                        baseAction="/administracion/soporte"
                    />
                    </div>
                )}
            </div>
        </ClinicalLayout>
    );
}
