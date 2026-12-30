import { Form, Head, Link, usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import TenantAdminTour from '../components/TenantAdminTour';
import type { SharedProps } from '../types/app';

type NavItem = {
    label: string;
    href?: string;
    badge?: string;
    tourId?: string;
    requiresLicense?: string;
    requiresPermission?: string;
    requiresSuperAdmin?: boolean;
};

type NavGroup = {
    id: string;
    label: string;
    defaultOpen?: boolean;
    items: NavItem[];
};

const NAV_GROUPS: NavGroup[] = [
    {
        id: 'principal',
        label: 'Principal',
        defaultOpen: true,
        items: [
            { label: 'Panel Clínico', href: '/dashboard', tourId: 'nav-dashboard' },
            { label: 'Indicadores (KPIs)', href: '/indicadores', tourId: 'nav-indicators' },
            { label: 'Mensajes WhatsApp', href: '/mensajes', requiresLicense: 'integracion' },
        ],
    },
    {
        id: 'clinica',
        label: 'Atención Clínica',
        defaultOpen: true,
        items: [
            {
                label: 'Consultas del Día',
                href: '/consultas',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
            { label: 'Agenda y Citas', href: '/agenda', requiresLicense: 'agenda', requiresPermission: 'agenda.read' },
            {
                label: 'Expediente Clínico',
                href: '/expediente',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
            { label: 'Consentimientos NOM-004', href: '/consentimientos' },
            {
                label: 'Firma Electrónica',
                href: '/expediente/firma-avanzada',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
            {
                label: 'Laboratorio e Imagen',
                href: '/laboratorio',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
            {
                label: 'Hospital y Urgencias',
                href: '/hospital',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
            {
                label: 'Quirófanos',
                href: '/quirofanos',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
        ],
    },
    {
        id: 'farmacia',
        label: 'Farmacia e Inventario',
        defaultOpen: false,
        items: [
            {
                label: 'Farmacia y POS',
                href: '/farmacia',
                requiresLicense: 'farmacia',
                requiresPermission: 'farmacia.read',
            },
            {
                label: 'Inventario FEFO y Kárdex',
                href: '/inventario/existencias',
                requiresLicense: 'farmacia',
                requiresPermission: 'farmacia.read',
            },
            {
                label: 'Activos, Equipos y Ropería',
                href: '/inventario/activos',
                requiresLicense: 'farmacia',
                requiresPermission: 'farmacia.read',
            },
            {
                label: 'Recetas Electrónicas',
                href: '/recetas',
                requiresLicense: 'farmacia',
                requiresPermission: 'farmacia.read',
            },
            {
                label: 'Compras y Almacén',
                href: '/compras',
                requiresLicense: 'farmacia',
                requiresPermission: 'farmacia.read',
            },
        ],
    },
    {
        id: 'finanzas',
        label: 'Administración y Finanzas',
        defaultOpen: false,
        items: [
            {
                label: 'Finanzas y Caja',
                href: '/finanzas',
                requiresLicense: 'facturacion',
                requiresPermission: 'finanzas.read',
            },
            {
                label: 'Facturación CFDI 4.0',
                href: '/facturacion',
                requiresLicense: 'facturacion',
                requiresPermission: 'facturacion.read',
            },
            {
                label: 'RRHH y Nómina',
                href: '/rrhh',
                requiresLicense: 'facturacion',
                requiresPermission: 'finanzas.read',
            },
            {
                label: 'Reloj Checador',
                href: '/checador',
                requiresLicense: 'facturacion',
                requiresPermission: 'finanzas.read',
            },
            { label: 'Catálogos', href: '/catalogos', requiresLicense: 'agenda', requiresPermission: 'agenda.read' },
        ],
    },
    {
        id: 'integraciones',
        label: 'Integraciones',
        defaultOpen: true,
        items: [
            {
                label: 'Configurar WhatsApp',
                href: '/configuracion/whatsapp',
                tourId: 'nav-whatsapp',
                requiresLicense: 'integracion',
                requiresPermission: 'seguridad.manage',
            },
            {
                label: 'Motor de IA',
                href: '/configuracion/ia',
                tourId: 'nav-ai',
                requiresLicense: 'integracion',
                requiresPermission: 'seguridad.manage',
            },
            {
                label: 'Mercado Pago / Point',
                href: '/configuracion/mercadopago',
                tourId: 'nav-mercadopago',
                requiresLicense: 'integracion',
                requiresPermission: 'seguridad.manage',
            },
            {
                label: 'Agente de Impresión',
                href: '/configuracion/impresion',
                requiresLicense: 'integracion',
                requiresPermission: 'seguridad.manage',
            },
        ],
    },
    {
        id: 'configuracion',
        label: 'Configuración y Seguridad',
        defaultOpen: true,
        items: [
            {
                label: 'Administración de Clínica',
                href: '/administracion',
                tourId: 'nav-administracion',
                requiresPermission: 'seguridad.manage',
            },
            {
                label: 'Certificación NOM-024',
                href: '/certificacion',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
            {
                label: 'Seguridad y 2FA',
                href: '/seguridad',
                tourId: 'nav-seguridad',
                requiresLicense: 'seguridad',
                requiresPermission: 'seguridad.manage',
            },
            { label: 'Mi Perfil', href: '/profile' },
        ],
    },
    {
        id: 'plataforma',
        label: 'Plataforma',
        defaultOpen: true,
        items: [{ label: 'Super-Admin', href: '/admin', badge: 'Plataforma', requiresSuperAdmin: true }],
    },
];

const PLATFORM_GROUPS: NavGroup[] = [
    {
        id: 'plataforma-core',
        label: 'Plataforma SaaS',
        defaultOpen: true,
        items: [
            { label: 'Panel Super-Admin', href: '/admin', badge: 'Admin', requiresSuperAdmin: true },
            { label: 'Indicadores SaaS', href: '/admin/indicadores', requiresSuperAdmin: true },
        ],
    },
    {
        id: 'plataforma-cuenta',
        label: 'Cuenta',
        defaultOpen: true,
        items: [{ label: 'Mi Perfil', href: '/profile' }],
    },
];

type ClinicalLayoutProps = {
    title: string;
    children: ReactNode;
};

export default function ClinicalLayout({ title, children }: ClinicalLayoutProps) {
    const page = usePage<SharedProps>();
    const { props } = page;
    const [sidebarOpen, setSidebarOpen] = useState(false);
    const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(() => {
        if (typeof window === 'undefined') return false;
        try {
            return window.localStorage.getItem('omnia_sidebar_collapsed') === '1';
        } catch {
            return false;
        }
    });
    const toggleSidebarCollapsed = () => {
        setSidebarCollapsed((prev) => {
            const next = !prev;
            try {
                window.localStorage.setItem('omnia_sidebar_collapsed', next ? '1' : '0');
            } catch {
                // ignore storage errors
            }
            return next;
        });
    };
    const [darkMode, setDarkMode] = useState<boolean>(() => {
        if (typeof document === 'undefined') return false;
        return document.documentElement.classList.contains('dark');
    });
    const toggleDarkMode = () => {
        setDarkMode((prev) => {
            const next = !prev;
            document.documentElement.classList.toggle('dark', next);
            try {
                window.localStorage.setItem('omnia_theme', next ? 'dark' : 'light');
            } catch {
                // ignore storage errors
            }
            return next;
        });
    };
    const [tourLaunchCount, setTourLaunchCount] = useState(0);
    const [openGroups, setOpenGroups] = useState<Record<string, boolean>>(() => {
        const init: Record<string, boolean> = {};
        for (const group of NAV_GROUPS) {
            const hasActive = group.items.some((item) => item.href && page.url.startsWith(item.href));
            init[group.id] = Boolean(group.defaultOpen || hasActive);
        }
        return init;
    });
    const toggleGroup = (id: string) =>
        setOpenGroups((prev) => ({ ...prev, [id]: !prev[id] }));

    const user = props.auth?.user ?? null;
    const roleLower = (user?.role ?? '').toLowerCase();
    const isSuperAdmin = roleLower === 'superadmin' || roleLower === 'super_admin';
    const isTenantAdmin = roleLower === 'tenant_admin' || roleLower === 'admin';
    const isInPlatformMode = isSuperAdmin && (page.url === '/admin' || page.url.startsWith('/admin/') || page.url.startsWith('/admin?'));
    const tenant = props.tenant ?? null;
    const licenses = props.licenses ?? [];
    const permissions = props.permissions ?? [];
    const activeGroups = isInPlatformMode
        ? PLATFORM_GROUPS
        : NAV_GROUPS.filter((g) => g.id !== 'plataforma');

    const canSeeItem = (item: NavItem) => {
        const role = (user?.role ?? '').toLowerCase();
        const isSuper = role === 'superadmin' || role === 'super_admin';
        const isClinicAdmin = isSuper || role === 'tenant_admin' || role === 'admin';
        if (item.requiresSuperAdmin && !isSuper) {
            return false;
        }
        if (item.href === '/administracion') {
            return isClinicAdmin || permissions.includes('seguridad.manage');
        }
        if (item.requiresLicense && !licenses.includes(item.requiresLicense)) {
            return false;
        }
        if (item.requiresPermission && !isSuper && !permissions.includes(item.requiresPermission)) {
            return false;
        }
        return true;
    };

    const supportSession = props.support_session ?? null;

    return (
        <div className="omnia-app min-h-dvh overflow-x-hidden bg-slate-50 text-slate-900 transition-colors duration-200">
            <Head title={title} />

            {/* Fixed Global Support Mode Banner */}
            {supportSession && (
                <div className="sticky top-0 z-50 border-b border-amber-300 bg-amber-500 text-slate-950 shadow-sm">
                    <div className="mx-auto flex max-w-[1600px] flex-wrap items-center justify-between gap-2 px-4 py-2 text-xs font-semibold">
                        <div className="flex flex-wrap items-center gap-2">
                            <span className="rounded bg-slate-950 px-2 py-0.5 text-[11px] font-bold uppercase tracking-wide text-amber-400">
                                Modo soporte
                            </span>
                            <span>
                                en <strong>{supportSession.tenant_name}</strong> ·{' '}
                                {supportSession.mode === 'support_write'
                                    ? 'Lectura y corrección'
                                    : 'Solo lectura'}{' '}
                                · vence en {supportSession.remaining_min} min
                            </span>
                            <span className="hidden sm:inline text-slate-900/80 font-normal">
                                · Motivo: {supportSession.reason}
                            </span>
                        </div>
                        <Form action="/soporte/salir" method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-slate-950 px-3 py-1 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                                >
                                    {processing ? 'Saliendo...' : 'Salir de soporte'}
                                </button>
                            )}
                        </Form>
                    </div>
                </div>
            )}

            {/* Mobile header */}
            <div className="sticky top-0 z-30 flex items-center justify-between border-b border-slate-200 bg-white px-4 pb-3 pt-[max(0.75rem,env(safe-area-inset-top))] lg:hidden">
                <div className="flex items-center gap-2.5">
                    <img
                        src="/images/omnia-mark.svg"
                        alt="Omnia Clinical"
                        className="size-8 rounded-lg shadow-xs shrink-0"
                    />
                    <span className="font-semibold tracking-tight">{props.name}</span>
                </div>
                <div className="flex items-center gap-2">
                    <button
                        type="button"
                        onClick={toggleDarkMode}
                        title={darkMode ? 'Cambiar a modo día' : 'Cambiar a modo noche'}
                        aria-label={darkMode ? 'Cambiar a modo día' : 'Cambiar a modo noche'}
                        className="rounded-md border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        {darkMode ? '☀️' : '🌙'}
                    </button>
                    {isTenantAdmin && (
                        <button
                            type="button"
                            onClick={() => setTourLaunchCount((count) => count + 1)}
                            className="rounded-md border border-clinical-200 bg-clinical-50 px-2.5 py-1.5 text-xs font-semibold text-clinical-700 hover:bg-clinical-100"
                        >
                            Tour
                        </button>
                    )}
                    <button
                        type="button"
                        onClick={() => setSidebarOpen((open) => !open)}
                        className="rounded-md border border-slate-200 px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50"
                    >
                        {sidebarOpen ? 'Cerrar' : 'Menú'}
                    </button>
                </div>
            </div>

            <div className="relative mx-auto flex min-h-dvh max-w-[1600px]">
                {/* Mobile drawer backdrop */}
                {sidebarOpen && (
                    <div
                        className="fixed inset-0 z-30 bg-slate-950/40 backdrop-blur-[1px] lg:hidden"
                        onClick={() => setSidebarOpen(false)}
                        aria-hidden="true"
                    />
                )}

                {/* Sidebar */}
                <aside
                    className={`${
                        sidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'
                    } ${
                        sidebarCollapsed ? 'lg:w-[72px]' : 'lg:w-64 xl:w-72'
                    } fixed inset-y-0 left-0 z-40 flex w-72 max-w-[85vw] shrink-0 flex-col border-r border-slate-200 bg-white shadow-xl transition-[transform,width] duration-200 lg:static lg:z-auto lg:shadow-none`}
                >
                    <div className={`border-b border-slate-200 ${sidebarCollapsed ? 'px-3 py-4' : 'px-5 py-5'}`}>
                        <div className={`flex items-center ${sidebarCollapsed ? 'justify-center' : 'justify-between gap-2'}`}>
                            <div className="flex items-center gap-3 min-w-0">
                                <img
                                    src="/images/omnia-mark.svg"
                                    alt="Omnia Clinical"
                                    className="size-9 rounded-xl shadow-xs shrink-0"
                                />
                                {!sidebarCollapsed && (
                                    <div className="min-w-0">
                                        <div className="truncate text-sm font-semibold tracking-tight text-slate-900">
                                            {props.name}
                                        </div>
                                        <div className="truncate text-xs text-slate-500">Plataforma Clínica Integral</div>
                                    </div>
                                )}
                            </div>
                            {!sidebarCollapsed && (
                                <button
                                    type="button"
                                    onClick={toggleSidebarCollapsed}
                                    title="Contraer menú lateral"
                                    aria-label="Contraer menú lateral"
                                    className="hidden h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-slate-200 bg-slate-50 text-xs font-bold text-slate-500 transition hover:bg-slate-100 hover:text-slate-800 lg:inline-flex"
                                >
                                    «
                                </button>
                            )}
                        </div>
                        {sidebarCollapsed && (
                            <button
                                type="button"
                                onClick={toggleSidebarCollapsed}
                                title="Expandir menú lateral"
                                aria-label="Expandir menú lateral"
                                className="mt-3 hidden w-full items-center justify-center rounded-lg border border-slate-200 bg-slate-50 py-1 text-xs font-bold text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 lg:flex"
                            >
                                »
                            </button>
                        )}

                        {isSuperAdmin && !sidebarCollapsed && (
                            <Link
                                href={isInPlatformMode ? '/dashboard' : '/admin'}
                                className={`mt-4 flex w-full items-center justify-center gap-2 rounded-xl px-3 py-2 text-xs font-bold transition ${
                                    isInPlatformMode
                                        ? 'border border-slate-300 bg-white text-slate-800 hover:bg-slate-50'
                                        : 'bg-[#172554] text-white shadow-xs hover:bg-blue-900'
                                }`}
                            >
                                {isInPlatformMode ? '← Cambiar a Clínica' : 'Super-Admin →'}
                            </Link>
                        )}

                        {tenant && !isInPlatformMode && !sidebarCollapsed && (
                            <div className="mt-4 rounded-xl border border-clinical-100 bg-clinical-50/70 p-3">
                                <div className="flex items-center justify-between gap-2">
                                    <span className="text-xs font-medium uppercase tracking-wide text-clinical-700">
                                        Clínica activa
                                    </span>
                                    <span className="rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-medium text-emerald-800">
                                        RLS activo
                                    </span>
                                </div>
                                <p className="mt-1 truncate text-sm font-semibold text-slate-900">
                                    {tenant.name}
                                </p>
                                {tenant.rfc && (
                                    <p className="mt-0.5 font-mono text-xs text-slate-600">RFC: {tenant.rfc}</p>
                                )}
                            </div>
                        )}
                    </div>

                    <nav className={`flex-1 space-y-3 overflow-y-auto ${sidebarCollapsed ? 'px-2 py-3' : 'px-3 py-4'}`}>
                        {activeGroups.map((group) => {
                            const visibleItems = group.items.filter(canSeeItem);
                            if (visibleItems.length === 0) {
                                return null;
                            }
                            const isOpen = sidebarCollapsed ? true : (openGroups[group.id] ?? true);

                            return (
                                <div key={group.id} className="space-y-1">
                                    {!sidebarCollapsed && (
                                        <button
                                            type="button"
                                            onClick={() => toggleGroup(group.id)}
                                            className="flex w-full items-center justify-between rounded-md px-3 py-1 text-[11px] font-semibold uppercase tracking-wider text-slate-400 transition hover:bg-slate-50 hover:text-slate-600"
                                        >
                                            <span>{group.label}</span>
                                            <span className="text-[10px] leading-none">{isOpen ? '▾' : '▸'}</span>
                                        </button>
                                    )}
                                    {isOpen && (
                                        <div className="space-y-0.5">
                                            {visibleItems.map((item) => {
                                                const isCurrent = item.href
                                                    ? page.url === item.href ||
                                                      (item.href !== '/admin' && page.url.startsWith(`${item.href}/`)) ||
                                                      (item.href === '/admin' && page.url.startsWith('/admin'))
                                                    : false;
                                                const shortLabel = item.label
                                                    .split(/\s+/)
                                                    .slice(0, 2)
                                                    .map((w) => w[0]?.toUpperCase() ?? '')
                                                    .join('');

                                                return item.href ? (
                                                    <Link
                                                        key={item.label}
                                                        href={item.href}
                                                        onClick={() => setSidebarOpen(false)}
                                                        data-tour={item.tourId}
                                                        title={sidebarCollapsed ? item.label : undefined}
                                                        className={`flex items-center rounded-lg text-sm font-medium transition ${
                                                            sidebarCollapsed
                                                                ? 'justify-center px-1 py-2'
                                                                : 'justify-between px-3 py-2'
                                                        } ${
                                                            isCurrent
                                                                ? 'bg-clinical-50 text-clinical-900 ring-1 ring-clinical-100'
                                                                : 'text-slate-700 hover:bg-slate-100'
                                                        }`}
                                                    >
                                                        {sidebarCollapsed ? (
                                                            <span className="text-[11px] font-bold tracking-tight">
                                                                {shortLabel}
                                                            </span>
                                                        ) : (
                                                            <>
                                                                <span>{item.label}</span>
                                                                {item.badge && (
                                                                    <span className="rounded bg-clinical-100 px-1.5 py-0.5 text-[10px] font-semibold text-clinical-800">
                                                                        {item.badge}
                                                                    </span>
                                                                )}
                                                            </>
                                                        )}
                                                    </Link>
                                                ) : (
                                                    <div
                                                        key={item.label}
                                                        title={sidebarCollapsed ? item.label : undefined}
                                                        className={`flex items-center rounded-lg text-sm text-slate-400 ${
                                                            sidebarCollapsed
                                                                ? 'justify-center px-1 py-2'
                                                                : 'justify-between px-3 py-2'
                                                        }`}
                                                    >
                                                        {sidebarCollapsed ? (
                                                            <span className="text-[11px] font-bold">{shortLabel}</span>
                                                        ) : (
                                                            <>
                                                                <span>{item.label}</span>
                                                                {item.badge && (
                                                                    <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-medium text-slate-500">
                                                                        {item.badge}
                                                                    </span>
                                                                )}
                                                            </>
                                                        )}
                                                    </div>
                                                );
                                            })}
                                        </div>
                                    )}
                                </div>
                            );
                        })}
                    </nav>

                    {user && !sidebarCollapsed && (
                        <div className="border-t border-slate-200 p-4">
                            <div className="flex items-center justify-between gap-3">
                                <div className="min-w-0">
                                    <div className="flex items-center gap-1.5">
                                        <p className="truncate text-sm font-medium text-slate-900">
                                            {user.name}
                                        </p>
                                        {user.totp_confirmed_at && (
                                            <span className="rounded bg-emerald-100 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-800">
                                                2FA
                                            </span>
                                        )}
                                    </div>
                                    <p className="truncate text-xs text-slate-500">
                                        {user.email} · {user.role}
                                    </p>
                                </div>
                                <Form action="/logout" method="post">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50"
                                        >
                                            Salir
                                        </button>
                                    )}
                                </Form>
                            </div>
                        </div>
                    )}
                </aside>

                {/* Main content */}
                <div className="flex min-w-0 flex-1 flex-col">
                    <header className="hidden items-center justify-between gap-4 border-b border-slate-200 bg-white px-6 py-3.5 lg:flex xl:px-8">
                        <h1 className="min-w-0 truncate text-lg font-semibold tracking-tight text-slate-900">
                            {title}
                        </h1>
                        <div className="flex shrink-0 items-center gap-2.5 whitespace-nowrap text-xs text-slate-500">
                            <button
                                type="button"
                                onClick={toggleDarkMode}
                                title={darkMode ? 'Cambiar a modo día' : 'Cambiar a modo noche'}
                                className="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-slate-50 px-3 py-1 font-semibold text-slate-700 transition hover:bg-slate-100"
                            >
                                <span>{darkMode ? '☀️' : '🌙'}</span>
                                <span>{darkMode ? 'Modo Día' : 'Modo Noche'}</span>
                            </button>
                            {isTenantAdmin && (
                                <button
                                    type="button"
                                    onClick={() => setTourLaunchCount((count) => count + 1)}
                                    className="rounded-full border border-clinical-200 bg-clinical-50 px-3 py-1 font-semibold text-clinical-700 transition hover:bg-clinical-100"
                                >
                                    ? Tour guiado
                                </button>
                            )}
                            {tenant && !isInPlatformMode && (
                                <span className="rounded-full border border-slate-200 bg-slate-50 px-3 py-1 font-medium text-slate-700">
                                    Tenant #{tenant.id} · {tenant.estado}
                                </span>
                            )}
                        </div>
                    </header>

                    <main className="flex-1 p-4 pb-[max(1.5rem,env(safe-area-inset-bottom))] sm:p-5 lg:p-6 xl:p-8">
                        {typeof props.status === 'string' && props.status.length > 0 && (
                            <div className="mb-6 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                                {props.status}
                            </div>
                        )}
                        {children}
                    </main>
                </div>
            </div>

            {isTenantAdmin && (
                <TenantAdminTour
                    initialState={props.onboarding}
                    forceOpenCount={tourLaunchCount}
                />
            )}
        </div>
    );
}
