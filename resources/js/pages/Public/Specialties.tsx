import { useState } from 'react';
import PublicLayout from '../../layouts/PublicLayout';

type Category = 'todas' | 'consulta' | 'materna' | 'estetica_dental' | 'hospital';

const SPECIALTIES = [
    { name: 'Nutrición y Antropometría', norma: 'NOM-008-SSA3-2017', cat: 'consulta' as Category, details: 'Peso, talla, IMC automático, % grasa, masa muscular, cintura/cadera, meta calórica y plan alimentario.' },
    { name: 'Odontología y Odontograma Digital', norma: 'NOM-013-SSA2-2015', cat: 'estetica_dental' as Category, details: 'Odontograma interactivo FDI de 32 piezas con estados por color, control de infecciones y plan dental.' },
    { name: 'Medicina Interna (Crónicos / SUIVE)', norma: 'NOM-015 / NOM-030', cat: 'consulta' as Category, details: 'Seguimiento de Diabetes (HbA1c, pie diabético, fondo de ojo), Hipertensión (riesgo CV) y exportación SUIVE-1.' },
    { name: 'Fisioterapia y Rehabilitación', norma: 'NOM-015-SSA3-2012', cat: 'consulta' as Category, details: 'Escala EVA de dolor, fuerza muscular Daniels, rango de movilidad (ROM), modalidades y evolución por sesión.' },
    { name: 'Obstetricia y Control Prenatal', norma: 'NOM-007-SSA2-2016', cat: 'materna' as Category, details: 'FUM, FPP, semanas de gestación, control por trimestres, GPCA, riesgo obstétrico, partograma y tamiz neonatal.' },
    { name: 'Planificación Familiar y Anticoncepción', norma: 'NOM-005-SSA-2026', cat: 'materna' as Category, details: 'Consejería confidencial, métodos temporales/LARC/permanentes, consentimiento informado firmado y seguimiento.' },
    { name: 'Pediatría y Niño Sano', norma: 'NOM-031-SSA2-1999', cat: 'materna' as Category, details: 'Percentiles peso/talla/perímetro cefálico, cartilla de vacunación y seguimiento de desarrollo psicomotor.' },
    { name: 'Medicina Estética y Mapa Facial', norma: 'NOM-004-SSA3-2012', cat: 'estetica_dental' as Category, details: 'Mapa facial interactivo por zonas, trazabilidad de insumos/lotes/unidades y evidencia fotográfica.' },
    { name: 'Psicología y Psiquiatría', norma: 'NOM-025-SSA2-2014', cat: 'consulta' as Category, details: 'Escalas psicométricas PHQ-9 y GAD-7, valoración de riesgo y seguimiento terapéutico confidencial.' },
    { name: 'Tricología y Salud Capilar', norma: 'NOM-004-SSA3-2012', cat: 'estetica_dental' as Category, details: 'Escalas Norwood/Ludwig, hallazgos de tricoscopía, sesiones y evolución fotográfica capilar.' },
    { name: 'Anestesiología', norma: 'NOM-006-SSA3-2011', cat: 'hospital' as Category, details: 'Valoración preanestésica (ASA/Mallampati), hoja transanestésica y escala Aldrete postanestésica.' },
    { name: 'Oncología y Cuidados Paliativos', norma: 'NOM-011 / NOM-041', cat: 'hospital' as Category, details: 'Estadio TNM, tamizaje, escala EVA/ECOG, esquemas de quimioterapia y directrices anticipadas.' },
    { name: 'Hemodiálisis y Nefrología', norma: 'NOM-003-SSA3-2010', cat: 'hospital' as Category, details: 'Bitácora por sesión (peso seco/pre/post, ultrafiltración UF, flujo Qb), acceso vascular y serologías VHB/VHC/VIH.' },
];

export default function PublicSpecialties(props: { canonicalUrl?: string; year?: number; whatsappNumber?: string }) {
    const [cat, setCat] = useState<Category>('todas');
    const filtered = cat === 'todas' ? SPECIALTIES : SPECIALTIES.filter((s) => s.cat === cat);

    return (
        <PublicLayout
            title="13 Plantillas Clínicas por Especialidad NOM | Omnia Clinical"
            description="Formularios médicos especializados sin campos innecesarios: Odontograma FDI, Mapa Facial, Obstetricia NOM-007-SSA2-2016, Planificación Familiar NOM-005-SSA-2026 y SUIVE-1."
            canonicalPath="/especialidades"
            {...props}
        >
            {({ openDemo }) => (
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 space-y-10">
                    <div className="max-w-3xl">
                        <span className="inline-block rounded-full bg-teal-50 px-3 py-1 text-xs font-bold text-teal-800">
                            Normas Oficiales Mexicanas (DOF / DGIS)
                        </span>
                        <h1 className="mt-3 text-3xl sm:text-4xl font-extrabold text-[#172554]">
                            13 Plantillas Clínicas por Especialidad, sin campos estorbosos
                        </h1>
                        <p className="mt-3 text-sm sm:text-base text-slate-600 leading-relaxed">
                            Cada registro queda integrado al expediente único NOM-004, sellado con integridad SHA-256
                            (NOM-024) y conectado directamente al reporte epidemiológico semanal <strong>SUIVE-1</strong>.
                        </p>
                    </div>

                    <div className="flex flex-wrap gap-2">
                        {[
                            { key: 'todas', label: 'Todas (13)' },
                            { key: 'consulta', label: 'Consulta Externa' },
                            { key: 'materna', label: 'Salud Materna y Pediatría' },
                            { key: 'estetica_dental', label: 'Estética y Dental' },
                            { key: 'hospital', label: 'Alta Especialidad / Hospital' },
                        ].map((tab) => (
                            <button
                                key={tab.key}
                                type="button"
                                onClick={() => setCat(tab.key as Category)}
                                className={`rounded-full px-4 py-2 text-xs font-bold transition ${
                                    cat === tab.key
                                        ? 'bg-[#172554] text-white'
                                        : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                                }`}
                            >
                                {tab.label}
                            </button>
                        ))}
                    </div>

                    <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                        {filtered.map((s) => (
                            <div
                                key={s.name}
                                className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-6 shadow-xs"
                            >
                                <div>
                                    <span className="inline-block rounded-md bg-indigo-50 px-2.5 py-0.5 font-mono text-[11px] font-bold text-indigo-800">
                                        {s.norma}
                                    </span>
                                    <h2 className="mt-2.5 text-base font-extrabold text-[#172554]">{s.name}</h2>
                                    <p className="mt-2 text-xs leading-relaxed text-slate-600">{s.details}</p>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => openDemo(s.name)}
                                    className="mt-5 text-left text-xs font-bold text-teal-700 hover:underline"
                                >
                                    Ver plantilla en demo →
                                </button>
                            </div>
                        ))}
                    </div>
                </div>
            )}
        </PublicLayout>
    );
}
