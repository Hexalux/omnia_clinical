import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { PaperclipIcon } from '../../components/UiIcons';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Estudio = { id: number; codigo: string; nombre: string; area: string; precio_base: number };
type Proveedor = { id: number; nombre: string; rfc: string | null; sla_entrega_horas: number };
type Convenio = { id: number; proveedor_id: number; estudio_id: number; costo_pactado: number };
type Muestra = { id: number; orden_id: number; codigo_etiqueta: string; muestra_tipo: string; estado: string };
type LabOrden = { id: number; folio: string | null; paciente_id: number; prioridad: string | null; estado: string };

type LoincStudy = {
    id: number;
    codigo_interno: string;
    nombre_comercial: string;
    es_perfil: boolean;
    indicaciones_paciente: string;
    analitos_count: number;
    analitos_loinc?: string[];
    tipos_muestra?: string[];
    tubos?: string[];
};

type LabTubeGroup = {
    tipo_muestra: string;
    tubo: string;
    cantidad: number;
};

type WorksheetRow = {
    id: number;
    orden_id: number;
    paciente_id: number;
    analito_id: number;
    codigo_loinc: string;
    nombre_estandar: string;
    tipo_muestra: string;
    rango_min_aplicado: number | null;
    rango_max_aplicado: number | null;
    unidad_aplicada: string;
    metodo_utilizado: string;
    valor_numerico: number | null;
    fuera_de_rango: 'PENDIENTE' | 'BAJO' | 'NORMAL' | 'ALTO' | string;
};

type WorksheetPayload = {
    orden_id: number;
    tubos: LabTubeGroup[];
    analitos: WorksheetRow[];
};

function flagBadgeClass(flag: string): string {
    if (flag === 'ALTO') return 'border-rose-200 bg-rose-50 text-rose-700';
    if (flag === 'BAJO') return 'border-amber-200 bg-amber-50 text-amber-800';
    if (flag === 'NORMAL') return 'border-emerald-200 bg-emerald-50 text-emerald-700';
    return 'border-slate-200 bg-slate-100 text-slate-600';
}

export default function ClinicalLaboratory({
    estudios = [],
    proveedores = [],
    convenios = [],
    muestras = [],
    ordenes = [],
    loinc_studies = [],
}: {
    estudios?: Estudio[] | null;
    proveedores?: Proveedor[] | null;
    convenios?: Convenio[] | null;
    muestras?: Muestra[] | null;
    ordenes?: LabOrden[] | null;
    loinc_studies?: LoincStudy[] | null;
}) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast =
        (typeof flash?.toast === 'string' && flash.toast) ||
        (typeof page.props.status === 'string' && page.props.status) ||
        null;

    const safeEstudios = estudios ?? [];
    const safeProveedores = proveedores ?? [];
    const safeConvenios = convenios ?? [];
    const safeMuestras = muestras ?? [];
    const safeOrdenes = ordenes ?? [];
    const safeLoincStudies = loinc_studies ?? [];

    const [activeOrder, setActiveOrder] = useState<LabOrden | null>(null);
    const [worksheet, setWorksheet] = useState<WorksheetPayload | null>(null);
    const [selectedStudyCodes, setSelectedStudyCodes] = useState<string[]>(['QS6']);
    const [expandSex, setExpandSex] = useState<'A' | 'M' | 'F'>('A');
    const [loadingSheet, setLoadingSheet] = useState(false);
    const [captureDrafts, setCaptureDrafts] = useState<Record<number, string>>({});
    const [sheetError, setSheetError] = useState<string | null>(null);
    const [showAttachOrderId, setShowAttachOrderId] = useState<number | null>(null);

    const openWorksheet = async (orden: LabOrden) => {
        setActiveOrder(orden);
        setSheetError(null);
        setLoadingSheet(true);
        try {
            const res = await fetch(`/laboratorio/ordenes/${orden.id}/hoja-trabajo`, {
                headers: { Accept: 'application/json' },
            });
            if (res.ok) {
                const data = (await res.json()) as WorksheetPayload;
                setWorksheet(data);
            } else {
                setSheetError('No se pudo cargar la hoja de trabajo.');
            }
        } catch {
            setSheetError('Error de red al consultar la hoja de trabajo.');
        } finally {
            setLoadingSheet(false);
        }
    };

    const toggleStudyCode = (code: string) => {
        setSelectedStudyCodes((prev) =>
            prev.includes(code) ? prev.filter((c) => c !== code) : [...prev, code],
        );
    };

    const expandOrder = async () => {
        if (!activeOrder || selectedStudyCodes.length === 0) return;
        setLoadingSheet(true);
        setSheetError(null);
        try {
            const res = await fetch(`/laboratorio/ordenes/${activeOrder.id}/desglosar`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    Accept: 'application/json',
                },
                body: JSON.stringify({
                    paciente_id: activeOrder.paciente_id,
                    sexo: expandSex,
                    edad_dias: 10950,
                    study_codes: selectedStudyCodes,
                }),
            });
            if (res.ok) {
                const data = (await res.json()) as WorksheetPayload;
                setWorksheet(data);
            } else {
                setSheetError('No se pudo desglosar la orden con los perfiles seleccionados.');
            }
        } catch {
            setSheetError('Error de red al desglosar la orden.');
        } finally {
            setLoadingSheet(false);
        }
    };

    const captureAnalyte = async (rowId: number) => {
        const raw = captureDrafts[rowId];
        const parsed = parseFloat(raw ?? '');
        if (Number.isNaN(parsed)) return;
        setSheetError(null);
        try {
            const res = await fetch(`/laboratorio/resultados/${rowId}/capturar`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    Accept: 'application/json',
                },
                body: JSON.stringify({ valor_numerico: parsed }),
            });
            if (res.ok) {
                const updated = (await res.json()) as WorksheetRow;
                setWorksheet((prev) =>
                    prev
                        ? {
                              ...prev,
                              analitos: prev.analitos.map((r) => (r.id === updated.id ? updated : r)),
                          }
                        : prev,
                );
            } else {
                setSheetError('No se pudo guardar el valor del analito.');
            }
        } catch {
            setSheetError('Error de red al guardar el resultado.');
        }
    };

    return (
        <ClinicalLayout title="Laboratorio Clínico, Muestras y Maquila">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                        {toast}
                    </div>
                )}

                {/* Compact KPI Strip */}
                <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                    <div className="rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
                        <div className="text-xs font-bold uppercase tracking-wide text-slate-500">
                            Perfiles LOINC
                        </div>
                        <div className="mt-1 text-2xl font-extrabold tabular-nums text-clinical-700">
                            {safeLoincStudies.length}
                        </div>
                    </div>
                    <div className="rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
                        <div className="text-xs font-bold uppercase tracking-wide text-slate-500">
                            Órdenes
                        </div>
                        <div className="mt-1 text-2xl font-extrabold tabular-nums text-slate-900">
                            {safeOrdenes.length}
                        </div>
                    </div>
                    <div className="rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
                        <div className="text-xs font-bold uppercase tracking-wide text-slate-500">
                            Muestras
                        </div>
                        <div className="mt-1 text-2xl font-extrabold tabular-nums text-sky-700">
                            {safeMuestras.length}
                        </div>
                    </div>
                    <div className="rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
                        <div className="text-xs font-bold uppercase tracking-wide text-slate-500">
                            Proveedores / Maquila
                        </div>
                        <div className="mt-1 text-2xl font-extrabold tabular-nums text-emerald-700">
                            {safeProveedores.length}
                        </div>
                    </div>
                </div>

                {/* Catálogo Oficial LOINC / NOM-007-SSA3-2011 */}
                <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <h2 className="text-sm font-bold text-slate-900">
                                Catálogo de Laboratorio MX (LOINC / NOM-007-SSA3-2011)
                            </h2>
                            <p className="text-xs text-slate-500">
                                Perfiles comerciales con indicaciones de ayuno y tubos requeridos; se desglosan sin duplicados al procesar la orden.
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <Form action="/laboratorio/catalogo/sembrar" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-xl border border-clinical-200 bg-clinical-50 px-3 py-1.5 text-xs font-semibold text-clinical-800 hover:bg-clinical-100 disabled:opacity-50"
                                    >
                                        {processing ? 'Sincronizando...' : 'Sincronizar catálogo LOINC'}
                                    </button>
                                )}
                            </Form>
                            <Link
                                href="/catalogos"
                                className="rounded-xl border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                            >
                                Ver en Catálogos
                            </Link>
                            <Link
                                href="/expediente"
                                className="rounded-xl bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white"
                            >
                                Volver al expediente
                            </Link>
                        </div>
                    </div>

                    <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
                        {safeLoincStudies.map((s) => (
                            <div
                                key={s.id}
                                className="flex flex-col justify-between rounded-xl border border-slate-200 bg-slate-50/60 p-3 text-xs"
                            >
                                <div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="font-mono text-xs font-bold text-clinical-700">
                                            {s.codigo_interno}
                                        </span>
                                        <span className="rounded-full border border-slate-200 bg-white px-2 py-0.5 text-xs font-semibold text-slate-600">
                                            {s.analitos_count} analitos
                                        </span>
                                    </div>
                                    <div className="mt-1.5 font-semibold text-slate-900">{s.nombre_comercial}</div>
                                    {s.indicaciones_paciente && (
                                        <p className="mt-1 text-xs text-slate-500">{s.indicaciones_paciente}</p>
                                    )}
                                </div>
                                {s.tubos && s.tubos.length > 0 && (
                                    <div className="mt-2 flex flex-wrap gap-1 border-t border-slate-200/70 pt-2">
                                        {s.tubos.map((t) => (
                                            <span
                                                key={t}
                                                className="rounded-md bg-white px-1.5 py-0.5 text-xs font-medium text-slate-700 border border-slate-200"
                                            >
                                                {t}
                                            </span>
                                        ))}
                                    </div>
                                )}
                            </div>
                        ))}
                    </div>
                </section>

                {/* Órdenes de laboratorio: Hoja LOINC + Adjuntar PDF */}
                <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                    <h2 className="text-sm font-bold text-slate-900">
                        Órdenes de laboratorio ({safeOrdenes.length})
                    </h2>
                    <p className="mt-1 text-xs text-slate-500">
                        Abre la hoja de trabajo LOINC para desglosar perfiles sin duplicados y capturar resultados con semáforo en tiempo real, o adjunta un PDF/imagen.
                    </p>
                    <div className="mt-4 space-y-2.5">
                        {safeOrdenes.length === 0 ? (
                            <p className="rounded-xl border border-dashed border-slate-200 p-4 text-center text-xs text-slate-400">
                                Sin órdenes de laboratorio registradas.
                            </p>
                        ) : (
                            safeOrdenes.map((o) => (
                                <div
                                    key={o.id}
                                    className="rounded-xl border border-slate-200 bg-slate-50/50 p-3 text-xs"
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <div>
                                            <div className="font-semibold text-slate-900">
                                                Orden #{o.id} {o.folio ? `· ${o.folio}` : ''}
                                            </div>
                                            <div className="text-xs text-slate-500">
                                                Paciente #{o.paciente_id} · Estado: <strong className="capitalize">{o.estado}</strong>
                                            </div>
                                        </div>
                                        <div className="flex flex-wrap items-center gap-2">
                                            <button
                                                type="button"
                                                onClick={() => openWorksheet(o)}
                                                className="rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700"
                                            >
                                                Hoja LOINC
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    setShowAttachOrderId((prev) => (prev === o.id ? null : o.id))
                                                }
                                                className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                            >
                                                <PaperclipIcon className="h-3.5 w-3.5" />
                                                <span>Adjuntar PDF</span>
                                            </button>
                                        </div>
                                    </div>

                                    {showAttachOrderId === o.id && (
                                        <form
                                            action={`/laboratorio/ordenes/${o.id}/adjuntos`}
                                            method="post"
                                            encType="multipart/form-data"
                                            className="mt-3 grid items-center gap-2 border-t border-slate-200 pt-3 sm:grid-cols-4"
                                        >
                                            <select
                                                name="category"
                                                defaultValue="lab_own"
                                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            >
                                                <option value="lab_own">Laboratorio propio</option>
                                                <option value="lab_external">Laboratorio externo</option>
                                                <option value="radiology_imaging">Radiografía / Imagen</option>
                                            </select>
                                            <input
                                                name="title"
                                                required
                                                placeholder="Título del resultado"
                                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            />
                                            <input
                                                name="file"
                                                type="file"
                                                required
                                                accept="application/pdf,image/jpeg,image/png,image/webp"
                                                className="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs"
                                            />
                                            <button
                                                type="submit"
                                                className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
                                            >
                                                Subir resultado
                                            </button>
                                        </form>
                                    )}
                                </div>
                            ))
                        )}
                    </div>
                </section>

                {/* Hoja de Trabajo LOINC Activa */}
                {activeOrder && (
                    <section className="rounded-2xl border border-clinical-200 bg-white p-5 shadow-sm">
                        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
                            <div>
                                <h3 className="text-sm font-bold text-slate-900">
                                    Hoja de trabajo LOINC — Orden #{activeOrder.id}{' '}
                                    {activeOrder.folio ? `(${activeOrder.folio})` : ''}
                                </h3>
                                <p className="text-xs text-slate-500">
                                    Paciente #{activeOrder.paciente_id} · Los analitos repetidos entre perfiles se deduplican automáticamente.
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => {
                                    setActiveOrder(null);
                                    setWorksheet(null);
                                }}
                                className="rounded-lg border border-slate-200 px-3 py-1 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                            >
                                Cerrar
                            </button>
                        </div>

                        {sheetError && (
                            <div className="mt-3 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700">
                                {sheetError}
                            </div>
                        )}

                        <div className="mt-3 rounded-xl border border-slate-200 bg-slate-50/70 p-3">
                            <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                                <span className="text-xs font-bold uppercase tracking-wide text-slate-600">
                                    Desglosar por perfiles / estudios
                                </span>
                                <div className="flex items-center gap-2">
                                    <select
                                        value={expandSex}
                                        onChange={(e) => setExpandSex(e.target.value as 'A' | 'M' | 'F')}
                                        className="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs"
                                    >
                                        <option value="A">Sexo: General (A)</option>
                                        <option value="M">Masculino (M)</option>
                                        <option value="F">Femenino (F)</option>
                                    </select>
                                    <button
                                        type="button"
                                        disabled={loadingSheet || selectedStudyCodes.length === 0}
                                        onClick={expandOrder}
                                        className="rounded-lg bg-clinical-600 px-3 py-1 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                    >
                                        {loadingSheet ? 'Procesando...' : 'Desglosar analitos'}
                                    </button>
                                </div>
                            </div>
                            <div className="flex flex-wrap gap-1.5">
                                {safeLoincStudies.map((s) => {
                                    const active = selectedStudyCodes.includes(s.codigo_interno);
                                    return (
                                        <button
                                            key={s.codigo_interno}
                                            type="button"
                                            onClick={() => toggleStudyCode(s.codigo_interno)}
                                            className={`rounded-lg border px-2.5 py-1 text-xs font-semibold transition ${
                                                active
                                                    ? 'border-clinical-600 bg-clinical-600 text-white'
                                                    : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-100'
                                            }`}
                                        >
                                            {s.codigo_interno} · {s.nombre_comercial}
                                        </button>
                                    );
                                })}
                            </div>
                        </div>

                        {worksheet && worksheet.tubos && worksheet.tubos.length > 0 && (
                            <div className="mt-3 flex flex-wrap items-center gap-2">
                                <span className="text-xs font-bold uppercase text-slate-500">Tubos sugeridos:</span>
                                {worksheet.tubos.map((t) => (
                                    <span
                                        key={t.tipo_muestra}
                                        className="rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 text-xs font-semibold text-indigo-800"
                                    >
                                        {t.tubo} ({t.cantidad} analitos)
                                    </span>
                                ))}
                            </div>
                        )}

                        <div className="mt-4 overflow-x-auto">
                            <table className="w-full text-left text-xs">
                                <thead>
                                    <tr className="border-b border-slate-200 text-xs uppercase tracking-wide text-slate-500">
                                        <th className="py-2 pr-3">LOINC</th>
                                        <th className="py-2 pr-3">Analito</th>
                                        <th className="py-2 pr-3">Intervalo ref.</th>
                                        <th className="py-2 pr-3">Método</th>
                                        <th className="py-2 pr-3">Resultado</th>
                                        <th className="py-2">Estado</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {!worksheet || !worksheet.analitos || worksheet.analitos.length === 0 ? (
                                        <tr>
                                            <td colSpan={6} className="py-5 text-center text-slate-400">
                                                Selecciona uno o más perfiles arriba y pulsa &quot;Desglosar analitos&quot;.
                                            </td>
                                        </tr>
                                    ) : (
                                        worksheet.analitos.map((row) => (
                                            <tr key={row.id}>
                                                <td className="py-2 pr-3 font-mono text-xs text-slate-600">
                                                    {row.codigo_loinc}
                                                </td>
                                                <td className="py-2 pr-3 font-semibold text-slate-900">
                                                    {row.nombre_estandar}
                                                </td>
                                                <td className="py-2 pr-3 font-mono text-xs text-slate-600">
                                                    {row.rango_min_aplicado ?? '—'} – {row.rango_max_aplicado ?? '—'}{' '}
                                                    {row.unidad_aplicada}
                                                </td>
                                                <td className="py-2 pr-3 text-xs text-slate-500">
                                                    {row.metodo_utilizado || '—'}
                                                </td>
                                                <td className="py-2 pr-3">
                                                    <div className="flex items-center gap-1.5">
                                                        <input
                                                            type="number"
                                                            step="any"
                                                            value={
                                                                captureDrafts[row.id] ??
                                                                (row.valor_numerico != null
                                                                    ? String(row.valor_numerico)
                                                                    : '')
                                                            }
                                                            onChange={(e) =>
                                                                setCaptureDrafts((prev) => ({
                                                                    ...prev,
                                                                    [row.id]: e.target.value,
                                                                }))
                                                            }
                                                            className="w-24 rounded-lg border border-slate-300 px-2 py-1 font-mono text-xs"
                                                            placeholder={row.unidad_aplicada}
                                                        />
                                                        <button
                                                            type="button"
                                                            onClick={() => captureAnalyte(row.id)}
                                                            className="rounded-lg bg-slate-900 px-2.5 py-1 text-xs font-semibold text-white hover:bg-slate-800"
                                                        >
                                                            Guardar
                                                        </button>
                                                    </div>
                                                </td>
                                                <td className="py-2">
                                                    <span
                                                        className={`inline-flex rounded-full border px-2 py-0.5 text-xs font-bold ${flagBadgeClass(
                                                            row.fuera_de_rango,
                                                        )}`}
                                                    >
                                                        {row.fuera_de_rango}
                                                    </span>
                                                </td>
                                            </tr>
                                        ))
                                    )}
                                </tbody>
                            </table>
                        </div>
                    </section>
                )}

                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-5">
                        <h2 className="text-sm font-semibold text-slate-900">
                            Alta rápida de estudio ({safeEstudios.length})
                        </h2>
                        <Form action="/laboratorio/estudios" method="post" className="mt-3 space-y-2">
                            {({ processing }) => (
                                <>
                                    <input
                                        name="codigo"
                                        required
                                        placeholder="Código (ej. BH-01)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                    />
                                    <input
                                        name="nombre"
                                        required
                                        placeholder="Biometría Hemática"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white"
                                    >
                                        Agregar estudio
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-5">
                        <h2 className="text-sm font-semibold text-slate-900">
                            Proveedores / Maquila ({safeProveedores.length})
                        </h2>
                        <p className="mt-2 text-xs text-slate-500">Convenios vigentes: {safeConvenios.length}</p>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeProveedores.map((p) => (
                                <div key={p.id} className="rounded-lg border border-slate-100 p-2">
                                    <span className="font-semibold">{p.nombre}</span> (SLA {p.sla_entrega_horas}h)
                                </div>
                            ))}
                        </div>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-5">
                        <h2 className="text-sm font-semibold text-slate-900">Muestras ({safeMuestras.length})</h2>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeMuestras.map((m) => (
                                <div key={m.id} className="flex justify-between rounded-lg border border-slate-100 p-2">
                                    <span className="font-mono">{m.codigo_etiqueta}</span>
                                    <span className="rounded bg-slate-100 px-2 py-0.5">{m.estado}</span>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
