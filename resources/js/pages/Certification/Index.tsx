import { router } from '@inertiajs/react';
import { useState } from 'react';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type Nom024Pillar = {
    key: string;
    title: string;
    passed: boolean;
    weight: number;
    earned: number;
    detail: string;
};

type Nom024Report = {
    tenant_id: number;
    score: number;
    status: string;
    pillars: Nom024Pillar[];
};

type GiisGuide = {
    code: string;
    title: string;
    description: string;
};

type CatalogEntry = {
    code: string;
    label: string;
    extra?: string;
};

type DgisBatch = {
    id: number;
    guia_tipo: string;
    periodo: string;
    registros: number;
    estado: string;
    sha256: string;
};

type Props = {
    report: Nom024Report;
    guides: GiisGuide[];
    batches: DgisBatch[];
    catalogSource: string;
    selectedCatalog: string;
    query: string;
    cacheStatus: string;
    catalogItems: CatalogEntry[];
};

const DGIS_CATALOGS = [
    { key: 'entidades', label: 'Entidades Federativas (35)' },
    { key: 'municipios', label: 'Municipios INEGI (2,478)' },
    { key: 'localidades', label: 'Localidades INEGI (296,643)' },
    { key: 'codigos_postales', label: 'Códigos Postales SEPOMEX (158,469)' },
    { key: 'clues', label: 'Establecimientos CLUES (68,027)' },
    { key: 'cie10', label: 'Diagnósticos CIE-10 (14,498)' },
    { key: 'cie9mc', label: 'Procedimientos CIE-9-MC (4,962)' },
    { key: 'cif', label: 'Discapacidad CIF (1,685)' },
    { key: 'formacion', label: 'Formación Académica (7,130)' },
    { key: 'nacionalidades', label: 'Nacionalidades (172)' },
    { key: 'religiones', label: 'Religiones (249)' },
    { key: 'lenguas', label: 'Lenguas Indígenas (95)' },
];

const SAT_CATALOGS = [
    { key: 'regimenes_fiscales', label: 'SAT Regímenes Fiscales' },
    { key: 'usos_cfdi', label: 'SAT Usos CFDI 4.0' },
    { key: 'formas_pago', label: 'SAT Formas de Pago' },
    { key: 'metodos_pago', label: 'SAT Métodos de Pago' },
];

export default function CertificationIndex({
    report,
    guides,
    batches,
    catalogSource,
    selectedCatalog,
    query,
    cacheStatus,
    catalogItems,
}: Props) {
    const [source, setSource] = useState(catalogSource);
    const [catalog, setCatalog] = useState(selectedCatalog);
    const [q, setQ] = useState(query);

    const handleSearch = (e: React.FormEvent) => {
        e.preventDefault();
        router.get('/certificacion', { source, catalog, q }, { preserveState: true, preserveScroll: true });
    };

    const activeCatalogOptions = source === 'sat' ? SAT_CATALOGS : DGIS_CATALOGS;

    return (
        <ClinicalLayout title="Certificación NOM-024 y Catálogos DGIS/SAT">
            <div className="space-y-6">
                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard
                        label="Puntaje NOM-024-SSA3-2012"
                        value={`${report.score} / 100`}
                        sub={`Estado: ${report.status}`}
                        tone={report.score >= 80 ? 'emerald' : report.score >= 50 ? 'amber' : 'clinical'}
                    />
                    <StatCard
                        label="Guías GIIS Activas"
                        value={guides?.length ?? 8}
                        sub="Validación estructural + firma SHA-256"
                    />
                    <StatCard
                        label="Catálogos DGIS / SEPOMEX"
                        value="554,495"
                        sub={`Última consulta: caché ${cacheStatus}`}
                        tone="emerald"
                    />
                    <StatCard
                        label="Lotes DGIS Exportados"
                        value={batches?.length ?? 0}
                        sub="Paquetes de intercambio verificables"
                    />
                </section>

                <SectionCard
                    title="6 Pilares de Cumplimiento NOM-024-SSA3-2012"
                    subtitle="Evaluación directa en tiempo real contra los esquemas de PostgreSQL 17 (omnia_medical)"
                >
                    <div className="grid gap-3 md:grid-cols-2">
                        {report.pillars.map((pillar) => (
                            <div
                                key={pillar.key}
                                className="rounded-xl border border-slate-200 p-4 flex flex-col justify-between gap-2"
                            >
                                <div className="flex items-start justify-between gap-2">
                                    <h3 className="text-sm font-semibold text-slate-900">{pillar.title}</h3>
                                    <StatusPill
                                        label={pillar.passed ? `${pillar.earned}/${pillar.weight} OK` : `${pillar.earned}/${pillar.weight}`}
                                        variant={pillar.passed ? 'emerald' : 'amber'}
                                    />
                                </div>
                                <p className="text-xs text-slate-600">{pillar.detail}</p>
                            </div>
                        ))}
                    </div>
                </SectionCard>

                <SectionCard
                    title="Explorador de Catálogos Oficiales (DGIS / INEGI / SEPOMEX / CIE-10 / SAT)"
                    subtitle="Búsqueda acelerada con caché LRU en memoria"
                    action={<StatusPill label={`Caché ${cacheStatus}`} variant={cacheStatus === 'HIT' ? 'emerald' : 'sky'} />}
                >
                    <form onSubmit={handleSearch} className="grid gap-3 sm:grid-cols-4">
                        <select
                            value={source}
                            onChange={(e) => {
                                const next = e.target.value;
                                setSource(next);
                                setCatalog(next === 'sat' ? 'usos_cfdi' : 'entidades');
                            }}
                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                        >
                            <option value="dgis">DGIS / INEGI / SEPOMEX</option>
                            <option value="sat">SAT CFDI 4.0</option>
                        </select>
                        <select
                            value={catalog}
                            onChange={(e) => setCatalog(e.target.value)}
                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                        >
                            {activeCatalogOptions.map((opt) => (
                                <option key={opt.key} value={opt.key}>
                                    {opt.label}
                                </option>
                            ))}
                        </select>
                        <input
                            type="text"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                            placeholder="Buscar clave, nombre, CP o CIE-10..."
                            className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                        />
                        <button
                            type="submit"
                            className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-medium text-white hover:bg-clinical-700"
                        >
                            Buscar catálogo
                        </button>
                    </form>

                    <div className="mt-4 overflow-x-auto">
                        {catalogItems && catalogItems.length > 0 ? (
                            <table className="w-full text-left text-sm">
                                <thead>
                                    <tr className="border-b border-slate-200 text-xs uppercase text-slate-500">
                                        <th className="py-2 pr-4">Clave</th>
                                        <th className="py-2 pr-4">Descripción</th>
                                        <th className="py-2">Detalle</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {catalogItems.map((item, idx) => (
                                        <tr key={`${item.code}-${idx}`} className="hover:bg-slate-50">
                                            <td className="py-2 pr-4 font-mono text-xs font-semibold text-clinical-700">
                                                {item.code}
                                            </td>
                                            <td className="py-2 pr-4 text-slate-800">{item.label}</td>
                                            <td className="py-2 text-xs text-slate-500">{item.extra ?? '—'}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        ) : (
                            <EmptyState message="Sin resultados para los filtros seleccionados." />
                        )}
                    </div>
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
