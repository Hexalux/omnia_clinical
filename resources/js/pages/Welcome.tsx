import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SharedProps } from '../types/app';

declare global {
    interface Window {
        fbq?: (...args: unknown[]) => void;
    }
}

type WelcomeProps = {
    appName: string;
    canonicalUrl: string;
    year: number;
    whatsappNumber?: string;
};

function trackMetaEvent(eventName: 'Contact' | 'Lead', params?: Record<string, string>) {
    if (typeof window !== 'undefined' && typeof window.fbq === 'function') {
        window.fbq('track', eventName, params ?? {});
    }
}

const SEO_TITLE = 'Omnia Clinical | ERP Médico, ECE NOM-024 y CFDI 4.0 en México';
const SEO_DESCRIPTION =
    'ERP médico multi-tenant en México: Expediente Clínico Electrónico construido apegado a las NOM-004 y NOM-024, agenda, farmacia FEFO, urgencias, hospitalización y CFDI 4.0.';

const FAQS = [
    {
        question: '¿Omnia Clinical sigue los lineamientos de NOM-004 y NOM-024-SSA3-2012?',
        answer: 'Sí. El sistema está diseñado conforme a la NOM-004-SSA3-2012 para el expediente clínico único cronológico y la NOM-024-SSA3-2012 con firma de integridad SHA-256, catálogos oficiales DGIS/CIE-10/CIE-9-MC/CLUES e intercambio GIIS y FHIR R4.',
    },
    {
        question: '¿Cómo protege la información clínica entre múltiples clínicas o sucursales?',
        answer: 'Cada clínica opera aislada mediante Row-Level Security (RLS) forzado en PostgreSQL 17, verificación en dos pasos (MFA TOTP), auditoría síncrona de lecturas y control estricto contra extracción masiva de datos.',
    },
    {
        question: '¿Sirve tanto para consultorios privados como para hospitales con urgencias y quirófanos?',
        answer: 'Sí. La arquitectura modular habilita paquetes desde consultorios individuales (agenda, expediente, receta electrónica y caja) hasta infraestructura hospitalaria con triage Manchester, camas, kárdex de enfermería, quirófanos, farmacia FEFO, laboratorio e imagenología.',
    },
    {
        question: '¿Incluye facturación electrónica CFDI 4.0 y control administrativo?',
        answer: 'Sí. Cuenta con cobros en caja, liquidación de honorarios médicos, cuenta hospitalaria desglosada, CFDI 4.0 con complementos de pago, compras por almacén (CEDIS/Matriz), recursos humanos, reloj checador LFT 2027 y nómina fiscal.',
    },
];

const MODULES = [
    {
        title: 'Expediente Clínico (ECE)',
        description:
            'Historia clínica cronológica única, notas médicas versionadas e inmutables, diagnósticos CIE-10, firma electrónica SHA-256 / e.firma y receta con folio QR.',
        badgeBg: 'bg-blue-50 text-[#172554]',
        icon: (
            <svg className="size-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M9 12h6m-3-3v6m5 5H7a2 2 0 01-2-2V6a2 2 0 012-2h7l5 5v9a2 2 0 01-2 2z" />
            </svg>
        ),
    },
    {
        title: 'Agenda, Consultorios y Prospectos',
        description:
            'Control de agendas por médico, consultorios y salas SPA sin traslapes, sala de espera en tiempo real y citas para prospectos con conversión directa a expediente.',
        badgeBg: 'bg-teal-50 text-teal-800',
        icon: (
            <svg className="size-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
        ),
    },
    {
        title: 'Farmacia FEFO, CEDIS y Compras',
        description:
            'Kardex inmutable con caducidades FEFO, trazabilidad de insumos por área, proveedores y órdenes de compra vinculadas a Matriz o CEDIS por rol.',
        badgeBg: 'bg-emerald-50 text-emerald-800',
        icon: (
            <svg className="size-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m3.75 9v6m3-3H9m1.5-12H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
            </svg>
        ),
    },
    {
        title: 'Urgencias, Hospitalización y Quirófanos',
        description:
            'Triage Manchester con metas SLA, censo de camas, kárdex de enfermería MAR, balance hídrico, checklist quirúrgico OMS y epicrisis imprimible.',
        badgeBg: 'bg-rose-50 text-rose-800',
        icon: (
            <svg className="size-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M3 13h2l2-5 4 10 3-7 2 2h5" />
            </svg>
        ),
    },
    {
        title: 'Laboratorio e Imagenología',
        description:
            'Catálogo de estudios propio y de maquila externa, custodia de muestras con etiquetas QR, resultados inmutables y bandeja de informes radiológicos.',
        badgeBg: 'bg-indigo-50 text-indigo-800',
        icon: (
            <svg className="size-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M9.75 3.104v5.714a2.25 2.25 0 01-.659 1.591L5 14.5M9.75 3.104c-.251.023-.501.05-.75.082m.75-.082a24.301 24.301 0 014.5 0m0 0v5.714c0 .597.237 1.17.659 1.591L19.8 15.3M14.25 3.104c.251.023.501.05.75.082M19.8 15.3l-1.57.393A9.065 9.065 0 0112 15a9.065 9.065 0 00-6.23.693L5 14.5m14.8.8l1.402 1.402c1.232 1.232.65 3.318-1.067 3.611A48.309 48.309 0 0112 21c-2.773 0-5.491-.235-8.135-.687-1.718-.293-2.3-2.379-1.067-3.61L5 14.5" />
            </svg>
        ),
    },
    {
        title: 'Cotizador, Caja y Facturación CFDI 4.0',
        description:
            'Cotizaciones de paquetes con protocolo de sesiones e insumos, cobros en POS, liquidación de honorarios médicos, cuenta hospitalaria y timbrado CFDI 4.0.',
        badgeBg: 'bg-amber-50 text-amber-800',
        icon: (
            <svg className="size-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M12 6v12m-3-2.818l.879.659c1.171.879 3.07.879 4.242 0 1.172-.879 1.172-2.303 0-3.182C13.536 12.219 12.768 12 12 12c-.725 0-1.45-.22-2.003-.659-1.106-.879-1.106-2.303 0-3.182s2.9-.879 4.006 0l.415.33M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
        ),
    },
];

export default function Welcome({
    appName = 'Omnia Clinical',
    canonicalUrl,
    year,
    whatsappNumber = '529618093679',
}: WelcomeProps) {
    const { props } = usePage<SharedProps>();
    const isAuthenticated = Boolean(props.auth?.user);
    const statusMessage = typeof props.status === 'string' && props.status ? props.status : null;
    const [demoModalOpen, setDemoModalOpen] = useState(false);
    const [selectedPlan, setSelectedPlan] = useState('Consultorio Integral');
    const [billing, setBilling] = useState<'mensual' | 'anual'>('anual');

    const whatsappHref = `https://wa.me/${whatsappNumber}?text=${encodeURIComponent(
        'Hola, me interesa conocer Omnia Clinical y agendar una demostración para mi clínica.',
    )}`;

    const schemaGraph = {
        '@context': 'https://schema.org',
        '@graph': [
            {
                '@type': 'Organization',
                '@id': `${canonicalUrl}/#organization`,
                name: appName,
                url: canonicalUrl,
                logo: { '@type': 'ImageObject', url: `${canonicalUrl}/images/omnia-mark.svg` },
                areaServed: { '@type': 'Country', name: 'Mexico' },
            },
            {
                '@type': 'WebSite',
                '@id': `${canonicalUrl}/#website`,
                url: canonicalUrl,
                name: appName,
                inLanguage: 'es-MX',
                publisher: { '@id': `${canonicalUrl}/#organization` },
            },
            {
                '@type': 'SoftwareApplication',
                name: appName,
                applicationCategory: 'BusinessApplication',
                applicationSubCategory: 'Medical ERP & Electronic Health Record',
                operatingSystem: 'Web',
                inLanguage: 'es-MX',
                description: SEO_DESCRIPTION,
                publisher: { '@id': `${canonicalUrl}/#organization` },
            },
            {
                '@type': 'FAQPage',
                mainEntity: FAQS.map((item) => ({
                    '@type': 'Question',
                    name: item.question,
                    acceptedAnswer: { '@type': 'Answer', text: item.answer },
                })),
            },
        ],
    };

    return (
        <div className="min-h-screen flex flex-col bg-slate-50 text-slate-900 relative overflow-x-hidden scroll-smooth">
            {/* The <title> comes from the server (head.Merge in the Go handler). */}
            <Head>
                <meta name="description" content={SEO_DESCRIPTION} />
                <meta name="robots" content="index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1" />
                <meta name="theme-color" content="#172554" />
                <link rel="canonical" href={canonicalUrl} />
                <link rel="icon" type="image/svg+xml" href="/images/omnia-mark.svg" />
                <meta property="og:type" content="website" />
                <meta property="og:locale" content="es_MX" />
                <meta property="og:site_name" content={appName} />
                <meta property="og:url" content={canonicalUrl} />
                <meta property="og:title" content={SEO_TITLE} />
                <meta property="og:description" content={SEO_DESCRIPTION} />
                <meta property="og:image" content={`${canonicalUrl}/images/hospital_bg.png`} />
                <meta name="twitter:card" content="summary_large_image" />
                <meta name="twitter:title" content={SEO_TITLE} />
                <meta name="twitter:description" content={SEO_DESCRIPTION} />
                <meta name="twitter:image" content={`${canonicalUrl}/images/hospital_bg.png`} />
            </Head>

            <script
                type="application/ld+json"
                dangerouslySetInnerHTML={{ __html: JSON.stringify(schemaGraph) }}
            />

            <div
                className="pointer-events-none fixed inset-0 -z-10 bg-gradient-to-br from-white via-slate-50 to-blue-50/70"
                aria-hidden="true"
            />

            {/* Navbar principal */}
            <header className="sticky top-0 z-40 bg-white/95 backdrop-blur-md border-b border-slate-200/80 shadow-xs">
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 flex items-center justify-between gap-4">
                    <Link
                        href="/"
                        className="flex items-center gap-3 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500 rounded-xl px-1"
                    >
                        <img
                            src="/images/omnia-mark.svg"
                            alt="Omnia Clinical"
                            className="size-10 rounded-xl shadow-xs shrink-0"
                        />
                        <span>
                            <span className="block text-lg sm:text-xl font-bold tracking-tight text-[#0F172A]">
                                Omnia <span className="font-normal text-[#0284C7]">Clinical</span>
                            </span>
                            <span className="block text-xs font-semibold text-slate-500 leading-none">
                                ERP Clínico y Hospitalario
                            </span>
                        </span>
                    </Link>

                    <nav aria-label="Navegación principal" className="hidden md:flex items-center gap-6 text-sm font-semibold text-slate-700">
                        <Link href="/especialidades" className="hover:text-[#172554] transition">Especialidades NOM</Link>
                        <Link href="/planes" className="hover:text-[#172554] transition">Planes</Link>
                        <Link href="/seguridad-nom024" className="hover:text-[#172554] transition">Seguridad NOM-024</Link>
                        <Link href="/directorio" className="text-teal-700 hover:text-teal-900 transition">Directorio Médico</Link>
                        <a href="#faq" className="hover:text-[#172554] transition">FAQ</a>
                    </nav>

                    <div className="flex items-center gap-3">
                        {isAuthenticated ? (
                            <Link
                                href="/dashboard"
                                className="inline-flex items-center min-h-[44px] px-5 py-2.5 rounded-full font-bold text-xs sm:text-sm text-white uppercase tracking-wider bg-teal-700 hover:bg-teal-800 transition shadow-md"
                            >
                                Mi Panel
                            </Link>
                        ) : (
                            <Link
                                href="/login"
                                className="inline-flex items-center min-h-[44px] px-5 py-2.5 rounded-full font-bold text-xs sm:text-sm text-white uppercase tracking-wider bg-[#172554] hover:bg-blue-900 transition shadow-md"
                            >
                                Iniciar Sesión
                            </Link>
                        )}
                    </div>
                </div>
            </header>

            <main className="flex-1">
                {/* HERO */}
                <section className="relative py-16 sm:py-24 px-4 sm:px-6 lg:px-8 border-b border-slate-200/70">
                    <div className="max-w-5xl mx-auto text-center space-y-8">
                        <div className="inline-flex items-center gap-2 bg-blue-50 border border-blue-200 px-4 py-2 rounded-full text-xs sm:text-sm font-bold text-[#172554] shadow-xs">
                            <span className="size-2 rounded-full bg-teal-600" aria-hidden="true" />
                            <span>Diseñado con los requisitos de NOM-004, NOM-024-SSA3-2012 y CFDI 4.0 como guía</span>
                        </div>

                        <h1 className="text-4xl sm:text-6xl font-extrabold tracking-tight text-[#172554] leading-tight">
                            ERP Médico y Expediente Clínico Electrónico
                            <span className="block mt-2 text-transparent bg-clip-text bg-gradient-to-r from-[#172554] to-teal-700">
                                para Clínicas y Hospitales en México
                            </span>
                        </h1>

                        <p className="text-base sm:text-xl text-slate-600 max-w-3xl mx-auto font-medium leading-relaxed">
                            Unifica en una plataforma multi-tenant el Expediente Clínico Electrónico versionado, agenda de citas,
                            farmacia FEFO por lote, compras, urgencias, hospitalización, quirófanos, laboratorio, nómina fiscal y facturación CFDI 4.0.
                        </p>

                        {statusMessage && (
                            <div className="mx-auto max-w-xl rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm font-semibold text-emerald-800">
                                {statusMessage}
                            </div>
                        )}

                        <div className="flex flex-wrap items-center justify-center gap-3 pt-2">
                            <button
                                type="button"
                                onClick={() => setDemoModalOpen(true)}
                                className="inline-flex items-center justify-center min-h-[48px] px-8 py-3.5 text-base font-bold rounded-full text-white bg-[#172554] hover:bg-blue-900 transition shadow-lg cursor-pointer"
                            >
                                Solicitar Demo Gratis →
                            </button>
                            <a
                                href={whatsappHref}
                                target="_blank"
                                rel="noreferrer"
                                onClick={() =>
                                    trackMetaEvent('Contact', {
                                        content_name: 'WhatsApp Hero',
                                        channel: 'whatsapp',
                                    })
                                }
                                className="inline-flex items-center justify-center gap-2 min-h-[48px] px-7 py-3.5 text-base font-bold rounded-full text-white bg-emerald-600 hover:bg-emerald-700 transition shadow-md"
                            >
                                Contactar por WhatsApp
                            </a>
                            <Link
                                href={isAuthenticated ? '/dashboard' : '/login'}
                                className="inline-flex items-center justify-center min-h-[48px] px-6 py-3.5 text-sm font-bold rounded-full text-[#172554] bg-white border border-slate-300 hover:bg-slate-100 transition shadow-xs"
                            >
                                {isAuthenticated ? 'Ir a Mi Panel' : 'Iniciar Sesión'}
                            </Link>
                        </div>

                        <dl className="grid grid-cols-2 md:grid-cols-4 gap-4 pt-8 text-left max-w-4xl mx-auto">
                            <div className="rounded-2xl bg-white border border-slate-200 p-4 shadow-xs">
                                <dt className="text-xs font-bold uppercase text-slate-600">Normatividad ECE</dt>
                                <dd className="text-base font-extrabold text-[#172554] mt-1">NOM-004 y NOM-024</dd>
                            </div>
                            <div className="rounded-2xl bg-white border border-slate-200 p-4 shadow-xs">
                                <dt className="text-xs font-bold uppercase text-slate-600">Intercambio Nacional</dt>
                                <dd className="text-base font-extrabold text-[#172554] mt-1">8 Guías GIIS / DGIS</dd>
                            </div>
                            <div className="rounded-2xl bg-white border border-slate-200 p-4 shadow-xs">
                                <dt className="text-xs font-bold uppercase text-slate-600">Aislamiento BD</dt>
                                <dd className="text-base font-extrabold text-teal-800 mt-1">PostgreSQL RLS Real</dd>
                            </div>
                            <div className="rounded-2xl bg-white border border-slate-200 p-4 shadow-xs">
                                <dt className="text-xs font-bold uppercase text-slate-600">Operación Fiscal</dt>
                                <dd className="text-base font-extrabold text-[#172554] mt-1">CFDI 4.0 + REP 2.0</dd>
                            </div>
                        </dl>
                    </div>
                </section>

                {/* MÓDULOS CLÍNICOS Y HOSPITALARIOS */}
                <section id="modulos" aria-labelledby="heading-modulos" className="py-16 sm:py-20 px-4 sm:px-6 lg:px-8 max-w-7xl mx-auto">
                    <div className="text-center max-w-3xl mx-auto mb-12 space-y-3">
                        <h2 id="heading-modulos" className="text-3xl sm:text-4xl font-extrabold text-[#172554] tracking-tight">
                            Módulos clínicos y hospitalarios integrados en una sola plataforma
                        </h2>
                        <p className="text-slate-600 text-base sm:text-lg">
                            Activa únicamente lo que tu práctica necesita hoy y escala hacia hospitalización completa sin migrar de sistema.
                        </p>
                    </div>

                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                        {MODULES.map((mod) => (
                            <article
                                key={mod.title}
                                className="p-7 rounded-3xl bg-white border border-slate-200/80 shadow-xs hover:shadow-md transition"
                            >
                                <div className={`size-12 rounded-2xl flex items-center justify-center mb-5 ${mod.badgeBg}`}>
                                    {mod.icon}
                                </div>
                                <h3 className="text-xl font-bold text-[#172554] mb-2">{mod.title}</h3>
                                <p className="text-sm text-slate-600 leading-relaxed">{mod.description}</p>
                            </article>
                        ))}
                    </div>
                </section>

                {/* CUMPLIMIENTO NORMATIVO Y FISCAL */}
                <section id="cumplimiento" aria-labelledby="heading-cumplimiento" className="py-16 px-4 sm:px-6 lg:px-8 bg-white border-y border-slate-200">
                    <div className="max-w-7xl mx-auto grid lg:grid-cols-2 gap-10 items-center">
                        <div className="space-y-4">
                            <span className="inline-block text-xs font-extrabold uppercase tracking-wider text-teal-800 bg-teal-50 border border-teal-200 px-3 py-1 rounded-full">
                                Normatividad Mexicana en Salud
                            </span>
                            <h2 id="heading-cumplimiento" className="text-3xl font-extrabold text-[#172554] tracking-tight">
                                Diseñado conforme a la normativa sanitaria, estadística y fiscal de México
                            </h2>
                            <p className="text-slate-600 leading-relaxed">
                                Cada flujo clínico y administrativo incorpora controles estructurales que facilitan el cumplimiento documental de tu establecimiento ante revisiones internas y regulatorias.
                            </p>
                            <ul className="space-y-3 text-sm text-slate-700 pt-2">
                                <li className="flex items-start gap-3">
                                    <span className="mt-1 text-teal-700 font-bold">✓</span>
                                    <span>
                                        <strong>NOM-004 y NOM-024-SSA3-2012:</strong> expediente único cronológico con especialidad por nota, 13 catálogos nacionales DGIS/INEGI (CLUES, CIE-10, CIE-9-MC, CIF, SEPOMEX) y exportación en TXT Pipe, JSON, XML y FHIR R4.
                                    </span>
                                </li>
                                <li className="flex items-start gap-3">
                                    <span className="mt-1 text-teal-700 font-bold">✓</span>
                                    <span>
                                        <strong>Guías especializadas por rama médica:</strong> asignación editable de Salud Bucal para Odontología, Urgencias, Egresos, Detecciones, Planificación Familiar, Salud Mental y Lesiones NOM-046.
                                    </span>
                                </li>
                                <li className="flex items-start gap-3">
                                    <span className="mt-1 text-teal-700 font-bold">✓</span>
                                    <span>
                                        <strong>Gobierno, RRHH y LFT:</strong> bitácora COFEPRIS/CAPA, comités hospitalarios, nómina fiscal ISR/IMSS y registro electrónico de jornada compatible con la reforma LFT.
                                    </span>
                                </li>
                            </ul>
                        </div>

                        <div className="rounded-3xl bg-slate-50 border border-slate-200 p-6 sm:p-8 space-y-4">
                            <h3 className="text-lg font-extrabold text-[#172554]">Catálogos Maestros y Protocolos Dinámicos</h3>
                            <p className="text-sm text-slate-600">
                                Sin valores rígidos: administra especialidades médicas, unidades SAT, categorías farmacológicas ATC, tipos de servicio con receta de insumos (BOM) y reglas de sesiones por protocolo.
                            </p>
                            <div className="grid grid-cols-2 gap-3 text-xs font-bold text-slate-700 pt-2">
                                <div className="bg-white border border-slate-200 rounded-2xl p-3">Claves CLUES y DGIS</div>
                                <div className="bg-white border border-slate-200 rounded-2xl p-3">Unidades de Medida SAT</div>
                                <div className="bg-white border border-slate-200 rounded-2xl p-3">Clasificación ATC Farmacia</div>
                                <div className="bg-white border border-slate-200 rounded-2xl p-3">Recetas de Insumos BOM</div>
                            </div>
                        </div>
                    </div>
                </section>

                {/* SEGURIDAD MULTI-TENANT */}
                <section id="seguridad" aria-labelledby="heading-seguridad" className="py-16 px-4 sm:px-6 lg:px-8 max-w-7xl mx-auto">
                    <div className="rounded-3xl bg-[#172554] text-white p-8 sm:p-12 shadow-xl grid lg:grid-cols-3 gap-8 items-center">
                        <div className="lg:col-span-2 space-y-4">
                            <h2 id="heading-seguridad" className="text-2xl sm:text-3xl font-extrabold tracking-tight">
                                Arquitectura Multi-Tenant con aislamiento de datos por clínica
                            </h2>
                            <p className="text-slate-200 text-sm sm:text-base leading-relaxed">
                                Más allá de filtros de software: la base de datos PostgreSQL 17 aplica Row-Level Security (RLS) obligatorio en cada consulta clínica y financiera, reforzado con MFA TOTP, auditoría de lecturas de expedientes, perímetro por red/dispositivo y protocolo «Romper el Cristal» para emergencias médicas.
                            </p>
                        </div>
                        <div className="flex flex-col gap-3">
                            <button
                                type="button"
                                onClick={() => setDemoModalOpen(true)}
                                className="inline-flex items-center justify-center min-h-[48px] px-6 py-3 rounded-full bg-teal-600 hover:bg-teal-500 text-white font-bold text-sm transition shadow cursor-pointer"
                            >
                                Solicitar Demo Personalizada →
                            </button>
                            <a
                                href={whatsappHref}
                                target="_blank"
                                rel="noreferrer"
                                onClick={() =>
                                    trackMetaEvent('Contact', {
                                        content_name: 'WhatsApp Seguridad CTA',
                                        channel: 'whatsapp',
                                    })
                                }
                                className="inline-flex items-center justify-center min-h-[44px] px-6 py-2.5 rounded-full bg-emerald-600 hover:bg-emerald-500 text-white font-bold text-xs transition shadow"
                            >
                                Hablar por WhatsApp
                            </a>
                            <span className="text-xs text-slate-300 text-center">
                                Acceso cifrado HTTPS y protección anti-extracción
                            </span>
                        </div>
                    </div>
                </section>

                {/* ESPECIALIDADES NOM, WHATSAPP OPT-IN, RECETA QR Y PLANES SAAS / ON-PREMISE */}
                <section id="especialidades-planes" className="py-16 px-4 sm:px-6 lg:px-8 max-w-7xl mx-auto space-y-12">
                    <div className="grid gap-6 lg:grid-cols-3">
                        <div className="rounded-2xl border border-emerald-200 bg-white p-6 shadow-xs">
                            <span className="inline-block rounded-full bg-emerald-50 px-3 py-1 text-xs font-bold text-emerald-800">
                                WhatsApp Business Cloud API
                            </span>
                            <h3 className="mt-3 text-lg font-extrabold text-[#172554]">
                                Reduce ausencias con recordatorios automáticos
                            </h3>
                            <p className="mt-2 text-xs leading-relaxed text-slate-600">
                                Confirmación de cita al instante, recordatorio 24h antes por WhatsApp y correo, envío de
                                recetas y resultados con opt-in comprobable (web o QR en mostrador de recepción) y baja
                                inmediata respondiendo <strong>BAJA</strong>.
                            </p>
                        </div>
                        <div className="rounded-2xl border border-sky-200 bg-white p-6 shadow-xs">
                            <span className="inline-block rounded-full bg-sky-50 px-3 py-1 text-xs font-bold text-sky-800">
                                Receta QR + Firma Autógrafa
                            </span>
                            <h3 className="mt-3 text-lg font-extrabold text-[#172554]">
                                Recetas verificables en farmacia y expedientes con evidencia
                            </h3>
                            <p className="mt-2 text-xs leading-relaxed text-slate-600">
                                Emite recetas con código QR validable en línea, firma autógrafa digitalizada en
                                consentimientos, fotos clínicas y resultados PDF/imagenología (laboratorio propio y
                                externo) sellados con SHA-256.
                            </p>
                        </div>
                        <div className="rounded-2xl border border-indigo-200 bg-white p-6 shadow-xs">
                            <span className="inline-block rounded-full bg-indigo-50 px-3 py-1 text-xs font-bold text-indigo-800">
                                13 Plantillas NOM + Directorio Médico
                            </span>
                            <h3 className="mt-3 text-lg font-extrabold text-[#172554]">
                                Formularios por especialidad sin campos estorbosos
                            </h3>
                            <p className="mt-2 text-xs leading-relaxed text-slate-600">
                                Nutrición (NOM-008), Odontología con Odontograma FDI (NOM-013), Medicina Interna y
                                SUIVE-1, Fisioterapia, Obstetricia (NOM-007-SSA2-2016), Planificación Familiar
                                (NOM-005-SSA-2026), Pediatría, Estética con mapa facial, Psicología, Tricología,
                                Anestesiología (NOM-006), Oncología (NOM-011/041) y Hemodiálisis (NOM-003).
                            </p>
                            <Link
                                href="/directorio"
                                className="mt-3 inline-block text-xs font-bold text-teal-700 hover:underline"
                            >
                                Explorar Directorio Médico →
                            </Link>
                        </div>
                    </div>

                    <div>
                        <h2 className="text-2xl sm:text-3xl font-extrabold text-[#172554] text-center">
                            Desde consultorio individual hasta hospital On-Premise
                        </h2>
                        <p className="mt-2 text-center text-sm text-slate-600">
                            Elige facturación mensual o anual con <strong>20% de descuento</strong> (ahorras más de 2
                            meses). Médicos ilimitados en todos los planes. <strong>Cancela cuando quieras*</strong>.
                        </p>

                        <div className="mt-5 flex justify-center">
                            <div
                                role="group"
                                aria-label="Periodicidad de facturación"
                                className="inline-flex items-center rounded-full border border-slate-200 bg-white p-1 text-xs font-bold shadow-xs"
                            >
                                <button
                                    type="button"
                                    onClick={() => setBilling('mensual')}
                                    className={`rounded-full px-4 py-1.5 transition cursor-pointer ${
                                        billing === 'mensual' ? 'bg-[#172554] text-white' : 'text-slate-600 hover:text-slate-900'
                                    }`}
                                >
                                    Facturación mensual
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setBilling('anual')}
                                    className={`rounded-full px-4 py-1.5 transition cursor-pointer ${
                                        billing === 'anual' ? 'bg-teal-700 text-white' : 'text-slate-600 hover:text-slate-900'
                                    }`}
                                >
                                    Facturación anual (-20%)
                                </button>
                            </div>
                        </div>

                        <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
                            {[
                                {
                                    name: 'Consultorio Esencial',
                                    tag: 'SaaS · Directorio Médico',
                                    monthly: '$790',
                                    annualEq: '$632',
                                    annualTotal: '$7,584',
                                    saveLabel: 'Ahorras $1,896 MXN (>2 meses)',
                                    capacity: '3 usuarios · Médicos ilimitados · 1 consultorio · 2 GB',
                                    modules: [
                                        'ECE NOM-004 / NOM-024',
                                        'Agenda + Google Calendar',
                                        'Receta con QR',
                                        'WhatsApp + Mercado Pago',
                                        'Directorio Médico público',
                                    ],
                                },
                                {
                                    name: 'Consultorio Integral',
                                    tag: 'Más popular · CFDI 4.0',
                                    featured: true,
                                    monthly: '$1,690',
                                    annualEq: '$1,352',
                                    annualTotal: '$16,224',
                                    saveLabel: 'Ahorras $4,056 MXN (>2 meses)',
                                    capacity: '5 usuarios · Médicos ilimitados · 1 consultorio · 5 GB',
                                    modules: [
                                        'Todo en Esencial',
                                        'Facturación CFDI 4.0',
                                        'Farmacia FEFO y POS',
                                        'Laboratorio LOINC',
                                    ],
                                },
                                {
                                    name: 'Clínica',
                                    tag: 'SaaS Multi-Consultorio',
                                    monthly: '$4,990',
                                    annualEq: '$3,992',
                                    annualTotal: '$47,904',
                                    saveLabel: 'Ahorras $11,976 MXN (>2 meses)',
                                    capacity: '20 usuarios · Médicos ilimitados · 10 consultorios · 20 GB',
                                    modules: [
                                        'Todo en Integral',
                                        'Laboratorio e imagenología',
                                        'RRHH, Checador LFT y Nómina',
                                        'KPIs + SUIVE-1 + Respaldos',
                                    ],
                                },
                                {
                                    name: 'Hospital Completo',
                                    tag: 'SaaS Hospitalario · 14 módulos',
                                    monthly: '$14,900',
                                    annualEq: '$11,920',
                                    annualTotal: '$143,040',
                                    saveLabel: 'Ahorras $35,760 MXN (>2 meses)',
                                    capacity: '50 usuarios · 30 camas · 10 urg. · 4 quirófanos · 100 GB',
                                    modules: [
                                        'Todo en Clínica',
                                        'Hospitalización y Urgencias',
                                        'Kárdex MAR, Triage y CEyE',
                                        'Quirófanos + CEDIS + Compras',
                                    ],
                                },
                                {
                                    name: 'Corporativo On-Premise',
                                    tag: 'Servidor Propio · Mono-Tenant',
                                    monthly: 'Desde $28,000',
                                    annualEq: 'Desde $22,400',
                                    annualTotal: 'Desde $268,800',
                                    saveLabel: 'Ahorras desde $67,200 MXN (>2 meses)',
                                    capacity: 'A medida · Médicos y storage sin límite',
                                    modules: [
                                        'Los 14 módulos completos',
                                        'Instalación dedicada',
                                        'Asistente omnia:setup',
                                        'Soberanía total de datos',
                                    ],
                                },
                            ].map((p) => (
                                <div
                                    key={p.name}
                                    className={`flex flex-col justify-between rounded-2xl border bg-white p-5 shadow-xs ${
                                        p.featured ? 'border-teal-600 ring-2 ring-teal-600/20' : 'border-slate-200'
                                    }`}
                                >
                                    <div>
                                        <span className="text-xs font-bold uppercase tracking-wide text-teal-700">
                                            {p.tag}
                                        </span>
                                        <h3 className="mt-1 text-base font-extrabold text-[#172554]">{p.name}</h3>

                                        <div className="mt-3">
                                            <div className="flex items-baseline gap-1">
                                                <span className="text-2xl font-extrabold tracking-tight text-slate-900 tabular-nums">
                                                    {billing === 'anual' ? p.annualEq : p.monthly}
                                                </span>
                                                <span className="text-xs font-medium text-slate-500">MXN/mes</span>
                                            </div>
                                            {billing === 'anual' ? (
                                                <>
                                                    <div className="mt-1 inline-flex rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-bold text-emerald-800 border border-emerald-200">
                                                        {p.saveLabel}
                                                    </div>
                                                    <p className="mt-1 text-xs text-slate-500 tabular-nums">
                                                        Facturación anual: {p.annualTotal} MXN + IVA
                                                    </p>
                                                </>
                                            ) : (
                                                <p className="mt-1 text-xs font-semibold text-emerald-700">
                                                    Cancela cuando quieras* · + IVA
                                                </p>
                                            )}
                                        </div>

                                        <p className="mt-3 rounded-xl bg-slate-50 p-2.5 text-xs text-slate-700">
                                            {p.capacity}
                                        </p>

                                        <ul className="mt-3 space-y-1.5 text-xs text-slate-600">
                                            {p.modules.map((m) => (
                                                <li key={m} className="flex items-start gap-1.5">
                                                    <span className="font-bold text-teal-700">✓</span>
                                                    <span>{m}</span>
                                                </li>
                                            ))}
                                        </ul>
                                    </div>
                                    <button
                                        type="button"
                                        onClick={() => {
                                            setSelectedPlan(p.name);
                                            setDemoModalOpen(true);
                                        }}
                                        className={`mt-4 w-full rounded-xl px-3 py-2 text-xs font-bold text-white transition cursor-pointer ${
                                            p.featured
                                                ? 'bg-teal-700 hover:bg-teal-800'
                                                : 'bg-[#172554] hover:bg-blue-900'
                                        }`}
                                    >
                                        Solicitar cotización
                                    </button>
                                </div>
                            ))}
                        </div>

                        <p className="mt-5 text-center text-xs text-slate-500 max-w-4xl mx-auto leading-relaxed">
                            <strong>* Cancela cuando quieras:</strong> la cancelación puede solicitarse en cualquier
                            momento sin penalización y surtirá efecto al concluir el periodo de facturación vigente
                            previamente pagado. No aplican reembolsos proporcionales por periodos ya iniciados. Todos
                            los precios se expresan en MXN más IVA.
                        </p>
                    </div>
                </section>

                {/* PREGUNTAS FRECUENTES */}
                <section id="faq" aria-labelledby="heading-faq" className="py-16 px-4 sm:px-6 lg:px-8 max-w-4xl mx-auto">
                    <h2 id="heading-faq" className="text-2xl sm:text-3xl font-extrabold text-[#172554] text-center mb-8">
                        Preguntas frecuentes sobre Omnia Clinical
                    </h2>
                    <div className="space-y-3">
                        {FAQS.map((faq) => (
                            <details
                                key={faq.question}
                                className="group rounded-2xl bg-white border border-slate-200 p-5 shadow-xs"
                            >
                                <summary className="cursor-pointer font-bold text-[#172554] text-sm sm:text-base list-none flex items-center justify-between gap-4">
                                    <span>{faq.question}</span>
                                    <span className="text-xs text-slate-500 group-open:rotate-180 transition-transform" aria-hidden="true">
                                        ▼
                                    </span>
                                </summary>
                                <p className="mt-3 text-sm text-slate-600 leading-relaxed">{faq.answer}</p>
                            </details>
                        ))}
                    </div>
                </section>
            </main>

            {/* FOOTER COMPLETO */}
            <footer className="border-t border-slate-200 bg-white py-10 px-4 sm:px-6 lg:px-8 mt-auto">
                <div className="max-w-7xl mx-auto flex flex-col md:flex-row items-center justify-between gap-4 text-sm text-slate-600">
                    <div className="flex items-center gap-2 font-bold">
                        <span className="text-teal-700 font-mono">&lt;/&gt;</span>
                        <p>
                            Desarrollado por <span className="text-[#172554]">Manuel Antonio Tut Solorzano</span> ·{' '}
                            <span className="text-teal-800">Hexalux</span>
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-5 text-xs font-semibold text-slate-600">
                        <a href="#modulos" className="hover:text-[#172554]">Módulos</a>
                        <a href="#cumplimiento" className="hover:text-[#172554]">NOM-024</a>
                        <a href="#seguridad" className="hover:text-[#172554]">Seguridad</a>
                        <a href="#faq" className="hover:text-[#172554]">Preguntas frecuentes</a>
                        <Link href="/terminos" className="hover:text-[#172554]">Términos y Condiciones</Link>
                        <Link href="/privacidad" className="hover:text-[#172554]">Aviso de Privacidad</Link>
                        <Link href="/login" className="hover:text-[#172554]">Iniciar Sesión</Link>
                    </div>
                    <p className="text-xs text-slate-600 font-medium">
                        &copy; {year} {appName}. Todos los derechos reservados.
                    </p>
                </div>
            </footer>

            {/* BOTÓN FLOTANTE DE WHATSAPP (Evento Meta: Contact) */}
            <a
                href={whatsappHref}
                target="_blank"
                rel="noreferrer"
                aria-label="Contactar por WhatsApp"
                onClick={() =>
                    trackMetaEvent('Contact', {
                        content_name: 'WhatsApp Flotante',
                        channel: 'whatsapp',
                    })
                }
                className="fixed bottom-5 right-5 z-40 inline-flex items-center gap-2 rounded-full bg-emerald-600 px-4 py-3 text-xs font-bold text-white shadow-lg hover:bg-emerald-700 transition"
            >
                <svg className="size-5" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                    <path d="M20.52 3.48A11.86 11.86 0 0012.06 0C5.5 0 .16 5.34.16 11.9c0 2.1.55 4.14 1.59 5.95L0 24l6.33-1.66a11.86 11.86 0 005.73 1.46h.01c6.56 0 11.9-5.34 11.9-11.9 0-3.18-1.24-6.17-3.45-8.42zM12.07 21.8a9.87 9.87 0 01-5.03-1.38l-.36-.21-3.76.99 1-3.66-.24-.38a9.86 9.86 0 01-1.51-5.26c0-5.45 4.44-9.89 9.9-9.89 2.64 0 5.12 1.03 6.99 2.9a9.82 9.82 0 012.9 6.99c0 5.46-4.44 9.9-9.89 9.9zm5.42-7.4c-.3-.15-1.76-.87-2.03-.97-.27-.1-.47-.15-.67.15-.2.3-.77.97-.94 1.17-.17.2-.35.22-.65.07-.3-.15-1.25-.46-2.39-1.47-.88-.79-1.48-1.76-1.65-2.06-.17-.3-.02-.46.13-.61.13-.13.3-.35.45-.52.15-.17.2-.3.3-.5.1-.2.05-.37-.02-.52-.07-.15-.67-1.62-.92-2.22-.24-.58-.49-.5-.67-.51h-.57c-.2 0-.52.07-.8.37-.27.3-1.04 1.02-1.04 2.48 0 1.46 1.07 2.88 1.22 3.08.15.2 2.1 3.2 5.08 4.49.71.31 1.26.49 1.69.63.71.23 1.36.2 1.87.12.57-.09 1.76-.72 2.01-1.41.25-.7.25-1.29.17-1.41-.07-.12-.27-.2-.57-.35z" />
                </svg>
                <span>WhatsApp</span>
            </a>

            {/* MODAL SOLICITAR DEMO (Evento Meta: Lead) */}
            {demoModalOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4">
                    <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-2xl space-y-4">
                        <div className="flex items-start justify-between gap-2">
                            <div>
                                <h3 className="text-lg font-bold text-[#172554]">Solicitar Demo de Omnia Clinical</h3>
                                <p className="text-xs text-slate-500 mt-0.5">
                                    Déjanos tus datos y coordinamos una demostración en vivo para tu clínica u hospital.
                                </p>
                            </div>
                            <button
                                type="button"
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
                                trackMetaEvent('Lead', {
                                    content_name: 'Solicitar Demo Omnia Clinical',
                                    plan: selectedPlan,
                                });
                                setDemoModalOpen(false);
                            }}
                            className="space-y-3"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Nombre completo *
                                        </label>
                                        <input
                                            name="name"
                                            required
                                            placeholder="Dr. / Lic. Nombre Apellido"
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        {errors.name && <p className="mt-1 text-xs text-rose-600">{errors.name}</p>}
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Clínica, consultorio u hospital *
                                        </label>
                                        <input
                                            name="clinic_name"
                                            required
                                            placeholder="Ej. Clínica Médica del Sur"
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        {errors.clinic_name && (
                                            <p className="mt-1 text-xs text-rose-600">{errors.clinic_name}</p>
                                        )}
                                    </div>
                                    <div className="grid grid-cols-2 gap-3">
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Correo electrónico *
                                            </label>
                                            <input
                                                name="email"
                                                type="email"
                                                required
                                                placeholder="correo@clinica.mx"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                            {errors.email && (
                                                <p className="mt-1 text-xs text-rose-600">{errors.email}</p>
                                            )}
                                        </div>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Teléfono / WhatsApp
                                            </label>
                                            <input
                                                name="phone"
                                                placeholder="961 123 4567"
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Plan de interés
                                        </label>
                                        <select
                                            name="plan"
                                            value={selectedPlan}
                                            onChange={(e) => setSelectedPlan(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="Consultorio Esencial">Consultorio Esencial</option>
                                            <option value="Consultorio Integral">Consultorio Integral</option>
                                            <option value="Clínica">Clínica</option>
                                            <option value="Hospital Completo">Hospital Completo</option>
                                            <option value="Corporativo On-Premise">Corporativo On-Premise</option>
                                        </select>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-semibold text-slate-700">
                                            Comentarios (opcional)
                                        </label>
                                        <textarea
                                            name="notes"
                                            rows={2}
                                            placeholder="Número aproximado de médicos, consultorios o camas..."
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div className="flex justify-end gap-2 pt-2">
                                        <button
                                            type="button"
                                            onClick={() => setDemoModalOpen(false)}
                                            className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-semibold text-slate-700"
                                        >
                                            Cancelar
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-[#172554] px-5 py-2 text-xs font-bold text-white hover:bg-blue-900 disabled:opacity-60"
                                        >
                                            {processing ? 'Enviando...' : 'Enviar solicitud de demo'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
        </div>
    );
}
