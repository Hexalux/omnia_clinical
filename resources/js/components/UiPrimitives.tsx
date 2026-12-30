import type { ReactNode } from 'react';

export function StatCard({
    label,
    value,
    sub,
    tone = 'default',
}: {
    label: string;
    value: string | number;
    sub?: string;
    tone?: 'default' | 'emerald' | 'amber' | 'rose' | 'clinical';
}) {
    const toneClass = {
        default: 'text-slate-900',
        emerald: 'text-emerald-700',
        amber: 'text-amber-700',
        rose: 'text-rose-700',
        clinical: 'text-clinical-700',
    }[tone];

    return (
        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition-colors">
            <p className="text-xs font-medium uppercase tracking-wide text-slate-500">{label}</p>
            <p className={`mt-2 text-2xl font-semibold tracking-tight ${toneClass}`}>{value}</p>
            {sub && <p className="mt-1 text-xs text-slate-500">{sub}</p>}
        </div>
    );
}

export function SectionCard({
    title,
    subtitle,
    action,
    children,
}: {
    title: string;
    subtitle?: string;
    action?: ReactNode;
    children: ReactNode;
}) {
    return (
        <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition-colors sm:p-6">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 className="text-base font-semibold text-slate-900">{title}</h2>
                    {subtitle && <p className="mt-0.5 text-sm text-slate-500">{subtitle}</p>}
                </div>
                {action}
            </div>
            <div className="mt-5">{children}</div>
        </section>
    );
}

export function StatusPill({
    label,
    variant = 'slate',
}: {
    label: string;
    variant?: 'emerald' | 'amber' | 'rose' | 'sky' | 'slate';
}) {
    const styles = {
        emerald: 'bg-emerald-100 text-emerald-800',
        amber: 'bg-amber-100 text-amber-800',
        rose: 'bg-rose-100 text-rose-800',
        sky: 'bg-sky-100 text-sky-800',
        slate: 'bg-slate-100 text-slate-700',
    }[variant];

    return (
        <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${styles}`}>
            {label}
        </span>
    );
}

export function EmptyState({ message }: { message: string }) {
    return (
        <div className="rounded-xl border border-dashed border-slate-200 bg-slate-50/70 px-4 py-8 text-center text-sm text-slate-500">
            {message}
        </div>
    );
}
