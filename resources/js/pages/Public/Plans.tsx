import { useState } from 'react';
import PublicLayout from '../../layouts/PublicLayout';

type PlanRow = {
    slug: string;
    nombre: string;
    tag: string;
    monthlyLabel: string;
    annualLabel: string;
    users: string;
    doctors: string;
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
        monthlyLabel: 'Cotizar mensual',
        annualLabel: '2 meses gratis anual',
        users: 'Hasta 3 usuarios',
        doctors: 'Hasta 2 médicos',
        storage: '2 GB adjuntos',
        directory: true,
        highlights: ['ECE NOM-004 / NOM-024', 'Agenda + WhatsApp Opt-in 24h', 'Receta electrónica con QR', 'Directorio Médico público'],
    },
    {
        slug: 'consultorio-integral',
        nombre: 'Consultorio Integral',
        tag: 'Más popular · Directorio Médico',
        monthlyLabel: 'Cotizar mensual',
        annualLabel: '2 meses gratis anual',
        users: 'Hasta 5 usuarios',
        doctors: 'Hasta 3 médicos',
        storage: '5 GB adjuntos',
        directory: true,
        featured: true,
        highlights: ['Todo en Esencial', 'Farmacia y POS', 'Facturación CFDI 4.0', 'Laboratorio e interoperabilidad'],
    },
    {
        slug: 'clinica',
        nombre: 'Clínica',
        tag: 'SaaS Multi-Consultorio',
        monthlyLabel: 'Cotizar mensual',
        annualLabel: '2 meses gratis anual',
        users: 'Hasta 20 usuarios',
        doctors: 'Médicos ilimitados',
        storage: '20 GB adjuntos',
        directory: false,
        highlights: ['10 consultorios', 'Laboratorio e imagenología', 'RRHH, Checador y Nómina', 'Indicadores KPIs + SUIVE-1'],
    },
    {
        slug: 'hospital-completo',
        nombre: 'Hospital Completo',
        tag: 'SaaS Hospitalario (14 módulos)',
        monthlyLabel: 'Cotizar mensual',
        annualLabel: '2 meses gratis anual',
        users: 'Hasta 50 usuarios',
        doctors: 'Médicos ilimitados',
        storage: '100 GB adjuntos',
        directory: false,
        highlights: ['30 camas + 10 urgencias + 4 quirófanos', 'Kárdex MAR y Triage Manchester', 'Farmacia FEFO + CEDIS + Compras', 'Soporte autorizado Zero-Trust'],
    },
    {
        slug: 'corporativo-on-premise',
        nombre: 'Corporativo On-Premise',
        tag: 'Servidor Propio · Mono-Tenant',
        monthlyLabel: 'Licencia anual / perpetua',
        annualLabel: 'Implementación Hexalux o CLI',
        users: 'A medida por contrato',
        doctors: 'Médicos sin límite',
        storage: 'Almacenamiento sin límite',
        directory: false,
        highlights: ['Instalación en servidor del hospital', 'Asistente omnia:setup + handover seguro', 'Camas, quirófanos y sedes a medida', 'Soberanía total de datos'],
    },
];

export default function PublicPlans(props: { canonicalUrl?: string; year?: number; whatsappNumber?: string }) {
    const [billing, setBilling] = useState<'mensual' | 'anual'>('anual');

    return (
        <PublicLayout
            title="Planes SaaS y On-Premise | Omnia Clinical"
            description="Compara los 5 planes de Omnia Clinical: Consultorio Esencial, Integral, Clínica, Hospital Completo y Corporativo On-Premise con médicos ilimitados."
            canonicalPath="/planes"
            {...props}
        >
            {({ openDemo }) => (
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 space-y-10">
                    <div className="text-center max-w-3xl mx-auto">
                        <span className="inline-block rounded-full bg-sky-50 px-3 py-1 text-xs font-bold text-sky-800">
                            Escala sin migrar de sistema
                        </span>
                        <h1 className="mt-3 text-3xl sm:text-4xl font-extrabold text-[#172554]">
                            Planes transparentes para consultorios, clínicas y hospitales
                        </h1>
                        <p className="mt-2 text-sm text-slate-600">
                            Opera en nuestra nube SaaS o instala Omnia Clinical On-Premise en tu propio servidor.
                        </p>
                        <div className="mt-5 inline-flex rounded-full border border-slate-200 bg-white p-1 text-xs font-bold">
                            <button
                                type="button"
                                onClick={() => setBilling('mensual')}
                                className={`rounded-full px-4 py-1.5 transition ${
                                    billing === 'mensual' ? 'bg-[#172554] text-white' : 'text-slate-600'
                                }`}
                            >
                                Facturación Mensual
                            </button>
                            <button
                                type="button"
                                onClick={() => setBilling('anual')}
                                className={`rounded-full px-4 py-1.5 transition ${
                                    billing === 'anual' ? 'bg-teal-700 text-white' : 'text-slate-600'
                                }`}
                            >
                                Facturación Anual (Ahorra 2 meses)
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
                                    <span className="text-[10px] font-bold uppercase tracking-wide text-teal-700">
                                        {p.tag}
                                    </span>
                                    <h2 className="mt-1 text-lg font-extrabold text-[#172554]">{p.nombre}</h2>
                                    <div className="mt-2 text-xs font-bold text-emerald-700">
                                        {billing === 'anual' ? p.annualLabel : p.monthlyLabel}
                                    </div>
                                    <div className="mt-3 space-y-1 rounded-xl bg-slate-50 p-2.5 text-[11px] text-slate-700">
                                        <div><strong>Usuarios:</strong> {p.users}</div>
                                        <div><strong>Médicos:</strong> {p.doctors}</div>
                                        <div><strong>Storage:</strong> {p.storage}</div>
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
                                    className={`mt-5 w-full rounded-xl px-3 py-2 text-xs font-bold transition ${
                                        p.featured
                                            ? 'bg-teal-700 text-white hover:bg-teal-800'
                                            : 'bg-[#172554] text-white hover:bg-blue-900'
                                    }`}
                                >
                                    Solicitar cotización
                                </button>
                            </div>
                        ))}
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h3 className="text-base font-extrabold text-[#172554]">Paquetes Add-On flexibles</h3>
                        <p className="mt-1 text-xs text-slate-600">
                            Amplía tu capacidad en cualquier momento sin cambiar de plan: paquetes adicionales de{' '}
                            <strong>usuarios</strong>, <strong>médicos</strong>, <strong>consultorios</strong>,{' '}
                            <strong>camas de hospitalización/urgencias</strong>, <strong>quirófanos</strong> y{' '}
                            <strong>almacenamiento clínico (5, 10, 25 o 50 GB)</strong>.
                        </p>
                    </div>
                </div>
            )}
        </PublicLayout>
    );
}
