import type { ReactNode } from 'react';

export function StatCard({
    label,
    value,
    sub,
    icon,
    trend,
    tone = 'default',
}: {
    label: string;
    value: string | number;
    sub?: string;
    icon?: ReactNode;
    trend?: string;
    tone?: 'default' | 'emerald' | 'amber' | 'rose' | 'clinical';
}) {
    const toneClass = {
        default: 'text-slate-900',
        emerald: 'text-emerald-700',
        amber: 'text-amber-700',
        rose: 'text-rose-700',
        clinical: 'text-clinical-700',
    }[tone];

    const iconBgClass = {
        default: 'bg-slate-100 text-slate-600',
        emerald: 'bg-emerald-50 text-emerald-700',
        amber: 'bg-amber-50 text-amber-700',
        rose: 'bg-rose-50 text-rose-700',
        clinical: 'bg-clinical-50 text-clinical-700',
    }[tone];

    return (
        <div className="flex h-full min-w-0 flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition hover:border-slate-300">
            <div className="flex items-start justify-between gap-2">
                <p className="min-w-0 truncate text-xs font-semibold uppercase tracking-wide text-slate-500">
                    {label}
                </p>
                {icon && (
                    <span
                        className={`inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-sm ${iconBgClass}`}
                    >
                        {icon}
                    </span>
                )}
            </div>
            <div className="mt-2 flex flex-wrap items-baseline justify-between gap-2">
                <p className={`text-2xl font-bold tracking-tight tabular-nums ${toneClass}`}>{value}</p>
                {trend && (
                    <span className="rounded-full bg-slate-100 px-2 py-0.5 text-xs font-semibold text-slate-600">
                        {trend}
                    </span>
                )}
            </div>
            {sub && <p className="mt-1 truncate text-xs text-slate-500">{sub}</p>}
        </div>
    );
}

export function SectionCard({
    title,
    subtitle,
    icon,
    action,
    className = '',
    compact = false,
    children,
}: {
    title: string;
    subtitle?: string;
    icon?: ReactNode;
    action?: ReactNode;
    className?: string;
    compact?: boolean;
    children: ReactNode;
}) {
    return (
        <section
            className={`min-w-0 rounded-2xl border border-slate-200 bg-white shadow-xs transition-colors ${
                compact ? 'p-4 sm:p-5' : 'p-5 sm:p-6'
            } ${className}`}
        >
            <div className="flex flex-wrap items-start justify-between gap-3 border-b border-slate-100 pb-3.5">
                <div className="flex min-w-0 items-start gap-2.5">
                    {icon && (
                        <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-clinical-50 text-sm text-clinical-700">
                            {icon}
                        </span>
                    )}
                    <div className="min-w-0">
                        <h2 className="text-base font-semibold tracking-tight text-slate-900">{title}</h2>
                        {subtitle && <p className="mt-0.5 text-xs text-slate-500 sm:text-sm">{subtitle}</p>}
                    </div>
                </div>
                {action && <div className="shrink-0">{action}</div>}
            </div>
            <div className="mt-4">{children}</div>
        </section>
    );
}

export function StatusPill({
    label,
    variant = 'slate',
    dot = false,
}: {
    label: string;
    variant?: 'emerald' | 'amber' | 'rose' | 'sky' | 'slate' | 'clinical' | 'violet';
    dot?: boolean;
}) {
    const styles = {
        emerald: 'bg-emerald-50 text-emerald-800 ring-emerald-200',
        amber: 'bg-amber-50 text-amber-800 ring-amber-200',
        rose: 'bg-rose-50 text-rose-800 ring-rose-200',
        sky: 'bg-sky-50 text-sky-800 ring-sky-200',
        clinical: 'bg-clinical-50 text-clinical-800 ring-clinical-200',
        violet: 'bg-violet-50 text-violet-700 ring-violet-200',
        slate: 'bg-slate-100 text-slate-700 ring-slate-200',
    }[variant];

    const dotStyles = {
        emerald: 'bg-emerald-500',
        amber: 'bg-amber-500',
        rose: 'bg-rose-500',
        sky: 'bg-sky-500',
        clinical: 'bg-clinical-600',
        violet: 'bg-violet-500',
        slate: 'bg-slate-400',
    }[variant];

    return (
        <span
            className={`inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-0.5 text-xs font-semibold ring-1 ring-inset ${styles}`}
        >
            {dot && <span className={`size-1.5 rounded-full ${dotStyles}`} />}
            {label}
        </span>
    );
}

export function EmptyState({
    message,
    title,
    icon,
    action,
}: {
    message: string;
    title?: string;
    icon?: ReactNode;
    action?: ReactNode;
}) {
    return (
        <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-slate-200 bg-slate-50/70 px-4 py-8 text-center sm:py-10">
            {icon && <div className="mb-2 text-2xl opacity-80">{icon}</div>}
            {title && <p className="text-sm font-semibold text-slate-800">{title}</p>}
            <p className="max-w-md text-xs text-slate-500 sm:text-sm">{message}</p>
            {action && <div className="mt-4">{action}</div>}
        </div>
    );
}

export function CardSkeleton({ lines = 3 }: { lines?: number }) {
    return (
        <div
            aria-busy="true"
            aria-label="Cargando contenido"
            className="animate-pulse rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
        >
            <div className="h-4 w-1/3 rounded bg-slate-200" />
            <div className="mt-3 space-y-2">
                {Array.from({ length: lines }).map((_, i) => (
                    <div
                        key={i}
                        className={`h-3 rounded bg-slate-100 ${i === lines - 1 ? 'w-2/3' : 'w-full'}`}
                    />
                ))}
            </div>
        </div>
    );
}

export function TableSkeleton({ rows = 5, cols = 4 }: { rows?: number; cols?: number }) {
    return (
        <div
            aria-busy="true"
            aria-label="Cargando tabla"
            className="animate-pulse overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs"
        >
            <div className="grid gap-3 border-b border-slate-100 bg-slate-50 px-4 py-3" style={{ gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))` }}>
                {Array.from({ length: cols }).map((_, c) => (
                    <div key={c} className="h-3 w-3/4 rounded bg-slate-200" />
                ))}
            </div>
            <div className="divide-y divide-slate-100">
                {Array.from({ length: rows }).map((_, r) => (
                    <div
                        key={r}
                        className="grid gap-3 px-4 py-3.5"
                        style={{ gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))` }}
                    >
                        {Array.from({ length: cols }).map((_, c) => (
                            <div key={c} className="h-3 rounded bg-slate-100" />
                        ))}
                    </div>
                ))}
            </div>
        </div>
    );
}
