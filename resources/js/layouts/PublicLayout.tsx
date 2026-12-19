import { Form, Head, Link, usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import type { SharedProps } from '../types/app';

declare global {
    interface Window {
        fbq?: (...args: unknown[]) => void;
    }
}

export function trackPublicMetaEvent(eventName: 'Contact' | 'Lead', params?: Record<string, string>) {
    if (typeof window !== 'undefined' && typeof window.fbq === 'function') {
        window.fbq('track', eventName, params ?? {});
    }
}

type Props = {
    description: string;
    canonicalPath?: string;
    canonicalUrl?: string;
    appName?: string;
    year?: number;
    whatsappNumber?: string;
    children: (ctx: { openDemo: (plan?: string) => void }) => ReactNode;
};

const NAV_LINKS = [
    { label: 'Inicio', href: '/' },
    { label: 'Especialidades', href: '/especialidades' },
    { label: 'Planes', href: '/planes' },
    { label: 'Seguridad NOM-024', href: '/seguridad-nom024' },
    { label: 'Directorio Médico', href: '/directorio' },
];

export default function PublicLayout({
    description,
    canonicalPath = '',
    canonicalUrl = 'https://omnia.clinical',
    appName = 'Omnia Clinical',
    year = new Date().getFullYear(),
    whatsappNumber = '529618093679',
    children,
}: Props) {
    const page = usePage<SharedProps>();
    const isAuthenticated = Boolean(page.props.auth?.user);
    const currentUrl = page.url ?? '/';
    const [demoModalOpen, setDemoModalOpen] = useState(false);
    const [selectedPlan, setSelectedPlan] = useState('Clínica');

    const openDemo = (plan?: string) => {
        if (plan) setSelectedPlan(plan);
        setDemoModalOpen(true);
    };

    const whatsappHref = `https://wa.me/${whatsappNumber}?text=${encodeURIComponent(
        'Hola, quiero información y una demo de Omnia Clinical.',
    )}`;
    const fullCanonical = `${canonicalUrl.replace(/\/+$/, '')}${canonicalPath}`;

    return (
        <div className="min-h-screen flex flex-col bg-[#F8FAFC] text-slate-900 overflow-x-hidden">
            {/* The <title> comes from the server (head.Merge in the Go handler). */}
            <Head>
                <meta name="description" content={description} />
                <meta name="theme-color" content="#172554" />
                <link rel="canonical" href={fullCanonical} />
                <link rel="icon" type="image/svg+xml" href="/images/omnia-mark.svg" />
            </Head>

            <header className="sticky top-0 z-40 bg-white/95 backdrop-blur-md border-b border-slate-200/80 shadow-xs">
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 flex items-center justify-between gap-4">
                    <Link href="/" className="flex items-center gap-3 rounded-xl px-1">
                        <img
                            src="/images/omnia-mark.svg"
                            alt={appName}
                            className="size-9 rounded-xl shadow-xs shrink-0"
                        />
                        <span>
                            <span className="block text-base sm:text-lg font-bold tracking-tight text-[#0F172A]">
                                Omnia <span className="font-normal text-[#0284C7]">Clinical</span>
                            </span>
                            <span className="block text-[10px] font-semibold text-slate-500 leading-none">
                                ECE NOM-024 · SaaS &amp; On-Premise
                            </span>
                        </span>
                    </Link>

                    <nav aria-label="Navegación principal" className="hidden lg:flex items-center gap-6 text-sm font-semibold text-slate-700">
                        {NAV_LINKS.map((item) => {
                            const active =
                                item.href === '/' ? currentUrl === '/' : currentUrl.startsWith(item.href);
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    className={`transition ${
                                        active
                                            ? 'text-[#0F766E] underline decoration-2 underline-offset-8'
                                            : 'hover:text-[#172554]'
                                    }`}
                                >
                                    {item.label}
                                </Link>
                            );
                        })}
                    </nav>

                    <div className="flex items-center gap-2.5">
                        <button
                            type="button"
                            onClick={() => openDemo()}
                            className="hidden sm:inline-flex items-center px-4 py-2 rounded-full border border-[#172554]/20 text-xs font-bold text-[#172554] hover:bg-slate-100 transition"
                        >
                            Solicitar Demo
                        </button>
                        {isAuthenticated ? (
                            <Link
                                href="/dashboard"
                                className="inline-flex items-center px-4 py-2 rounded-full font-bold text-xs text-white bg-teal-700 hover:bg-teal-800 transition shadow-sm"
                            >
                                Mi Panel
                            </Link>
                        ) : (
                            <Link
                                href="/login"
                                className="inline-flex items-center px-4 py-2 rounded-full font-bold text-xs text-white bg-[#172554] hover:bg-blue-900 transition shadow-sm"
                            >
                                Iniciar Sesión
                            </Link>
                        )}
                    </div>
                </div>
            </header>

            <main className="flex-1">{children({ openDemo })}</main>

            <footer className="border-t border-slate-200 bg-white py-12 px-4 sm:px-6 lg:px-8">
                <div className="max-w-7xl mx-auto grid gap-8 sm:grid-cols-2 lg:grid-cols-4 text-xs text-slate-600">
                    <div>
                        <div className="text-sm font-extrabold text-[#172554]">{appName}</div>
                        <p className="mt-2 leading-relaxed">
                            Expediente Clínico Electrónico construido apegado a las NOM-004 y NOM-024, WhatsApp oficial
                            con opt-in, receta electrónica con QR, CFDI 4.0 y operación hospitalaria SaaS u On-Premise.
                        </p>
                    </div>
                    <div>
                        <div className="font-bold text-slate-900 uppercase tracking-wide text-[11px]">Plataforma</div>
                        <ul className="mt-2.5 space-y-1.5">
                            <li><Link href="/especialidades" className="hover:text-[#172554]">13 Plantillas NOM</Link></li>
                            <li><Link href="/planes" className="hover:text-[#172554]">Planes SaaS y On-Premise</Link></li>
                            <li><Link href="/seguridad-nom024" className="hover:text-[#172554]">Seguridad RLS y NOM-024</Link></li>
                            <li><Link href="/directorio" className="hover:text-[#172554]">Directorio Médico</Link></li>
                        </ul>
                    </div>
                    <div>
                        <div className="font-bold text-slate-900 uppercase tracking-wide text-[11px]">Legal y Cumplimiento</div>
                        <ul className="mt-2.5 space-y-1.5">
                            <li><Link href="/terminos" className="hover:text-[#172554]">Términos y Condiciones</Link></li>
                            <li><Link href="/privacidad" className="hover:text-[#172554]">Aviso de Privacidad (LFPDPPP)</Link></li>
                        </ul>
                    </div>
                    <div>
                        <div className="font-bold text-slate-900 uppercase tracking-wide text-[11px]">Contacto Comercial</div>
                        <p className="mt-2.5">Atención a consultorios, clínicas y hospitales en todo México.</p>
                        <button
                            type="button"
                            onClick={() => openDemo()}
                            className="mt-3 rounded-lg bg-[#0F766E] px-3.5 py-2 text-xs font-bold text-white hover:bg-teal-800"
                        >
                            Agendar demostración →
                        </button>
                    </div>
                </div>
                <div className="max-w-7xl mx-auto mt-8 pt-6 border-t border-slate-100 text-[11px] text-slate-500 flex flex-wrap justify-between gap-2">
                    <span>&copy; {year} {appName} · Hexalux. Todos los derechos reservados.</span>
                    <span>NOM-004 · NOM-024 · NOM-005-SSA-2026 · NOM-007-SSA2-2016 · CFDI 4.0</span>
                </div>
            </footer>

            <a
                href={whatsappHref}
                target="_blank"
                rel="noreferrer"
                aria-label="Contactar por WhatsApp"
                onClick={() => trackPublicMetaEvent('Contact', { content_name: 'WhatsApp Flotante', channel: 'whatsapp' })}
                className="fixed bottom-5 right-5 z-40 inline-flex items-center gap-2 rounded-full bg-emerald-600 px-4 py-3 text-xs font-bold text-white shadow-lg hover:bg-emerald-700 transition"
            >
                <span>WhatsApp</span>
            </a>

            {demoModalOpen && (
                <div
                    role="dialog"
                    aria-modal="true"
                    aria-labelledby="demo-modal-title"
                    onKeyDown={(e) => {
                        if (e.key === 'Escape') setDemoModalOpen(false);
                    }}
                    className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4"
                >
                    <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-2xl space-y-4">
                        <div className="flex items-start justify-between gap-2">
                            <div>
                                <h3 id="demo-modal-title" className="text-lg font-bold text-[#172554]">
                                    Solicitar Demo de {appName}
                                </h3>
                                <p className="text-xs text-slate-500 mt-0.5">
                                    Plan de interés: <strong>{selectedPlan}</strong>
                                </p>
                            </div>
                            <button
                                type="button"
                                aria-label="Cerrar ventana"
                                onClick={() => setDemoModalOpen(false)}
                                className="text-slate-400 hover:text-slate-600 text-sm"
                            >
                                ✕
                            </button>
                        </div>
                        <Form
                            action="/solicitar-demo"
                            method="post"
                            onSuccess={() => {
                                trackPublicMetaEvent('Lead', { content_name: 'Solicitar Demo', plan: selectedPlan });
                                setDemoModalOpen(false);
                            }}
                            className="space-y-3"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input type="hidden" name="plan" value={selectedPlan} />
                                    <div>
                                        <input
                                            name="name"
                                            required
                                            autoFocus
                                            maxLength={140}
                                            placeholder="Tu nombre completo"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        {errors.name && <p className="mt-1 text-xs text-rose-600">{errors.name}</p>}
                                    </div>
                                    <div>
                                        <input
                                            name="clinic_name"
                                            required
                                            maxLength={140}
                                            placeholder="Nombre del consultorio, clínica u hospital"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        {errors.clinic_name && (
                                            <p className="mt-1 text-xs text-rose-600">{errors.clinic_name}</p>
                                        )}
                                    </div>
                                    <div>
                                        <input
                                            name="email"
                                            type="email"
                                            required
                                            maxLength={180}
                                            placeholder="Correo electrónico"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        {errors.email && <p className="mt-1 text-xs text-rose-600">{errors.email}</p>}
                                    </div>
                                    <div>
                                        <input
                                            name="phone"
                                            required
                                            maxLength={32}
                                            placeholder="WhatsApp / Teléfono"
                                            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        {errors.phone && <p className="mt-1 text-xs text-rose-600">{errors.phone}</p>}
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-xl bg-[#172554] px-4 py-2.5 text-sm font-bold text-white hover:bg-blue-900 disabled:opacity-60"
                                    >
                                        {processing ? 'Enviando...' : 'Solicitar Demo Personalizada'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
        </div>
    );
}
