import { Form } from '@inertiajs/react';
import { useState } from 'react';
import OdontogramWidget, { type ToothStatus } from './OdontogramWidget';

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

type SpecialtyKey = 'nutricion' | 'odontologia' | 'medicina_interna' | 'fisioterapia';

const SPECIALTY_META: Record<SpecialtyKey, { label: string; norma: string }> = {
    nutricion: { label: 'Nutrición', norma: 'NOM-008-SSA3-2017' },
    odontologia: { label: 'Odontología', norma: 'NOM-013-SSA2-2015' },
    medicina_interna: { label: 'Medicina Interna', norma: 'NOM-015 / NOM-030 (SUIVE)' },
    fisioterapia: { label: 'Fisioterapia y Rehab.', norma: 'NOM-015-SSA3-2012' },
};

export default function SpecialtyTemplatesCard({
    patientId,
    records = [],
}: {
    patientId: number;
    records?: SpecialtyRecordItem[] | null;
}) {
    const safeRecords = records ?? [];
    const [specialty, setSpecialty] = useState<SpecialtyKey>('nutricion');
    const [fields, setFields] = useState<Record<string, string>>({});
    const [odontogram, setOdontogram] = useState<Record<string, ToothStatus>>({});

    const setField = (k: string, v: string) => setFields((prev) => ({ ...prev, [k]: v }));

    const buildPayloadJSON = () => {
        if (specialty === 'odontologia') {
            return JSON.stringify({ ...fields, odontograma: odontogram });
        }
        return JSON.stringify(fields);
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

                        <div className="grid gap-2 sm:grid-cols-2">
                            <input
                                name="diagnostico_cie10"
                                placeholder="Código CIE-10 (ej. E11, I10, K02, M54.5 — alimenta SUIVE-1)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-mono uppercase"
                            />
                            <input
                                name="summary"
                                required
                                placeholder="Resumen breve de valoración / evolución"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                        </div>

                        {specialty === 'nutricion' && (
                            <div className="grid gap-2 sm:grid-cols-4">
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
                                <div className="grid gap-2 sm:grid-cols-3">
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
                            <div className="grid gap-2 sm:grid-cols-3">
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
                            <div className="grid gap-2 sm:grid-cols-3">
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

            <div className="mt-4 space-y-2 text-xs">
                {safeRecords.length === 0 ? (
                    <p className="text-slate-400">Sin registros de especialidad capturados para este paciente.</p>
                ) : (
                    safeRecords.map((rec) => (
                        <div key={rec.id} className="rounded-xl border border-slate-100 px-3.5 py-2.5">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <span className="font-semibold text-slate-900">
                                    {SPECIALTY_META[rec.specialty_key as SpecialtyKey]?.label ?? rec.specialty_key} ·{' '}
                                    <span className="font-normal text-slate-500">{rec.norma_ref}</span>
                                </span>
                                {rec.diagnostico_cie10 && (
                                    <span className="rounded bg-indigo-50 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-indigo-800">
                                        CIE-10: {rec.diagnostico_cie10}
                                    </span>
                                )}
                            </div>
                            {rec.summary && <div className="mt-1 text-slate-700">{rec.summary}</div>}
                            <div className="mt-0.5 text-[11px] text-slate-500">
                                {new Date(rec.created_at).toLocaleString('es-MX')} · SHA-256:{' '}
                                <span className="font-mono">{rec.signature_hash.slice(0, 12)}…</span>
                            </div>
                        </div>
                    ))
                )}
            </div>
        </section>
    );
}
