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

type AddonRow = {
    name: string;
    packs: string[];
};

const ADDONS: AddonRow[] = [
    { name: 'Usuarios (asientos activos)', packs: ['+1: $190', '+3: $490', '+5: $790', '+10: $1,390'] },
    { name: 'Consultorios / Sedes', packs: ['+1: $290', '+3: $790', '+5: $1,190', '+10: $1,990'] },
    { name: 'Camas de Hospitalización', packs: ['+3: $690', '+6: $1,290', '+10: $1,990'] },
    { name: 'Camas de Urgencias (Adultos/Pediatría)', packs: ['+3: $790', '+6: $1,490', '+10: $2,290'] },
    { name: 'Quirófanos', packs: ['+1: $990', '+3: $2,690', '+5: $3,990'] },
    { name: 'Almacenamiento Clínico (GB)', packs: ['+5 GB: $190', '+10 GB: $340', '+25 GB: $690', '+50 GB: $1,190'] },
];

export default function PublicPlans(props: { canonicalUrl?: string; year?: number; whatsappNumber?: string }) {
    const [billing, setBilling] = useState<'mensual' | 'anual'>('anual');

    return (
        <PublicLayout
            description="Planes y precios de Omnia Clinical en MXN: Consultorio Esencial, Integral, Clínica, Hospital Completo y Corporativo On-Premise. Médicos ilimitados, WhatsApp, Mercado Pago y 20% menos en pago anual de contado."
            canonicalPath="/planes"
            {...props}
        >
            {({ openDemo }) => (
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 space-y-10">
                    <div className="text-center max-w-3xl mx-auto">
                        <span className="inline-block rounded-full bg-sky-50 px-3 py-1 text-xs font-bold text-sky-800">
                            Médicos ilimitados · WhatsApp y Mercado Pago en todos los planes
                        </span>
                        <h1 className="mt-3 text-3xl sm:text-4xl font-extrabold text-[#172554]">
                            Planes transparentes para consultorios, clínicas y hospitales
                        </h1>
                        <p className="mt-2 text-sm text-slate-600">
                            Precios en MXN + IVA. Ahorra <strong>20% en pago anual de contado</strong>. Los doctores son
                            ilimitados en todos los planes; solo licencias los usuarios activos que ingresan al sistema.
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
                                    <div className="mt-2">
                                        <div className="text-base font-extrabold text-slate-900">
                                            {billing === 'anual' ? p.annualPrice : p.monthlyPrice}
                                        </div>
                                        <div className="text-xs font-semibold text-emerald-700">
                                            {billing === 'anual' ? p.annualMonthlyEq : 'Cancela cuando quieras* · + IVA'}
                                        </div>
                                        {billing === 'anual' && (
                                            <div className="mt-1 inline-flex rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-xs font-bold text-emerald-800">
                                                {p.annualSavings}
                                            </div>
                                        )}
                                        <div className="mt-0.5 text-xs text-slate-500">
                                            {billing === 'anual'
                                                ? `Pago mensual: ${p.monthlyPrice} + IVA`
                                                : `Pago anual (-20%): ${p.annualPrice} (${p.annualMonthlyEq})`}
                                        </div>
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
                                <button
                                    type="button"
                                    onClick={() => openDemo(p.nombre)}
                                    className={`mt-5 w-full rounded-xl px-3 py-2 text-xs font-bold transition cursor-pointer ${
                                        p.featured
                                            ? 'bg-teal-700 text-white hover:bg-teal-800'
                                            : 'bg-[#172554] text-white hover:bg-blue-900'
                                    }`}
                                >
                                    Solicitar demo / contratar
                                </button>
                            </div>
                        ))}
                    </div>

                    <p className="text-center text-xs text-slate-500 max-w-4xl mx-auto leading-relaxed">
                        <strong>* Cancela cuando quieras:</strong> la cancelación puede solicitarse en cualquier momento
                        sin penalización y surtirá efecto al concluir el periodo de facturación vigente previamente
                        pagado. No aplican reembolsos proporcionales por periodos ya iniciados. Todos los precios se
                        expresan en MXN más IVA.
                    </p>

                    <div className="rounded-2xl border border-slate-200 bg-white p-6 space-y-4">
                        <div>
                            <h3 className="text-base font-extrabold text-[#172554]">
                                Paquetes Add-On flexibles (MXN + IVA / mes)
                            </h3>
                            <p className="mt-1 text-xs text-slate-600">
                                Amplía tu capacidad en cualquier momento sin cambiar de plan. Los{' '}
                                <strong>médicos siempre son ilimitados</strong> (cada usuario activo puede ligarse a un
                                médico). Todos los precios de Add-ons son mensuales + IVA y aplican también el{' '}
                                <strong>20% de descuento en pago anual de contado</strong>.
                            </p>
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                            {ADDONS.map((addon) => (
                                <div
                                    key={addon.name}
                                    className="rounded-xl border border-slate-200 bg-slate-50/70 p-3.5"
                                >
                                    <div className="text-xs font-bold text-[#172554]">{addon.name}</div>
                                    <div className="mt-2 flex flex-wrap gap-1.5">
                                        {addon.packs.map((pack) => (
                                            <span
                                                key={pack}
                                                className="rounded-lg border border-slate-200 bg-white px-2.5 py-1 font-mono text-xs font-semibold text-slate-700"
                                            >
                                                {pack}
                                            </span>
                                        ))}
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            )}
        </PublicLayout>
    );
}
