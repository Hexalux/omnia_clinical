import { Form } from '@inertiajs/react';
import { useState } from 'react';
import DgisCatalogAutocomplete from './DgisCatalogAutocomplete';
import OdontogramWidget, { type ToothStatus } from './OdontogramWidget';
import VaccinationCardWidget from './VaccinationCardWidget';

export type SpecialtyRecordItem = {
    id: number;
    specialty_key: string;
    norma_ref: string;
    diagnostico_cie10: string | null;
    payload_json: string;
    summary: string | null;
    signature_hash: string;
    created_at: string;
};

type SpecialtyKey =
    | 'nutricion'
    | 'odontologia'
    | 'medicina_interna'
    | 'fisioterapia'
    | 'obstetricia'
    | 'planificacion_familiar'
    | 'pediatria'
    | 'medicina_familiar'
    | 'medicina_estetica'
    | 'psicologia'
    | 'tricologia'
    | 'anestesiologia'
    | 'oncologia'
    | 'hemodialisis';

const SPECIALTY_META: Record<SpecialtyKey, { label: string; norma: string }> = {
    nutricion: { label: 'Nutrición', norma: 'NOM-008-SSA3-2017' },
    odontologia: { label: 'Odontología', norma: 'NOM-013-SSA2-2015' },
    medicina_interna: { label: 'Medicina Interna', norma: 'NOM-015 / NOM-030 (SUIVE)' },
    fisioterapia: { label: 'Fisioterapia y Rehab.', norma: 'NOM-015-SSA3-2012' },
    obstetricia: { label: 'Obstetricia', norma: 'NOM-007-SSA2-2016' },
    planificacion_familiar: { label: 'Planificación Familiar', norma: 'NOM-005-SSA-2026' },
    pediatria: { label: 'Pediatría (Niño Sano)', norma: 'NOM-031-SSA2-1999' },
    medicina_familiar: { label: 'Medicina Familiar', norma: 'NOM-031 / NOM-004' },
    medicina_estetica: { label: 'Medicina Estética', norma: 'NOM-004-SSA3-2012' },
    psicologia: { label: 'Psicología / Psiquiatría', norma: 'NOM-025-SSA2-2014' },
    tricologia: { label: 'Tricología', norma: 'NOM-004-SSA3-2012' },
    anestesiologia: { label: 'Anestesiología', norma: 'NOM-006-SSA3-2011' },
    oncologia: { label: 'Oncología / Paliativos', norma: 'NOM-011 / NOM-041' },
    hemodialisis: { label: 'Hemodiálisis / Nefro.', norma: 'NOM-003-SSA3-2010' },
};

const FACIAL_ZONES = [
    'Frente',
    'Entrecejo (Glabela)',
    'Patas de gallo',
    'Ojeras',
    'Pómulos',
    'Surco nasogeniano',
    'Labios',
    'Mentón',
    'Línea mandibular',
    'Cuello',
];

const SPECIALTY_SELECT_DEFAULTS: Partial<Record<SpecialtyKey, Record<string, string>>> = {
    odontologia: { higiene_oral: 'buena', control_infecciones: 'cumplido' },
    medicina_interna: { pie_diabetico: 'sin_lesiones', riesgo_cv: 'bajo' },
    obstetricia: { trimestre: '1er_trimestre', riesgo_obstetrico: 'bajo' },
    planificacion_familiar: {
        consejeria_confidencial: 'otorgada',
        categoria_metodo: 'hormonal_oral_inyectable',
        consentimiento_firmado: 'si',
    },
    pediatria: {
        grupo_edad: 'lactante_1_11m',
        estado_nutricional: 'eutrofico',
        edi_resultado: 'normal_verde',
        ortolani_barlow: 'negativo',
        ira_eda_alarma: 'ausentes',
    },
    medicina_familiar: {
        grupo_edad: 'lactante_1_11m',
        estado_nutricional: 'eutrofico',
        edi_resultado: 'normal_verde',
        ortolani_barlow: 'negativo',
        ira_eda_alarma: 'ausentes',
    },
    psicologia: { riesgo_suicida: 'bajo' },
    anestesiologia: { asa: 'ASA I', mallampati: 'I' },
    oncologia: { ecog: '0' },
    hemodialisis: { serologias: 'negativas' },
};

function formatPayloadValue(v: unknown): string {
    if (v === null || v === undefined) return '';
    if (typeof v === 'string') return v.trim();
    if (typeof v === 'number' || typeof v === 'boolean') return String(v);
    if (Array.isArray(v)) {
        return v
            .map((item) => formatPayloadValue(item))
            .filter(Boolean)
            .join(', ');
    }
    if (typeof v === 'object') {
        const entries = Object.entries(v as Record<string, unknown>)
            .map(([nk, nv]) => {
                const fv = formatPayloadValue(nv);
                return fv ? `${nk.replace(/_/g, ' ')}: ${fv}` : '';
            })
            .filter(Boolean);
        return entries.length > 0 ? entries.join(', ') : JSON.stringify(v);
    }
    return String(v);
}

export function formatSpecialtyPayloadEntries(raw: string): { label: string; value: string }[] {
    try {
        const parsed = JSON.parse(raw) as Record<string, unknown>;
        const out: { label: string; value: string }[] = [];
        for (const [k, v] of Object.entries(parsed)) {
            if (v === null || v === undefined || v === '') continue;
            if (k === 'odontograma' && typeof v === 'object') {
                const teeth = Object.entries(v as Record<string, string>)
                    .filter(([, st]) => st && st !== 'sano')
                    .map(([tooth, st]) => `#${tooth}: ${st}`)
                    .join(', ');
                if (teeth) out.push({ label: 'Odontograma', value: teeth });
                continue;
            }
            const str = formatPayloadValue(v);
            if (!str) continue;
            out.push({ label: k.replace(/_/g, ' '), value: str });
        }
        return out;
    } catch {
        return [];
    }
}

export default function SpecialtyTemplatesCard({
    patientId,
    defaultSpecialty = 'nutricion',
    records = [],
}: {
    patientId: number;
    defaultSpecialty?: string;
    records?: SpecialtyRecordItem[] | null;
}) {
    const safeRecords = records ?? [];
    const initialKey: SpecialtyKey =
        defaultSpecialty && defaultSpecialty in SPECIALTY_META
            ? (defaultSpecialty as SpecialtyKey)
            : 'nutricion';
    const [specialty, setSpecialty] = useState<SpecialtyKey>(initialKey);
    const [fields, setFields] = useState<Record<string, string>>({});
    const [odontogram, setOdontogram] = useState<Record<string, ToothStatus>>({});

    const setField = (k: string, v: string) => setFields((prev) => ({ ...prev, [k]: v }));

    const buildPayloadJSON = () => {
        const merged = { ...(SPECIALTY_SELECT_DEFAULTS[specialty] ?? {}), ...fields };
        if (specialty === 'odontologia') {
            return JSON.stringify({ ...merged, odontograma: odontogram });
        }
        return JSON.stringify(merged);
    };

    return (
        <section className="rounded-2xl border border-slate-200 bg-white p-6">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                    <h3 className="text-base font-semibold text-slate-900">
                        Plantillas Dinámicas por Especialidad ({safeRecords.length})
                    </h3>
                    <p className="text-xs text-slate-500">
                        Formularios adaptados a cada especialidad sin campos innecesarios · Norma activa:{' '}
                        <strong>{SPECIALTY_META[specialty].norma}</strong>
                    </p>
                </div>
            </div>

            <div className="mt-3 flex flex-wrap gap-2">
                {(Object.keys(SPECIALTY_META) as SpecialtyKey[]).map((key) => (
                    <button
                        key={key}
                        type="button"
                        onClick={() => {
                            setSpecialty(key);
                            setFields({});
                        }}
                        className={`rounded-lg px-3 py-1.5 text-xs font-semibold transition ${
                            specialty === key
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100'
                        }`}
                    >
                        {SPECIALTY_META[key].label}
                    </button>
                ))}
            </div>

            <Form
                action={`/expediente/pacientes/${patientId}/especialidad`}
                method="post"
                className="mt-4 space-y-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4"
            >
                {({ processing }) => (
                    <>
                        <input type="hidden" name="specialty_key" value={specialty} />
                        <input type="hidden" name="payload_json" value={buildPayloadJSON()} />

                        <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2">
                            <DgisCatalogAutocomplete
                                name="diagnostico_cie10"
                                catalog="cie10"
                                codeOnly
                                placeholder="Buscar CIE-10 (ej. E11, diabetes, hipertensión — SUIVE-1)"
                                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-mono uppercase"
                            />
                            <input
                                name="summary"
                                required
                                placeholder="Resumen breve de valoración / evolución"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                        </div>

                        {specialty === 'nutricion' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    placeholder="Peso (kg)"
                                    value={fields.peso_kg ?? ''}
                                    onChange={(e) => setField('peso_kg', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Talla (cm)"
                                    value={fields.talla_cm ?? ''}
                                    onChange={(e) => setField('talla_cm', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="% Grasa corporal"
                                    value={fields.grasa_pct ?? ''}
                                    onChange={(e) => setField('grasa_pct', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Masa muscular (kg)"
                                    value={fields.masa_muscular_kg ?? ''}
                                    onChange={(e) => setField('masa_muscular_kg', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Cintura (cm)"
                                    value={fields.cintura_cm ?? ''}
                                    onChange={(e) => setField('cintura_cm', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Cadera (cm)"
                                    value={fields.cadera_cm ?? ''}
                                    onChange={(e) => setField('cadera_cm', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Meta calórica (kcal/día)"
                                    value={fields.meta_kcal ?? ''}
                                    onChange={(e) => setField('meta_kcal', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Plan alimentario"
                                    value={fields.plan_alimentario ?? ''}
                                    onChange={(e) => setField('plan_alimentario', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {specialty === 'odontologia' && (
                            <div className="space-y-2.5">
                                <OdontogramWidget value={odontogram} onChange={setOdontogram} />
                                <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                    <select
                                        value={fields.higiene_oral ?? 'buena'}
                                        onChange={(e) => setField('higiene_oral', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    >
                                        <option value="buena">Higiene oral: Buena</option>
                                        <option value="regular">Higiene oral: Regular</option>
                                        <option value="deficiente">Higiene oral: Deficiente</option>
                                    </select>
                                    <select
                                        value={fields.control_infecciones ?? 'verificado'}
                                        onChange={(e) => setField('control_infecciones', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    >
                                        <option value="verificado">Control de infecciones: Verificado</option>
                                        <option value="pendiente">Control de infecciones: Pendiente</option>
                                    </select>
                                    <input
                                        placeholder="Plan de tratamiento dental"
                                        value={fields.plan_tratamiento ?? ''}
                                        onChange={(e) => setField('plan_tratamiento', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                </div>
                            </div>
                        )}

                        {specialty === 'medicina_interna' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    placeholder="HbA1c (%) — NOM-015"
                                    value={fields.hba1c_pct ?? ''}
                                    onChange={(e) => setField('hba1c_pct', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Glucosa ayuno (mg/dL)"
                                    value={fields.glucosa_ayuno ?? ''}
                                    onChange={(e) => setField('glucosa_ayuno', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Presión Arterial (mmHg) — NOM-030"
                                    value={fields.ta_mmhg ?? ''}
                                    onChange={(e) => setField('ta_mmhg', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <select
                                    value={fields.pie_diabetico ?? 'sin_lesiones'}
                                    onChange={(e) => setField('pie_diabetico', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="sin_lesiones">Pie diabético: Sin lesiones</option>
                                    <option value="riesgo_moderado">Pie diabético: Riesgo moderado</option>
                                    <option value="ulcera_activa">Pie diabético: Úlcera activa</option>
                                </select>
                                <select
                                    value={fields.riesgo_cv ?? 'bajo'}
                                    onChange={(e) => setField('riesgo_cv', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="bajo">Riesgo CV: Bajo</option>
                                    <option value="moderado">Riesgo CV: Moderado</option>
                                    <option value="alto">Riesgo CV: Alto</option>
                                </select>
                                <input
                                    placeholder="Fondo de ojo / meta terapéutica"
                                    value={fields.meta_terapeutica ?? ''}
                                    onChange={(e) => setField('meta_terapeutica', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {specialty === 'fisioterapia' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    placeholder="Zona / región anatómica"
                                    value={fields.zona_anatomica ?? ''}
                                    onChange={(e) => setField('zona_anatomica', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    type="number"
                                    min={0}
                                    max={10}
                                    placeholder="Escala dolor EVA (0-10)"
                                    value={fields.dolor_eva ?? ''}
                                    onChange={(e) => setField('dolor_eva', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Fuerza muscular (Daniels 0-5)"
                                    value={fields.fuerza_daniels ?? ''}
                                    onChange={(e) => setField('fuerza_daniels', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Rango de movilidad (ROM)"
                                    value={fields.rom ?? ''}
                                    onChange={(e) => setField('rom', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Modalidad (electro, US, ejercicio)"
                                    value={fields.modalidad ?? ''}
                                    onChange={(e) => setField('modalidad', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="No. sesión y evolución"
                                    value={fields.sesion_evolucion ?? ''}
                                    onChange={(e) => setField('sesion_evolucion', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {specialty === 'obstetricia' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    type="date"
                                    title="FUM (Fecha Última Menstruación)"
                                    value={fields.fum ?? ''}
                                    onChange={(e) => setField('fum', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    type="date"
                                    title="FPP (Fecha Probable de Parto)"
                                    value={fields.fpp ?? ''}
                                    onChange={(e) => setField('fpp', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Semanas gestación (SDG)"
                                    value={fields.sdg ?? ''}
                                    onChange={(e) => setField('sdg', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <select
                                    value={fields.trimestre ?? '1'}
                                    onChange={(e) => setField('trimestre', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="1">1er Trimestre</option>
                                    <option value="2">2do Trimestre</option>
                                    <option value="3">3er Trimestre</option>
                                    <option value="puerperio">Puerperio / Recién Nacido</option>
                                </select>
                                <input
                                    placeholder="GPCA (ej. G2 P1 C0 A0)"
                                    value={fields.gpca ?? ''}
                                    onChange={(e) => setField('gpca', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Altura fondo uterino (cm) / FCF (lpm)"
                                    value={fields.afu_fcf ?? ''}
                                    onChange={(e) => setField('afu_fcf', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <select
                                    value={fields.riesgo_obstetrico ?? 'bajo'}
                                    onChange={(e) => setField('riesgo_obstetrico', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="bajo">Riesgo obstétrico: Bajo</option>
                                    <option value="moderado">Riesgo obstétrico: Moderado</option>
                                    <option value="alto">Riesgo obstétrico: Alto</option>
                                </select>
                                <input
                                    placeholder="Partograma / Tamiz neonatal / RN"
                                    value={fields.partograma_tamiz ?? ''}
                                    onChange={(e) => setField('partograma_tamiz', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {specialty === 'planificacion_familiar' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <select
                                    value={fields.consejeria_confidencial ?? 'otorgada'}
                                    onChange={(e) => setField('consejeria_confidencial', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="otorgada">Consejería confidencial: Otorgada</option>
                                    <option value="seguimiento">Consejería: Seguimiento</option>
                                </select>
                                <select
                                    value={fields.categoria_metodo ?? 'temporal_hormonal'}
                                    onChange={(e) => setField('categoria_metodo', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="temporal_hormonal">Método temporal hormonal</option>
                                    <option value="larc_diu_implante">LARC (DIU / SIU / Implante)</option>
                                    <option value="barrera">Método de barrera</option>
                                    <option value="permanente_otb_vasectomia">Permanente (OTB / Vasectomía)</option>
                                    <option value="emergencia">Anticoncepción de emergencia</option>
                                </select>
                                <input
                                    placeholder="Método específico prescrito / aplicado"
                                    value={fields.metodo_especifico ?? ''}
                                    onChange={(e) => setField('metodo_especifico', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <select
                                    value={fields.consentimiento_firmado ?? 'si'}
                                    onChange={(e) => setField('consentimiento_firmado', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="si">Consentimiento informado firmado: Sí</option>
                                    <option value="no_aplica">Consentimiento: No aplica al método</option>
                                    <option value="pendiente">Consentimiento: Pendiente</option>
                                </select>
                                <input
                                    type="date"
                                    title="Fecha de aplicación / inicio"
                                    value={fields.fecha_aplicacion ?? ''}
                                    onChange={(e) => setField('fecha_aplicacion', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Seguimiento / retiro / referencia infertilidad"
                                    value={fields.seguimiento_infertilidad ?? ''}
                                    onChange={(e) => setField('seguimiento_infertilidad', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {(specialty === 'pediatria' || specialty === 'medicina_familiar') && (
                            <div className="space-y-3">
                                <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                    <select
                                        value={fields.grupo_edad ?? 'lactante_1_11m'}
                                        onChange={(e) => setField('grupo_edad', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    >
                                        <option value="neonatal_7d">Neonatal · 7 días (NOM-031)</option>
                                        <option value="neonatal_28d">Neonatal · 28 días (NOM-031)</option>
                                        <option value="lactante_1_11m">Lactante 1–11m (bimestral)</option>
                                        <option value="preescolar_1_4a">1–4 años (anual)</option>
                                        <option value="escolar_5_mas">5+ años / Integral familiar</option>
                                    </select>
                                    <input
                                        placeholder="Peso (kg) / Percentil OMS"
                                        value={fields.peso_percentil ?? ''}
                                        onChange={(e) => setField('peso_percentil', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        placeholder="Talla (cm) / Perímetro cefálico (cm)"
                                        value={fields.talla_pc ?? ''}
                                        onChange={(e) => setField('talla_pc', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <select
                                        value={fields.estado_nutricional ?? 'eutrofico'}
                                        onChange={(e) => setField('estado_nutricional', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    >
                                        <option value="eutrofico">Nutrición: Eutrófico (normal)</option>
                                        <option value="riesgo_desnutricion">Riesgo de desnutrición</option>
                                        <option value="desnutricion_leve">Desnutrición leve</option>
                                        <option value="desnutricion_mod_sev">Desnutrición moderada/severa</option>
                                        <option value="sobrepeso">Sobrepeso</option>
                                        <option value="obesidad">Obesidad</option>
                                    </select>
                                    <select
                                        value={fields.edi_resultado ?? 'normal_verde'}
                                        onChange={(e) => setField('edi_resultado', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    >
                                        <option value="normal_verde">EDI: Normal (Verde)</option>
                                        <option value="rezago_amarillo">EDI: Rezago (Amarillo)</option>
                                        <option value="riesgo_retraso_rojo">EDI: Riesgo de retraso (Rojo)</option>
                                    </select>
                                    <select
                                        value={fields.ortolani_barlow ?? 'negativo'}
                                        onChange={(e) => setField('ortolani_barlow', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    >
                                        <option value="negativo">Ortolani/Barlow: Negativo</option>
                                        <option value="sospechoso">Ortolani/Barlow: Sospechoso DDC</option>
                                        <option value="no_aplica">Ortolani/Barlow: No aplica (&gt;1a)</option>
                                    </select>
                                    <select
                                        value={fields.ira_eda_alarma ?? 'ausentes'}
                                        onChange={(e) => setField('ira_eda_alarma', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    >
                                        <option value="ausentes">Signos alarma IRA/EDA: Ausentes</option>
                                        <option value="presentes_referir">Signos alarma IRA/EDA: Presentes</option>
                                    </select>
                                    <input
                                        placeholder="Lactancia materna / Ablactación"
                                        value={fields.lactancia ?? ''}
                                        onChange={(e) => setField('lactancia', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        placeholder="Vitamina A / Hierro / Desparasitación"
                                        value={fields.suplementacion ?? ''}
                                        onChange={(e) => setField('suplementacion', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        placeholder="Tamiz visual/auditivo y fontanelas"
                                        value={fields.tamiz_fontanelas ?? ''}
                                        onChange={(e) => setField('tamiz_fontanelas', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs sm:col-span-2"
                                    />
                                    <input
                                        placeholder="CIE-10 sugerido: Z00.1 (Niño sano)"
                                        value={fields.nota_cie10 ?? 'Z00.1'}
                                        onChange={(e) => setField('nota_cie10', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        placeholder="Desarrollo psicomotor / Consejería prevención de accidentes y VSO"
                                        value={fields.desarrollo ?? ''}
                                        onChange={(e) => setField('desarrollo', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs sm:col-span-3"
                                    />
                                </div>
                                <VaccinationCardWidget pacienteId={patientId} canWrite={true} />
                            </div>
                        )}

                        {specialty === 'medicina_estetica' && (
                            <div className="space-y-2.5">
                                <div className="rounded-xl border border-slate-200 bg-white p-3">
                                    <div className="mb-1.5 text-xs font-semibold text-slate-800">
                                        Mapa Facial Interactivo (selecciona las zonas tratadas)
                                    </div>
                                    <div className="flex flex-wrap gap-1.5">
                                        {FACIAL_ZONES.map((zone) => {
                                            const selected = (fields.zonas_faciales ?? '')
                                                .split(',')
                                                .map((z) => z.trim())
                                                .filter(Boolean);
                                            const active = selected.includes(zone);
                                            return (
                                                <button
                                                    key={zone}
                                                    type="button"
                                                    onClick={() => {
                                                        const next = active
                                                            ? selected.filter((z) => z !== zone)
                                                            : [...selected, zone];
                                                        setField('zonas_faciales', next.join(', '));
                                                    }}
                                                    className={`rounded-full border px-2.5 py-1 text-[11px] font-medium transition ${
                                                        active
                                                            ? 'border-clinical-600 bg-clinical-600 text-white'
                                                            : 'border-slate-300 bg-slate-50 text-slate-700 hover:bg-slate-100'
                                                    }`}
                                                >
                                                    {zone}
                                                </button>
                                            );
                                        })}
                                    </div>
                                </div>
                                <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                    <input
                                        placeholder="Producto / Insumo aplicado"
                                        value={fields.insumo ?? ''}
                                        onChange={(e) => setField('insumo', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        placeholder="Lote y caducidad"
                                        value={fields.lote_caducidad ?? ''}
                                        onChange={(e) => setField('lote_caducidad', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        placeholder="Unidades / mL aplicados"
                                        value={fields.unidades_ml ?? ''}
                                        onChange={(e) => setField('unidades_ml', e.target.value)}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                </div>
                            </div>
                        )}

                        {specialty === 'psicologia' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    type="number"
                                    min={0}
                                    max={27}
                                    placeholder="Escala PHQ-9 Depresión (0-27)"
                                    value={fields.phq9 ?? ''}
                                    onChange={(e) => setField('phq9', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    type="number"
                                    min={0}
                                    max={21}
                                    placeholder="Escala GAD-7 Ansiedad (0-21)"
                                    value={fields.gad7 ?? ''}
                                    onChange={(e) => setField('gad7', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <select
                                    value={fields.riesgo_suicida ?? 'nulo'}
                                    onChange={(e) => setField('riesgo_suicida', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="nulo">Riesgo autolesivo: Nulo</option>
                                    <option value="bajo">Riesgo autolesivo: Bajo</option>
                                    <option value="moderado">Riesgo autolesivo: Moderado</option>
                                    <option value="alto">Riesgo autolesivo: Alto (protocolo)</option>
                                </select>
                                <input
                                    placeholder="Plan psicoterapéutico / seguimiento farmacológico"
                                    value={fields.plan_terapeutico ?? ''}
                                    onChange={(e) => setField('plan_terapeutico', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs sm:col-span-3"
                                />
                            </div>
                        )}

                        {specialty === 'tricologia' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    placeholder="Escala Norwood / Ludwig"
                                    value={fields.escala_alopecia ?? ''}
                                    onChange={(e) => setField('escala_alopecia', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Hallazgos tricoscopía / densidad"
                                    value={fields.tricoscopia ?? ''}
                                    onChange={(e) => setField('tricoscopia', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Tratamiento capilar / sesiones"
                                    value={fields.tratamiento_capilar ?? ''}
                                    onChange={(e) => setField('tratamiento_capilar', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {specialty === 'anestesiologia' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <select
                                    value={fields.asa ?? 'ASA I'}
                                    onChange={(e) => setField('asa', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="ASA I">Riesgo ASA I</option>
                                    <option value="ASA II">Riesgo ASA II</option>
                                    <option value="ASA III">Riesgo ASA III</option>
                                    <option value="ASA IV">Riesgo ASA IV</option>
                                    <option value="ASA V">Riesgo ASA V</option>
                                </select>
                                <select
                                    value={fields.mallampati ?? 'I'}
                                    onChange={(e) => setField('mallampati', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="I">Mallampati I</option>
                                    <option value="II">Mallampati II</option>
                                    <option value="III">Mallampati III</option>
                                    <option value="IV">Mallampati IV</option>
                                </select>
                                <input
                                    placeholder="Técnica anestésica (general, bloqueo, sedación)"
                                    value={fields.tecnica_anestesica ?? ''}
                                    onChange={(e) => setField('tecnica_anestesica', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Registro transanestésico (fármacos, dosis, signos)"
                                    value={fields.transanestesico ?? ''}
                                    onChange={(e) => setField('transanestesico', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs sm:col-span-2"
                                />
                                <input
                                    type="number"
                                    min={0}
                                    max={10}
                                    placeholder="Aldrete postanestésico (0-10)"
                                    value={fields.aldrete ?? ''}
                                    onChange={(e) => setField('aldrete', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {specialty === 'oncologia' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    placeholder="Estadio TNM / Tamizaje (NOM-041)"
                                    value={fields.estadio_tnm ?? ''}
                                    onChange={(e) => setField('estadio_tnm', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    type="number"
                                    min={0}
                                    max={10}
                                    placeholder="Escala de dolor EVA (0-10)"
                                    value={fields.dolor_eva ?? ''}
                                    onChange={(e) => setField('dolor_eva', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <select
                                    value={fields.ecog ?? '0'}
                                    onChange={(e) => setField('ecog', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                >
                                    <option value="0">ECOG 0 (Asintomático)</option>
                                    <option value="1">ECOG 1 (Sintomático ambulatorio)</option>
                                    <option value="2">ECOG 2 (&lt;50% en cama)</option>
                                    <option value="3">ECOG 3 (&gt;50% en cama)</option>
                                    <option value="4">ECOG 4 (Encamado 100%)</option>
                                </select>
                                <input
                                    placeholder="Esquema quimioterapia / ciclo"
                                    value={fields.esquema_quimio ?? ''}
                                    onChange={(e) => setField('esquema_quimio', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs sm:col-span-2"
                                />
                                <input
                                    placeholder="Directrices anticipadas / Cuidados paliativos"
                                    value={fields.directrices_anticipadas ?? ''}
                                    onChange={(e) => setField('directrices_anticipadas', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                            </div>
                        )}

                        {specialty === 'hemodialisis' && (
                            <div className="grid gap-2.5 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
                                <input
                                    placeholder="Peso seco (kg) / Pre-diálisis (kg)"
                                    value={fields.peso_seco_pre ?? ''}
                                    onChange={(e) => setField('peso_seco_pre', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Peso post-diálisis (kg) / UF total (mL)"
                                    value={fields.peso_post_uf ?? ''}
                                    onChange={(e) => setField('peso_post_uf', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Flujo sangre Qb (mL/min) / Duración"
                                    value={fields.qb_duracion ?? ''}
                                    onChange={(e) => setField('qb_duracion', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <input
                                    placeholder="Acceso vascular (FAV / Catéter)"
                                    value={fields.acceso_vascular ?? ''}
                                    onChange={(e) => setField('acceso_vascular', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                />
                                <select
                                    value={fields.serologias ?? 'negativas_vigentes'}
                                    onChange={(e) => setField('serologias', e.target.value)}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs sm:col-span-2"
                                >
                                    <option value="negativas_vigentes">Serologías VHB/VHC/VIH: Negativas vigentes</option>
                                    <option value="vhb_positivo">VHB Positivo (máquina aislada)</option>
                                    <option value="vhc_positivo">VHC Positivo</option>
                                    <option value="pendiente_actualizacion">Pendiente actualización semestral</option>
                                </select>
                            </div>
                        )}

                        <div className="flex justify-end">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-clinical-600 px-4 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Guardando...' : `Guardar registro (${SPECIALTY_META[specialty].label})`}
                            </button>
                        </div>
                    </>
                )}
            </Form>

            <div className="mt-5 space-y-3 text-xs">
                {safeRecords.length === 0 ? (
                    <p className="text-slate-400">Sin registros de especialidad capturados para este paciente.</p>
                ) : (
                    Object.entries(
                        safeRecords.reduce<Record<string, SpecialtyRecordItem[]>>((acc, item) => {
                            (acc[item.specialty_key] ??= []).push(item);
                            return acc;
                        }, {}),
                    ).map(([specKey, items]) => (
                        <div key={specKey} className="space-y-2 rounded-xl border border-slate-200 bg-slate-50/40 p-3.5">
                            <div className="flex items-center justify-between">
                                <span className="font-bold text-slate-900">
                                    {SPECIALTY_META[specKey as SpecialtyKey]?.label ?? specKey} ({items.length})
                                </span>
                                <span className="font-mono text-[10px] text-slate-500">
                                    {items[0]?.norma_ref}
                                </span>
                            </div>
                            {items.map((rec) => {
                                const entries = formatSpecialtyPayloadEntries(rec.payload_json);
                                return (
                                    <div key={rec.id} className="rounded-lg border border-slate-100 bg-white px-3 py-2.5">
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <span className="font-semibold text-slate-900">
                                                {rec.summary ?? 'Valoración de especialidad'}
                                            </span>
                                            {rec.diagnostico_cie10 && (
                                                <span className="rounded bg-indigo-50 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-indigo-800">
                                                    CIE-10: {rec.diagnostico_cie10}
                                                </span>
                                            )}
                                        </div>
                                        {entries.length > 0 && (
                                            <div className="mt-2 flex flex-wrap gap-1.5">
                                                {entries.map((e) => (
                                                    <span
                                                        key={e.label}
                                                        className="rounded-md border border-slate-200 bg-slate-50 px-2 py-0.5 text-[11px] text-slate-700"
                                                    >
                                                        <strong className="capitalize">{e.label}:</strong> {e.value}
                                                    </span>
                                                ))}
                                            </div>
                                        )}
                                        <div className="mt-1.5 text-[10px] text-slate-400">
                                            {new Date(rec.created_at).toLocaleString('es-MX')} · SHA-256:{' '}
                                            <span className="font-mono">{rec.signature_hash.slice(0, 12)}…</span>
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    ))
                )}
            </div>
        </section>
    );
}
