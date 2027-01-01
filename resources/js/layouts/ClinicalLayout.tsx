import { Form, Head, Link, router, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import { flushOfflineQueue, loadOfflineQueue } from '../lib/offlineQueue';
import TenantAdminTour from '../components/TenantAdminTour';
import {
    CardIcon,
    CloseIcon,
    HomeIcon,
    MoonIcon,
    PillIcon,
    PinIcon,
    PlugIcon,
    SettingsIcon,
    ShieldIcon,
    StethoscopeIcon,
    SunIcon,
    UserIcon,
} from '../components/UiIcons';

function renderGroupIcon(icon: string) {
    switch (icon) {
        case 'home':
            return <HomeIcon className="h-4 w-4" />;
        case 'stethoscope':
            return <StethoscopeIcon className="h-4 w-4" />;
        case 'pill':
            return <PillIcon className="h-4 w-4" />;
        case 'card':
            return <CardIcon className="h-4 w-4" />;
        case 'plug':
            return <PlugIcon className="h-4 w-4" />;
        case 'settings':
            return <SettingsIcon className="h-4 w-4" />;
        case 'shield':
            return <ShieldIcon className="h-4 w-4" />;
        case 'user':
            return <UserIcon className="h-4 w-4" />;
        default:
            return <HomeIcon className="h-4 w-4" />;
    }
}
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
    icon: string;
    defaultOpen?: boolean;
    items: NavItem[];
};

const NAV_GROUPS: NavGroup[] = [
    {
        id: 'principal',
        label: 'Principal',
        icon: 'home',
        defaultOpen: false,
        items: [
            { label: 'Panel Clínico', href: '/dashboard', tourId: 'nav-dashboard' },
            { label: 'Indicadores (KPIs)', href: '/indicadores', tourId: 'nav-indicators' },
            { label: 'Base de Conocimiento', href: '/base-conocimiento' },
            { label: 'Mensajes WhatsApp', href: '/mensajes', requiresLicense: 'integracion' },
        ],
    },
    {
        id: 'clinica',
        label: 'Atención Clínica',
        icon: 'stethoscope',
        defaultOpen: false,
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
                label: 'Diseñador de Recetas',
                href: '/recetas/disenador',
                requiresLicense: 'expediente',
                requiresPermission: 'expediente.read',
            },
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
        icon: 'pill',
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
                href: '/inventario/recetas',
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
        icon: 'card',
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
        icon: 'plug',
        defaultOpen: false,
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
        icon: 'settings',
        defaultOpen: false,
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
        icon: 'shield',
        defaultOpen: false,
        items: [{ label: 'Super-Admin', href: '/admin', badge: 'Plataforma', requiresSuperAdmin: true }],
    },
];

const PLATFORM_GROUPS: NavGroup[] = [
    {
        id: 'plataforma-core',
        label: 'Plataforma SaaS',
        icon: 'shield',
        defaultOpen: false,
        items: [
            { label: 'Panel Super-Admin', href: '/admin', badge: 'Admin', requiresSuperAdmin: true },
            { label: 'Indicadores SaaS', href: '/admin/indicadores', requiresSuperAdmin: true },
        ],
    },
    {
        id: 'plataforma-cuenta',
        label: 'Cuenta',
        icon: 'user',
        defaultOpen: false,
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
    const [sidebarHovered, setSidebarHovered] = useState(false);
    const [sidebarPinned, setSidebarPinned] = useState<boolean>(() => {
        if (typeof window === 'undefined') return false;
        try {
            return window.localStorage.getItem('omnia_sidebar_pinned') === '1';
        } catch {
            return false;
        }
    });
    const toggleSidebarPinned = () => {
        setSidebarPinned((prev) => {
            const next = !prev;
            try {
                window.localStorage.setItem('omnia_sidebar_pinned', next ? '1' : '0');
            } catch {
                // ignore storage errors
            }
            return next;
        });
    };
    const isDesktopExpanded = sidebarPinned || sidebarHovered;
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
    const [openGroups, setOpenGroups] = useState<Record<string, boolean>>({});
    const toggleGroup = (id: string) =>
        setOpenGroups((prev) => {
            const wasOpen = Boolean(prev[id]);
            return wasOpen ? {} : { [id]: true };
        });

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
    const [routeLoading, setRouteLoading] = useState(false);
    const [isOnline, setIsOnline] = useState<boolean>(() =>
        typeof navigator === 'undefined' ? true : navigator.onLine,
    );
    const [pendingSync, setPendingSync] = useState<number>(() => loadOfflineQueue().length);
    const [syncingQueue, setSyncingQueue] = useState(false);

    useEffect(() => {
        const offStart = router.on('start', () => setRouteLoading(true));
        const offFinish = router.on('finish', () => setRouteLoading(false));
        const onOnline = () => {
            setIsOnline(true);
            if (loadOfflineQueue().length > 0) {
                setSyncingQueue(true);
                void flushOfflineQueue().finally(() => {
                    setSyncingQueue(false);
                    setPendingSync(loadOfflineQueue().length);
                });
            }
        };
        const onOffline = () => setIsOnline(false);
        const onQueue = (ev: Event) => {
            const detail = (ev as CustomEvent<{ count?: number }>).detail;
            setPendingSync(detail?.count ?? loadOfflineQueue().length);
        };
        window.addEventListener('online', onOnline);
        window.addEventListener('offline', onOffline);
        window.addEventListener('omnia-offline-queue-changed', onQueue);
        return () => {
            offStart();
            offFinish();
            window.removeEventListener('online', onOnline);
            window.removeEventListener('offline', onOffline);
            window.removeEventListener('omnia-offline-queue-changed', onQueue);
        };
    }, []);

    return (
        <div className="omnia-app min-h-dvh overflow-x-clip bg-slate-50 text-slate-900 transition-colors duration-200">
            <Head title={title} />

            {/* Subtle top progress indicator for Inertia transitions */}
            {routeLoading && (
                <div
                    role="progressbar"
                    aria-label="Cargando vista"
                    className="fixed inset-x-0 top-0 z-[60] h-0.5 overflow-hidden bg-clinical-100"
                >
                    <div className="h-full w-2/3 animate-pulse bg-clinical-600" />
                </div>
            )}

            {/* Fixed Global Support Mode Banner */}
            {supportSession && (
                <div className="sticky top-0 z-50 border-b border-amber-300 bg-amber-500 text-slate-950 shadow-sm">
                    <div className="mx-auto flex max-w-[1600px] flex-wrap items-center justify-between gap-2 px-4 py-2 text-xs font-semibold">
                        <div className="flex flex-wrap items-center gap-2">
                            <span className="rounded bg-slate-950 px-2 py-0.5 text-xs font-bold uppercase tracking-wide text-amber-400">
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
                        {darkMode ? <SunIcon className="h-4 w-4" /> : <MoonIcon className="h-4 w-4" />}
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

                {/* Desktop rail slot keeps layout width stable while unpinned sidebar overlays on hover */}
                <div
                    className={`relative hidden shrink-0 transition-[width] duration-200 lg:block ${
                        sidebarPinned ? 'lg:w-[264px]' : 'lg:w-16'
                    }`}
                    onMouseEnter={() => setSidebarHovered(true)}
                    onMouseLeave={() => setSidebarHovered(false)}
                >
                    <aside
                        className={`flex flex-col overflow-hidden border-r border-slate-200 bg-white transition-[width,box-shadow] duration-200 ${
                            isDesktopExpanded ? 'w-[264px]' : 'w-16'
                        } ${
                            !sidebarPinned && sidebarHovered
                                ? 'absolute inset-y-0 left-0 z-40 h-full min-h-dvh shadow-2xl'
                                : 'sticky top-0 z-20 h-full max-h-dvh'
                        }`}
                    >
                        <div className={`border-b border-slate-200 ${isDesktopExpanded ? 'px-4 py-4' : 'px-3 py-4'}`}>
                            <div className={`flex items-center ${isDesktopExpanded ? 'justify-between gap-2' : 'justify-center'}`}>
                                <div className="flex min-w-0 items-center gap-3">
                                    <img
                                        src="/images/omnia-mark.svg"
                                        alt="Omnia Clinical"
                                        className="size-9 shrink-0 rounded-xl shadow-xs"
                                    />
                                    {isDesktopExpanded && (
                                        <div className="min-w-0">
                                            <div className="truncate text-sm font-semibold tracking-tight text-slate-900">
                                                {props.name}
                                            </div>
                                            <div className="truncate text-xs text-slate-500">Plataforma Clínica Integral</div>
                                        </div>
                                    )}
                                </div>
                                {isDesktopExpanded && (
                                    <button
                                        type="button"
                                        onClick={toggleSidebarPinned}
                                        title={sidebarPinned ? 'Desfijar menú lateral (auto-ocultar)' : 'Fijar menú lateral abierto'}
                                        aria-label={sidebarPinned ? 'Desfijar menú lateral' : 'Fijar menú lateral'}
                                        className={`inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border text-xs transition ${
                                            sidebarPinned
                                                ? 'border-clinical-300 bg-clinical-50 text-clinical-700'
                                                : 'border-slate-200 bg-slate-50 text-slate-500 hover:bg-slate-100 hover:text-slate-800'
                                        }`}
                                    >
                                        <PinIcon className="h-3.5 w-3.5" />
                                    </button>
                                )}
                            </div>

                            {isSuperAdmin && isDesktopExpanded && (
                                <Link
                                    href={isInPlatformMode ? '/dashboard' : '/admin'}
                                    className={`mt-3 flex w-full items-center justify-center gap-2 rounded-xl px-3 py-2 text-xs font-bold transition ${
                                        isInPlatformMode
                                            ? 'border border-slate-300 bg-white text-slate-800 hover:bg-slate-50'
                                            : 'bg-[#172554] text-white shadow-xs hover:bg-blue-900'
                                    }`}
                                >
                                    {isInPlatformMode ? '← Cambiar a Clínica' : 'Super-Admin →'}
                                </Link>
                            )}

                            {tenant && !isInPlatformMode && isDesktopExpanded && (
                                <div className="mt-3 rounded-xl border border-clinical-100 bg-clinical-50/70 p-2.5">
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="text-xs font-medium uppercase tracking-wide text-clinical-700">
                                            Clínica activa
                                        </span>
                                        <span className="rounded-full bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">
                                            RLS activo
                                        </span>
                                    </div>
                                    <p className="mt-1 truncate text-xs font-semibold text-slate-900">
                                        {tenant.name}
                                    </p>
                                    {tenant.rfc && (
                                        <p className="mt-0.5 font-mono text-xs text-slate-600">RFC: {tenant.rfc}</p>
                                    )}
                                </div>
                            )}
                        </div>

                        <nav className={`flex-1 space-y-1.5 overflow-y-auto overflow-x-hidden ${isDesktopExpanded ? 'px-2.5 py-3' : 'px-2 py-3'}`}>
                            {activeGroups.map((group) => {
                                const visibleItems = group.items.filter(canSeeItem);
                                if (visibleItems.length === 0) {
                                    return null;
                                }
                                const hasActiveChild = visibleItems.some((item) =>
                                    item.href
                                        ? page.url === item.href ||
                                          (item.href !== '/admin' && page.url.startsWith(`${item.href}/`)) ||
                                          (item.href === '/admin' && page.url.startsWith('/admin'))
                                        : false
                                );
                                const isOpen = isDesktopExpanded && Boolean(openGroups[group.id]);

                                return (
                                    <div key={group.id} className="space-y-0.5">
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (!isDesktopExpanded) {
                                                    setSidebarHovered(true);
                                                }
                                                toggleGroup(group.id);
                                            }}
                                            title={!isDesktopExpanded ? group.label : undefined}
                                            className={`flex w-full items-center rounded-xl transition ${
                                                isDesktopExpanded
                                                    ? 'justify-between gap-2 px-2.5 py-2 text-left'
                                                    : 'justify-center px-1 py-2'
                                            } ${
                                                isOpen || hasActiveChild
                                                    ? 'bg-clinical-50 text-clinical-900'
                                                    : 'text-slate-700 hover:bg-slate-100'
                                            }`}
                                        >
                                            <span className="flex min-w-0 items-center gap-2.5">
                                                <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg text-sm">
                                                    {renderGroupIcon(group.icon)}
                                                </span>
                                                {isDesktopExpanded && (
                                                    <span className="truncate text-xs font-bold tracking-wide">
                                                        {group.label}
                                                    </span>
                                                )}
                                            </span>
                                            {isDesktopExpanded && (
                                                <span
                                                    className={`text-xs text-slate-400 transition-transform ${
                                                        isOpen ? 'rotate-90 text-clinical-700' : ''
                                                    }`}
                                                >
                                                    ›
                                                </span>
                                            )}
                                        </button>

                                        {isOpen && (
                                            <div className="space-y-0.5 pl-9 pr-1 pb-1">
                                                {visibleItems.map((item) => {
                                                    const isCurrent = item.href
                                                        ? page.url === item.href ||
                                                          (item.href !== '/admin' && page.url.startsWith(`${item.href}/`)) ||
                                                          (item.href === '/admin' && page.url.startsWith('/admin'))
                                                        : false;
                                                    return item.href ? (
                                                        <Link
                                                            key={item.label}
                                                            href={item.href}
                                                            data-tour={item.tourId}
                                                            className={`flex items-center justify-between rounded-lg px-2.5 py-1.5 text-xs font-medium transition ${
                                                                isCurrent
                                                                    ? 'bg-clinical-50 font-semibold text-clinical-900 ring-1 ring-clinical-100'
                                                                    : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
                                                            }`}
                                                        >
                                                            <span className="truncate">{item.label}</span>
                                                            {item.badge && (
                                                                <span className="ml-1.5 shrink-0 rounded bg-clinical-100 px-1.5 py-0.5 text-xs font-semibold text-clinical-800">
                                                                    {item.badge}
                                                                </span>
                                                            )}
                                                        </Link>
                                                    ) : (
                                                        <div
                                                            key={item.label}
                                                            className="flex items-center justify-between rounded-lg px-2.5 py-1.5 text-xs text-slate-400"
                                                        >
                                                            <span className="truncate">{item.label}</span>
                                                        </div>
                                                    );
                                                })}
                                            </div>
                                        )}
                                    </div>
                                );
                            })}
                        </nav>

                        {user && (
                            <div className={`border-t border-slate-200 ${isDesktopExpanded ? 'p-3' : 'p-2.5'}`}>
                                {isDesktopExpanded ? (
                                    <div className="flex items-center justify-between gap-2">
                                        <div className="min-w-0">
                                            <div className="flex items-center gap-1.5">
                                                <p className="truncate text-xs font-semibold text-slate-900">
                                                    {user.name}
                                                </p>
                                                {user.totp_confirmed_at && (
                                                    <span className="rounded bg-emerald-100 px-1.5 py-0.5 text-xs font-semibold text-emerald-800">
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
                                                    className="rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50"
                                                >
                                                    Salir
                                                </button>
                                            )}
                                        </Form>
                                    </div>
                                ) : (
                                    <div
                                        title={`${user.name} (${user.role})`}
                                        className="mx-auto flex h-9 w-9 items-center justify-center rounded-full bg-clinical-600 text-xs font-bold text-white"
                                    >
                                        {user.name
                                            .split(/\s+/)
                                            .slice(0, 2)
                                            .map((w) => w[0]?.toUpperCase() ?? '')
                                            .join('')}
                                    </div>
                                )}
                            </div>
                        )}
                    </aside>
                </div>

                {/* Mobile slide-over drawer */}
                <aside
                    className={`${
                        sidebarOpen ? 'translate-x-0' : '-translate-x-full'
                    } fixed inset-y-0 left-0 z-40 flex w-72 max-w-[85vw] shrink-0 flex-col border-r border-slate-200 bg-white shadow-xl transition-transform duration-200 lg:hidden`}
                >
                    <div className="border-b border-slate-200 px-5 py-4">
                        <div className="flex items-center justify-between gap-2">
                            <div className="flex min-w-0 items-center gap-3">
                                <img
                                    src="/images/omnia-mark.svg"
                                    alt="Omnia Clinical"
                                    className="size-9 shrink-0 rounded-xl shadow-xs"
                                />
                                <div className="min-w-0">
                                    <div className="truncate text-sm font-semibold tracking-tight text-slate-900">
                                        {props.name}
                                    </div>
                                    <div className="truncate text-xs text-slate-500">Plataforma Clínica Integral</div>
                                </div>
                            </div>
                            <button
                                type="button"
                                onClick={() => setSidebarOpen(false)}
                                aria-label="Cerrar menú"
                                className="rounded-lg border border-slate-200 p-1.5 text-slate-600"
                            >
                                <CloseIcon className="h-4 w-4" />
                            </button>
                        </div>
                        {isSuperAdmin && (
                            <Link
                                href={isInPlatformMode ? '/dashboard' : '/admin'}
                                onClick={() => setSidebarOpen(false)}
                                className={`mt-3 flex w-full items-center justify-center gap-2 rounded-xl px-3 py-2 text-xs font-bold transition ${
                                    isInPlatformMode
                                        ? 'border border-slate-300 bg-white text-slate-800 hover:bg-slate-50'
                                        : 'bg-[#172554] text-white shadow-xs hover:bg-blue-900'
                                }`}
                            >
                                {isInPlatformMode ? '← Cambiar a Clínica' : 'Super-Admin →'}
                            </Link>
                        )}
                    </div>
                    <nav className="flex-1 space-y-2 overflow-y-auto px-3 py-3">
                        {activeGroups.map((group) => {
                            const visibleItems = group.items.filter(canSeeItem);
                            if (visibleItems.length === 0) return null;
                            const isOpen = Boolean(openGroups[group.id]);
                            return (
                                <div key={group.id} className="space-y-1">
                                    <button
                                        type="button"
                                        onClick={() => toggleGroup(group.id)}
                                        className="flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-xs font-bold text-slate-700 hover:bg-slate-100"
                                    >
                                        <span className="flex items-center gap-2">
                                            {renderGroupIcon(group.icon)}
                                            <span>{group.label}</span>
                                        </span>
                                        <span className={`text-xs text-slate-400 transition-transform ${isOpen ? 'rotate-90' : ''}`}>›</span>
                                    </button>
                                    {isOpen && (
                                        <div className="space-y-0.5 pl-8">
                                            {visibleItems.map((item) =>
                                                item.href ? (
                                                    <Link
                                                        key={item.label}
                                                        href={item.href}
                                                        onClick={() => setSidebarOpen(false)}
                                                        className="block rounded-lg px-2.5 py-1.5 text-sm text-slate-700 hover:bg-slate-100"
                                                    >
                                                        {item.label}
                                                    </Link>
                                                ) : null
                                            )}
                                        </div>
                                    )}
                                </div>
                            );
                        })}
                    </nav>
                    {user && (
                        <div className="border-t border-slate-200 p-4">
                            <div className="flex items-center justify-between gap-2">
                                <div className="min-w-0">
                                    <p className="truncate text-sm font-medium text-slate-900">{user.name}</p>
                                    <p className="truncate text-xs text-slate-500">{user.role}</p>
                                </div>
                                <Form action="/logout" method="post">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100"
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
                            {(!isOnline || pendingSync > 0 || syncingQueue) && (
                                <button
                                    type="button"
                                    disabled={!isOnline || syncingQueue}
                                    onClick={() => {
                                        setSyncingQueue(true);
                                        void flushOfflineQueue().finally(() => {
                                            setSyncingQueue(false);
                                            setPendingSync(loadOfflineQueue().length);
                                        });
                                    }}
                                    className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold transition ${
                                        !isOnline
                                            ? 'border-amber-300 bg-amber-50 text-amber-900'
                                            : syncingQueue
                                              ? 'border-sky-300 bg-sky-50 text-sky-800'
                                              : 'border-clinical-300 bg-clinical-50 text-clinical-800 hover:bg-clinical-100'
                                    }`}
                                >
                                    <span
                                        className={`size-2 rounded-full ${
                                            !isOnline
                                                ? 'bg-amber-500'
                                                : syncingQueue
                                                  ? 'animate-pulse bg-sky-500'
                                                  : 'bg-clinical-600'
                                        }`}
                                    />
                                    <span>
                                        {!isOnline
                                            ? `Sin conexión${pendingSync > 0 ? ` · ${pendingSync} pend.` : ''}`
                                            : syncingQueue
                                              ? 'Sincronizando...'
                                              : `${pendingSync} por sincronizar`}
                                    </span>
                                </button>
                            )}
                            <button
                                type="button"
                                onClick={toggleDarkMode}
                                title={darkMode ? 'Cambiar a modo día' : 'Cambiar a modo noche'}
                                className="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-slate-50 px-3 py-1 font-semibold text-slate-700 transition hover:bg-slate-100"
                            >
                                {darkMode ? <SunIcon className="h-3.5 w-3.5" /> : <MoonIcon className="h-3.5 w-3.5" />}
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
