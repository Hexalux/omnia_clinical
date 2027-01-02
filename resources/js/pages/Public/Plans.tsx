import { useState } from 'react';
import PublicLayout from '../../layouts/PublicLayout';

type PlanRow = {
    slug: string;
    nombre: string;
    tag: string;
    monthlyPrice: string;
    annualPrice: string;
    annualMonthlyEq: string;
    annualSavings: string;
    users: string;
    doctors: string;
    consultorios: string;
    storage: string;
    directory: boolean;
    highlights: string[];
    featured?: boolean;
};

const PLANS: PlanRow[] = [
    {
        slug: 'consultorio-esencial',
        nombre: 'Consultorio Esencial',
        tag: 'SaaS · Incluye Directorio Médico',
        monthlyPrice: '$790 MXN/mes',
        annualPrice: '$7,584 MXN/año',
        annualMonthlyEq: '$632 MXN/mes (-20% contado)',
        annualSavings: 'Ahorras $1,896 MXN (>2 meses)',
        users: 'Hasta 3 usuarios activos',
        doctors: 'Médicos ilimitados',
        consultorios: '1 consultorio',
        storage: '2 GB adjuntos',
        directory: true,
        highlights: [
            'ECE NOM-004 / NOM-024 + Receta con QR',
            'Agenda visual + Google Calendar bidireccional',
            'Avisos y confirmaciones por WhatsApp',
            'Integración con Mercado Pago',
            'Caja y Directorio Médico público',
        ],
    },
    {
        slug: 'consultorio-integral',
        nombre: 'Consultorio Integral',
        tag: 'Más popular · CFDI 4.0 incluido',
        monthlyPrice: '$1,690 MXN/mes',
        annualPrice: '$16,224 MXN/año',
        annualMonthlyEq: '$1,352 MXN/mes (-20% contado)',
        annualSavings: 'Ahorras $4,056 MXN (>2 meses)',
        users: 'Hasta 5 usuarios activos',
        doctors: 'Médicos ilimitados',
        consultorios: '1 consultorio',
        storage: '5 GB adjuntos',
        directory: true,
        featured: true,
        highlights: [
            'Todo en Esencial (WhatsApp + Mercado Pago)',
            'Facturación CFDI 4.0 incluida en el plan',
            'Farmacia FEFO y Punto de Venta (POS)',
            'Laboratorio e interoperabilidad',
        ],
    },
    {
        slug: 'clinica',
        nombre: 'Clínica',
        tag: 'SaaS Multi-Consultorio',
        monthlyPrice: '$4,990 MXN/mes',
        annualPrice: '$47,904 MXN/año',
        annualMonthlyEq: '$3,992 MXN/mes (-20% contado)',
        annualSavings: 'Ahorras $11,976 MXN (>2 meses)',
        users: 'Hasta 20 usuarios activos',
        doctors: 'Médicos ilimitados',
        consultorios: 'Hasta 10 consultorios',
        storage: '20 GB adjuntos',
        directory: false,
        highlights: [
            'Todo en Integral (CFDI 4.0 + WhatsApp + Mercado Pago)',
            'Laboratorio e imagenología completos',
            'RRHH, Checador LFT y Nómina',
            'Indicadores KPIs + SUIVE-1 + Respaldo',
            'Compatible con add-ons de camas y quirófanos',
        ],
    },
    {
        slug: 'hospital-completo',
        nombre: 'Hospital Completo',
        tag: 'SaaS Hospitalario (14 módulos)',
        monthlyPrice: '$14,900 MXN/mes',
        annualPrice: '$143,040 MXN/año',
        annualMonthlyEq: '$11,920 MXN/mes (-20% contado)',
        annualSavings: 'Ahorras $35,760 MXN (>2 meses)',
        users: 'Hasta 50 usuarios activos',
        doctors: 'Médicos ilimitados',
        consultorios: 'Hasta 20 consultorios',
        storage: '100 GB adjuntos',
        directory: false,
        highlights: [
            '30 camas hosp. + 10 urgencias (adultos/pediatría) + 4 quirófanos',
            'CFDI 4.0, WhatsApp y Mercado Pago incluidos',
            'Kárdex MAR, Triage Manchester y CEYE',
            'Farmacia FEFO + CEDIS + Compras',
            'Soporte autorizado Zero-Trust',
        ],
    },
    {
        slug: 'corporativo-on-premise',
        nombre: 'Corporativo On-Premise',
        tag: 'Servidor Propio · Mono-Tenant',
        monthlyPrice: 'Desde $28,000 MXN/mes',
        annualPrice: 'Desde $268,800 MXN/año',
        annualMonthlyEq: 'Desde $22,400 MXN/mes (-20% contado)',
        annualSavings: 'Ahorras desde $67,200 MXN (>2 meses)',
        users: 'A medida por contrato',
        doctors: 'Médicos ilimitados',
        consultorios: 'A medida por contrato',
        storage: 'Almacenamiento sin límite',
        directory: false,
        highlights: [
            'Todos los 14 módulos + CFDI 4.0 + WhatsApp + Mercado Pago',
            'Instalación en servidor del hospital o nube privada',
            'Asistente omnia:setup + handover seguro',
            'Camas, urgencias, quirófanos y sedes a medida',
            'Soberanía total de datos',
        ],
    },
];

type AddonOption = { label: string; monthly: number };
type AddonRow = {
    key: string;
    name: string;
    description: string;
    options: AddonOption[];
};

const PLAN_BASE_MONTHLY: Record<string, number> = {
    'consultorio-esencial': 790,
    'consultorio-integral': 1690,
    clinica: 4990,
    'hospital-completo': 14900,
    'corporativo-on-premise': 28000,
};

const ADDONS: AddonRow[] = [
    {
        key: 'usuarios',
        name: 'Usuarios activos adicionales',
        description: 'Cada asiento puede ligarse a un médico o asistente (médicos ilimitados).',
        options: [
            { label: 'No', monthly: 0 },
            { label: '+1 · $190', monthly: 190 },
            { label: '+3 · $490', monthly: 490 },
            { label: '+5 · $790', monthly: 790 },
            { label: '+10 · $1,390', monthly: 1390 },
        ],
    },
    {
        key: 'sedes',
        name: 'Consultorios / Sedes',
        description: 'Sucursales clínicas adicionales con su propia clave CLUES.',
        options: [
            { label: 'No', monthly: 0 },
            { label: '+1 · $290', monthly: 290 },
            { label: '+3 · $790', monthly: 790 },
            { label: '+5 · $1,190', monthly: 1190 },
            { label: '+10 · $1,990', monthly: 1990 },
        ],
    },
    {
        key: 'camas_hosp',
        name: 'Camas de Hospitalización',
        description: 'Capacidad de estancias, enfermería y expediente por cama.',
        options: [
            { label: 'No', monthly: 0 },
            { label: '+3 · $690', monthly: 690 },
            { label: '+6 · $1,290', monthly: 1290 },
            { label: '+10 · $1,990', monthly: 1990 },
        ],
    },
    {
        key: 'camas_urg',
        name: 'Camas de Urgencias (Adultos/Pediatría)',
        description: 'Triage Manchester y seguimiento en tiempo real de urgencias.',
        options: [
            { label: 'No', monthly: 0 },
            { label: '+3 · $790', monthly: 790 },
            { label: '+6 · $1,490', monthly: 1490 },
            { label: '+10 · $2,290', monthly: 2290 },
        ],
    },
    {
        key: 'quirofanos',
        name: 'Quirófanos',
        description: 'Programación quirúrgica, equipo y control de salas.',
        options: [
            { label: 'No', monthly: 0 },
            { label: '+1 · $990', monthly: 990 },
            { label: '+3 · $2,690', monthly: 2690 },
            { label: '+5 · $3,990', monthly: 3990 },
        ],
    },
    {
        key: 'storage',
        name: 'Almacenamiento Clínico (GB)',
        description: 'Espacio extra para estudios PDF, imágenes y consentimientos.',
        options: [
            { label: 'No', monthly: 0 },
            { label: '+5 GB · $190', monthly: 190 },
            { label: '+10 GB · $340', monthly: 340 },
            { label: '+25 GB · $690', monthly: 690 },
            { label: '+50 GB · $1,190', monthly: 1190 },
        ],
    },
];

function fmtMXN(amount: number): string {
    return amount.toLocaleString('es-MX', { maximumFractionDigits: 0 });
}

export default function PublicPlans(props: { canonicalUrl?: string; year?: number; whatsappNumber?: string }) {
    const [billing, setBilling] = useState<'mensual' | 'anual'>('anual');
    const [calcPlanSlug, setCalcPlanSlug] = useState<string>('consultorio-integral');
    const [selectedAddons, setSelectedAddons] = useState<Record<string, number>>({});

    const baseMonthly = PLAN_BASE_MONTHLY[calcPlanSlug] ?? 1690;
    const addonsMonthly = ADDONS.reduce((sum, a) => sum + (selectedAddons[a.key] ?? 0), 0);
    const totalMonthly = baseMonthly + addonsMonthly;
    const totalAnnual = Math.round(totalMonthly * 12 * 0.8);
    const annualSavings = totalMonthly * 12 - totalAnnual;
    const selectedPlanObj = PLANS.find((p) => p.slug === calcPlanSlug) ?? PLANS[1];
    const selectedAddonLines = ADDONS.map((addon) => {
        const monthly = selectedAddons[addon.key] ?? 0;
        if (monthly <= 0) return null;
        const opt = addon.options.find((o) => o.monthly === monthly);
        return opt ? `${addon.name}: ${opt.label}` : null;
    }).filter((x): x is string => Boolean(x));
    const configurationSummary = [
        `Plan base: ${selectedPlanObj.nombre} ($${fmtMXN(baseMonthly)}/mes)`,
        selectedAddonLines.length > 0 ? `Add-Ons: ${selectedAddonLines.join(', ')}` : 'Sin Add-Ons adicionales',
        billing === 'anual'
            ? `Total anual (-20%, IVA incl.): $${fmtMXN(totalAnnual)} MXN/año (ahorro $${fmtMXN(annualSavings)} MXN)`
            : `Total mensual (IVA incl.): $${fmtMXN(totalMonthly)} MXN/mes`,
    ].join(' | ');

    return (
        <PublicLayout
            description="Planes y precios de Omnia Clinical en MXN: Consultorio Esencial, Integral, Clínica, Hospital Completo y Corporativo On-Premise. Médicos ilimitados, WhatsApp, Mercado Pago y 20% menos en pago anual de contado."
            canonicalPath="/planes"
            {...props}
        >
            {({ openDemo, openHire }) => (
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 space-y-10">
                    <div className="text-center max-w-3xl mx-auto">
                        <span className="inline-block rounded-full bg-sky-50 px-3 py-1 text-xs font-bold text-sky-800">
                            Médicos ilimitados · WhatsApp y Mercado Pago en todos los planes
                        </span>
                        <h1 className="mt-3 text-3xl sm:text-4xl font-extrabold text-[#172554]">
                            Planes transparentes para consultorios, clínicas y hospitales
                        </h1>
                        <p className="mt-2 text-sm text-slate-600">
                            Todos los precios están en <strong>MXN con IVA incluido</strong>. Ahorra{' '}
                            <strong>20% en pago anual</strong> (más de 2 meses de ahorro). Médicos ilimitados en todos
                            los planes.
                        </p>
                        <div className="mt-5 inline-flex rounded-full border border-slate-200 bg-white p-1 text-xs font-bold">
                            <button
                                type="button"
                                onClick={() => setBilling('mensual')}
                                className={`rounded-full px-4 py-1.5 transition cursor-pointer ${
                                    billing === 'mensual' ? 'bg-[#172554] text-white' : 'text-slate-600'
                                }`}
                            >
                                Pago Mensual
                            </button>
                            <button
                                type="button"
                                onClick={() => setBilling('anual')}
                                className={`rounded-full px-4 py-1.5 transition cursor-pointer ${
                                    billing === 'anual' ? 'bg-teal-700 text-white' : 'text-slate-600'
                                }`}
                            >
                                Pago Anual de Contado (-20%)
                            </button>
                        </div>
                    </div>

                    <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-5">
                        {PLANS.map((p) => (
                            <div
                                key={p.slug}
                                className={`flex flex-col justify-between rounded-2xl border p-5 bg-white shadow-xs ${
                                    p.featured ? 'border-teal-600 ring-2 ring-teal-600/20' : 'border-slate-200'
                                }`}
                            >
                                <div>
                                    <span className="text-xs font-bold uppercase tracking-wide text-teal-700">
                                        {p.tag}
                                    </span>
                                    <h2 className="mt-1 text-lg font-extrabold text-[#172554]">{p.nombre}</h2>
                                    <div className="mt-3">
                                        <div className="text-xl font-extrabold tracking-tight text-slate-900 tabular-nums">
                                            {billing === 'anual' ? p.annualPrice : p.monthlyPrice}
                                        </div>
                                        {billing === 'anual' ? (
                                            <>
                                                <div className="mt-1.5 inline-flex rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-xs font-bold text-emerald-800">
                                                    {p.annualSavings}
                                                </div>
                                                <div className="mt-1 text-xs font-medium text-slate-600">
                                                    IVA incluido · Sin plazo forzoso*
                                                </div>
                                            </>
                                        ) : (
                                            <div className="mt-1 text-xs font-semibold text-emerald-700">
                                                IVA incluido · Sin plazo forzoso*
                                            </div>
                                        )}
                                    </div>
                                    <div className="mt-3 space-y-1 rounded-xl bg-slate-50 p-2.5 text-xs text-slate-700">
                                        <div>
                                            <strong>Usuarios:</strong> {p.users}
                                        </div>
                                        <div>
                                            <strong>Médicos:</strong> {p.doctors}
                                        </div>
                                        <div>
                                            <strong>Sedes:</strong> {p.consultorios}
                                        </div>
                                        <div>
                                            <strong>Storage:</strong> {p.storage}
                                        </div>
                                    </div>
                                    <ul className="mt-3 space-y-1.5 text-xs text-slate-600">
                                        {p.highlights.map((h) => (
                                            <li key={h}>✓ {h}</li>
                                        ))}
                                    </ul>
                                </div>
                                <div className="mt-5 space-y-2">
                                    <button
                                        type="button"
                                        onClick={() => openHire(p.nombre, billing)}
                                        className={`w-full rounded-xl px-3 py-2 text-xs font-bold transition cursor-pointer ${
                                            p.featured
                                                ? 'bg-teal-700 text-white hover:bg-teal-800'
                                                : 'bg-[#172554] text-white hover:bg-blue-900'
                                        }`}
                                    >
                                        Contratar · 60 días prueba
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => openDemo(p.nombre)}
                                        className="w-full rounded-xl border border-slate-300 bg-white px-3 py-1.5 text-xs font-bold text-[#172554] hover:bg-slate-50 transition cursor-pointer"
                                    >
                                        Agenda tu demo
                                    </button>
                                </div>
                            </div>
                        ))}
                    </div>

                    <p className="text-center text-xs text-slate-500 max-w-4xl mx-auto leading-relaxed">
                        <strong>* Cancela cuando quieras:</strong> la cancelación puede solicitarse en cualquier momento
                        sin penalización y surtirá efecto al concluir el periodo de facturación vigente previamente
                        pagado. No aplican reembolsos proporcionales por periodos ya iniciados. Todos los precios están
                        expresados en MXN e <strong>incluyen IVA</strong>.
                    </p>

                    <div className="rounded-3xl border border-slate-200 bg-white p-6 sm:p-8 shadow-sm space-y-6">
                        <div className="flex flex-wrap items-end justify-between gap-4 border-b border-slate-100 pb-5">
                            <div>
                                <span className="inline-block rounded-full bg-teal-50 border border-teal-200 px-3 py-0.5 text-xs font-bold text-teal-800">
                                    Calculadora interactiva · IVA incluido
                                </span>
                                <h3 className="mt-2 text-xl font-extrabold text-[#172554]">
                                    Arma tu plan a la medida con Add-Ons
                                </h3>
                                <p className="mt-1 text-xs text-slate-600 max-w-2xl">
                                    Selecciona tu plan base y añade únicamente la capacidad que necesita tu clínica u
                                    hospital. Los <strong>médicos siempre son ilimitados</strong> y todos los extras
                                    también aplican <strong>20% de descuento anual</strong>.
                                </p>
                            </div>
                            <div className="w-full sm:w-64">
                                <label className="block text-xs font-bold text-slate-700 mb-1">Plan base</label>
                                <select
                                    value={calcPlanSlug}
                                    onChange={(e) => setCalcPlanSlug(e.target.value)}
                                    className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm font-semibold text-slate-900"
                                >
                                    {PLANS.map((pl) => (
                                        <option key={pl.slug} value={pl.slug}>
                                            {pl.nombre} (${fmtMXN(PLAN_BASE_MONTHLY[pl.slug] ?? 0)}/mes)
                                        </option>
                                    ))}
                                </select>
                            </div>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                            {ADDONS.map((addon) => {
                                const current = selectedAddons[addon.key] ?? 0;
                                return (
                                    <div
                                        key={addon.key}
                                        className={`rounded-2xl border p-4 transition ${
                                            current > 0
                                                ? 'border-teal-500 bg-teal-50/40 ring-1 ring-teal-500/20'
                                                : 'border-slate-200 bg-slate-50/60'
                                        }`}
                                    >
                                        <div className="flex items-start justify-between gap-2">
                                            <div className="text-sm font-bold text-[#172554]">{addon.name}</div>
                                            {current > 0 && (
                                                <span className="shrink-0 rounded-full bg-teal-700 px-2 py-0.5 text-xs font-bold text-white tabular-nums">
                                                    +${fmtMXN(current)}/m
                                                </span>
                                            )}
                                        </div>
                                        <p className="mt-1 text-xs text-slate-500">{addon.description}</p>
                                        <div className="mt-3 flex flex-wrap gap-1.5">
                                            {addon.options.map((opt) => (
                                                <button
                                                    key={opt.label}
                                                    type="button"
                                                    onClick={() =>
                                                        setSelectedAddons((prev) => ({
                                                            ...prev,
                                                            [addon.key]: opt.monthly,
                                                        }))
                                                    }
                                                    className={`rounded-lg border px-2.5 py-1 text-xs font-semibold transition cursor-pointer tabular-nums ${
                                                        current === opt.monthly
                                                            ? 'border-[#172554] bg-[#172554] text-white'
                                                            : 'border-slate-200 bg-white text-slate-700 hover:border-slate-300'
                                                    }`}
                                                >
                                                    {opt.label}
                                                </button>
                                            ))}
                                        </div>
                                    </div>
                                );
                            })}
                        </div>

                        <div className="flex flex-wrap items-center justify-between gap-4 rounded-2xl bg-gradient-to-r from-[#0f172a] to-[#0f4c4c] p-5 text-white">
                            <div>
                                <p className="text-xs font-semibold text-teal-300 uppercase tracking-wide">
                                    Total estimado · {selectedPlanObj.nombre}
                                    {addonsMonthly > 0 ? ` + Add-Ons ($${fmtMXN(addonsMonthly)}/mes)` : ''}
                                </p>
                                <div className="mt-1 flex flex-wrap items-baseline gap-3">
                                    <span className="text-3xl font-extrabold tabular-nums">
                                        ${fmtMXN(billing === 'anual' ? totalAnnual : totalMonthly)} MXN
                                        <span className="text-sm font-medium text-slate-300">
                                            /{billing === 'anual' ? 'año' : 'mes'}
                                        </span>
                                    </span>
                                    <span className="rounded-full bg-emerald-500/20 border border-emerald-400/40 px-3 py-0.5 text-xs font-bold text-emerald-200 tabular-nums">
                                        {billing === 'anual'
                                            ? `Ahorras $${fmtMXN(annualSavings)} MXN (>2 meses) · IVA incluido`
                                            : 'IVA incluido · Sin plazo forzoso*'}
                                    </span>
                                </div>
                            </div>
                            <button
                                type="button"
                                onClick={() => openHire(selectedPlanObj.nombre, billing, configurationSummary)}
                                className="rounded-xl bg-teal-400 px-5 py-2.5 text-xs font-extrabold text-slate-950 transition hover:bg-teal-300 cursor-pointer"
                            >
                                Contratar con esta configuración →
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </PublicLayout>
    );
}
