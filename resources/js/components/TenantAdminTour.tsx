import { Link } from '@inertiajs/react';
import { useCallback, useEffect, useMemo, useState } from 'react';
import type { OnboardingState } from '../types/app';

export const TENANT_ADMIN_TOUR_KEY = 'tenant_admin_v1';

type TourStep = {
    id: string;
    target?: string;
    title: string;
    description: string;
    tip?: string;
    href?: string;
    hrefLabel?: string;
};

const ALL_STEPS: TourStep[] = [
    {
        id: 'welcome',
        title: 'Bienvenido a tu panel de administración',
        description:
            'Este recorrido rápido te muestra los módulos clave para dejar lista tu clínica: equipo, integraciones, cobros y seguridad.',
        tip: 'Puedes volver a abrir este tour en cualquier momento desde el botón "Tour guiado" en la parte superior.',
    },
    {
        id: 'dashboard',
        target: 'nav-dashboard',
        title: 'Panel Clínico',
        description:
            'Aquí ves el resumen diario de tu clínica: estado del plan, módulos activos y accesos rápidos para operar.',
        href: '/dashboard',
        hrefLabel: 'Ir al panel',
    },
    {
        id: 'indicators',
        target: 'nav-indicators',
        title: 'Indicadores y KPIs',
        description:
            'Consulta pacientes atendidos, productividad por médico, cobros y exportación de reportes regulatorios como SUIVE-1.',
        href: '/indicadores',
        hrefLabel: 'Ver indicadores',
    },
    {
        id: 'admin',
        target: 'nav-administracion',
        title: 'Administración de Clínica',
        description:
            'Crea sucursales y consultorios, administra usuarios y médicos (sin límite de doctores en tu plan), asigna permisos y gestiona la titularidad.',
        href: '/administracion',
        hrefLabel: 'Abrir administración',
    },
    {
        id: 'whatsapp',
        target: 'nav-whatsapp',
        title: 'WhatsApp Business',
        description:
            'Conecta tu número con Embedded Signup v4+, administra plantillas aprobadas y habilita confirmaciones y recordatorios con opt-in auditable.',
        href: '/configuracion/whatsapp',
        hrefLabel: 'Configurar WhatsApp',
    },
    {
        id: 'ai',
        target: 'nav-ai',
        title: 'Motor de IA para recepción',
        description:
            'Elige tu proveedor (Gemini, Claude u OpenAI) con llave propia o créditos de plataforma. Incluye guardrail NOM-024/241 para sugerir respuestas seguras.',
        href: '/configuracion/ia',
        hrefLabel: 'Configurar IA',
    },
    {
        id: 'mercadopago',
        target: 'nav-mercadopago',
        title: 'Mercado Pago y Terminales Point',
        description:
            'Vincula tu cuenta vía OAuth 2.0 para cobrar planes, consultas y vincular terminales físicas Point con conciliación automática.',
        href: '/configuracion/mercadopago',
        hrefLabel: 'Configurar cobros',
    },
    {
        id: 'security',
        target: 'nav-seguridad',
        title: 'Seguridad y 2FA',
        description:
            'Activa la autenticación de dos pasos (TOTP) y revisa las políticas de acceso y auditoría para proteger tus expedientes clínicos.',
        href: '/seguridad',
        hrefLabel: 'Revisar seguridad',
    },
];

type SpotlightRect = {
    top: number;
    left: number;
    width: number;
    height: number;
};

type TenantAdminTourProps = {
    initialState?: OnboardingState | null;
    forceOpenCount: number;
    onClosed?: () => void;
};

function readXsrfToken(): string | null {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : null;
}

async function persistOnboardingState(
    action: 'progress' | 'complete' | 'dismiss' | 'restart',
    currentStep: number,
): Promise<OnboardingState | null> {
    const headers: Record<string, string> = {
        Accept: 'application/json',
        'Content-Type': 'application/json',
    };
    const xsrf = readXsrfToken();
    if (xsrf) {
        headers['X-XSRF-TOKEN'] = xsrf;
    }

    try {
        const resp = await fetch('/onboarding/estado', {
            method: 'POST',
            credentials: 'same-origin',
            headers,
            body: JSON.stringify({
                tour_key: TENANT_ADMIN_TOUR_KEY,
                action,
                current_step: currentStep,
            }),
        });
        if (!resp.ok) {
            return null;
        }
        const data = (await resp.json()) as { ok?: boolean; state?: OnboardingState };
        return data.state ?? null;
    } catch {
        return null;
    }
}

export default function TenantAdminTour({
    initialState,
    forceOpenCount,
    onClosed,
}: TenantAdminTourProps) {
    const [open, setOpen] = useState(false);
    const [stepIndex, setStepIndex] = useState(0);
    const [rect, setRect] = useState<SpotlightRect | null>(null);
    const [activeSteps, setActiveSteps] = useState<TourStep[]>(ALL_STEPS);
    const [saving, setSaving] = useState(false);
    const [saveError, setSaveError] = useState<string | null>(null);

    const resolveVisibleSteps = useCallback((): TourStep[] => {
        return ALL_STEPS.filter((step) => {
            if (!step.target) {
                return true;
            }
            return Boolean(document.querySelector(`[data-tour="${step.target}"]`));
        });
    }, []);

    // Auto-start once on first visit when backend marks the tour as pending.
    useEffect(() => {
        if (!initialState?.should_auto_start) {
            return;
        }
        const steps = resolveVisibleSteps();
        setActiveSteps(steps);
        const clamped = Math.min(Math.max(initialState.current_step ?? 0, 0), Math.max(steps.length - 1, 0));
        setStepIndex(clamped);
        setOpen(true);
    }, [initialState?.should_auto_start, initialState?.current_step, resolveVisibleSteps]);

    // Manual restart from header "Tour guiado" button.
    useEffect(() => {
        if (forceOpenCount <= 0) {
            return;
        }
        const steps = resolveVisibleSteps();
        setActiveSteps(steps);
        setStepIndex(0);
        setSaveError(null);
        setOpen(true);
        setSaving(true);
        void persistOnboardingState('restart', 0).finally(() => setSaving(false));
    }, [forceOpenCount, resolveVisibleSteps]);

    const currentStep = activeSteps[stepIndex] ?? activeSteps[0];

    const updateSpotlight = useCallback(() => {
        if (!open || !currentStep?.target) {
            setRect(null);
            return;
        }
        const el = document.querySelector(`[data-tour="${currentStep.target}"]`);
        if (!(el instanceof HTMLElement)) {
            setRect(null);
            return;
        }
        const box = el.getBoundingClientRect();
        if (box.width === 0 || box.height === 0) {
            setRect(null);
            return;
        }
        el.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
        const nextBox = el.getBoundingClientRect();
        setRect({
            top: nextBox.top,
            left: nextBox.left,
            width: nextBox.width,
            height: nextBox.height,
        });
    }, [open, currentStep]);

    useEffect(() => {
        if (!open) {
            return;
        }
        updateSpotlight();
        const timer = window.setTimeout(updateSpotlight, 180);
        window.addEventListener('resize', updateSpotlight);
        window.addEventListener('scroll', updateSpotlight, true);
        return () => {
            window.clearTimeout(timer);
            window.removeEventListener('resize', updateSpotlight);
            window.removeEventListener('scroll', updateSpotlight, true);
        };
    }, [open, updateSpotlight]);

    const handleClose = useCallback(
        async (action: 'complete' | 'dismiss') => {
            setSaving(true);
            setSaveError(null);
            try {
                const saved = await persistOnboardingState(action, stepIndex);
                if (!saved) {
                    setSaveError('No se pudo guardar tu preferencia. Intenta de nuevo.');
                    return;
                }
                setOpen(false);
                setRect(null);
                onClosed?.();
            } finally {
                setSaving(false);
            }
        },
        [stepIndex, onClosed],
    );

    const handleNext = useCallback(() => {
        if (stepIndex >= activeSteps.length - 1) {
            void handleClose('complete');
            return;
        }
        const next = stepIndex + 1;
        setStepIndex(next);
        void persistOnboardingState('progress', next);
    }, [stepIndex, activeSteps.length, handleClose]);

    const handlePrev = useCallback(() => {
        if (stepIndex <= 0) {
            return;
        }
        const prev = stepIndex - 1;
        setStepIndex(prev);
        void persistOnboardingState('progress', prev);
    }, [stepIndex]);

    useEffect(() => {
        if (!open) {
            return;
        }
        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                event.preventDefault();
                void handleClose('dismiss');
            } else if (event.key === 'ArrowRight') {
                event.preventDefault();
                handleNext();
            } else if (event.key === 'ArrowLeft') {
                event.preventDefault();
                handlePrev();
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [open, handleClose, handleNext, handlePrev]);

    const cardStyle = useMemo(() => {
        if (!rect || typeof window === 'undefined') {
            return undefined;
        }
        const cardWidth = 360;
        const margin = 16;
        const preferredLeft = rect.left + rect.width + 20;
        if (preferredLeft + cardWidth + margin > window.innerWidth) {
            return undefined;
        }
        const maxTop = Math.max(margin, window.innerHeight - 310);
        const top = Math.min(Math.max(margin, rect.top - 12), maxTop);
        return {
            position: 'fixed' as const,
            top: `${top}px`,
            left: `${preferredLeft}px`,
            width: `${cardWidth}px`,
        };
    }, [rect]);

    if (!open || !currentStep) {
        return null;
    }

    const total = activeSteps.length;
    const progressPct = Math.round(((stepIndex + 1) / total) * 100);
    const isLast = stepIndex === total - 1;

    return (
        <div
            className="fixed inset-0 z-50"
            role="dialog"
            aria-modal="true"
            aria-label="Tour guiado de administración"
        >
            {/* Backdrop */}
            <div
                className="fixed inset-0 bg-slate-950/50 transition-opacity"
                onClick={() => void handleClose('dismiss')}
            />

            {/* Spotlight highlight around target sidebar item */}
            {rect && (
                <div
                    className="pointer-events-none fixed z-50 rounded-lg ring-4 ring-clinical-400 ring-offset-2 ring-offset-white transition-all duration-200"
                    style={{
                        top: `${Math.max(0, rect.top - 2)}px`,
                        left: `${Math.max(0, rect.left - 2)}px`,
                        width: `${rect.width + 4}px`,
                        height: `${rect.height + 4}px`,
                        boxShadow: '0 0 0 9999px rgba(15, 23, 42, 0.35)',
                    }}
                />
            )}

            {/* Popover Card */}
            <div
                style={cardStyle}
                className={
                    cardStyle
                        ? 'z-[60] rounded-2xl border border-slate-200 bg-white p-5 shadow-2xl'
                        : 'fixed left-1/2 top-1/2 z-[60] w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl'
                }
            >
                <div className="flex items-center justify-between gap-2">
                    <span className="rounded-full bg-clinical-50 px-2.5 py-0.5 text-[11px] font-semibold uppercase tracking-wide text-clinical-700">
                        Paso {stepIndex + 1} de {total}
                    </span>
                    <button
                        type="button"
                        onClick={() => void handleClose('dismiss')}
                        disabled={saving}
                        className="rounded-md px-2 py-1 text-xs font-medium text-slate-500 hover:bg-slate-100 hover:text-slate-700 disabled:opacity-50"
                        aria-label="Cerrar tour"
                    >
                        Cerrar
                    </button>
                </div>

                <div className="mt-3 h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
                    <div
                        className="h-full rounded-full bg-clinical-600 transition-all duration-200"
                        style={{ width: `${progressPct}%` }}
                    />
                </div>

                <h2 className="mt-4 text-base font-semibold text-slate-900">{currentStep.title}</h2>
                <p className="mt-1.5 text-sm leading-relaxed text-slate-600">
                    {currentStep.description}
                </p>

                {currentStep.tip && (
                    <div className="mt-3 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-600">
                        {currentStep.tip}
                    </div>
                )}

                {saveError && (
                    <div className="mt-3 rounded-xl border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700">
                        {saveError}
                    </div>
                )}

                {currentStep.href && (
                    <div className="mt-3">
                        <Link
                            href={currentStep.href}
                            onClick={() => {
                                void persistOnboardingState('progress', stepIndex);
                                setOpen(false);
                                setRect(null);
                            }}
                            className="inline-flex items-center text-xs font-semibold text-clinical-700 hover:text-clinical-800 hover:underline"
                        >
                            {currentStep.hrefLabel ?? 'Abrir sección'} →
                        </Link>
                    </div>
                )}

                <div className="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-slate-100 pt-4">
                    <button
                        type="button"
                        onClick={() => void handleClose('dismiss')}
                        disabled={saving}
                        className="text-xs font-medium text-slate-500 hover:text-slate-700 disabled:opacity-50"
                    >
                        No volver a mostrar
                    </button>
                    <div className="flex items-center gap-2">
                        {stepIndex > 0 && (
                            <button
                                type="button"
                                onClick={handlePrev}
                                disabled={saving}
                                className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                            >
                                Anterior
                            </button>
                        )}
                        <button
                            type="button"
                            onClick={handleNext}
                            disabled={saving}
                            className="rounded-lg bg-clinical-600 px-3.5 py-1.5 text-xs font-semibold text-white shadow-xs hover:bg-clinical-700 disabled:opacity-50"
                        >
                            {isLast ? 'Finalizar' : 'Siguiente'}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    );
}
