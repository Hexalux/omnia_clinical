import { Form, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type HospitalAsset = {
    id: number;
    codigo_activo: string;
    numero_serie: string | null;
    nombre: string;
    categoria: string;
    marca: string | null;
    modelo: string | null;
    ubicacion: string;
    resguardo_persona: string | null;
    estado: string;
    tarifa_hora: number;
    tarifa_dia: number;
    ultimo_mantenimiento: string | null;
    proximo_mantenimiento: string | null;
    vida_util_hasta: string | null;
};

type CEYETray = {
    id: number;
    codigo: string;
    nombre: string;
    especialidad: string;
    piezas_totales: number;
    piezas_verificadas: number;
    estado: string;
    lote_autoclave: string | null;
    vigencia_esterilidad: string | null;
    ubicacion_actual: string;
};

type LinenItem = {
    id: number;
    codigo: string;
    nombre: string;
    tipo: string;
    qty_limpio_almacen: number;
    qty_en_habitaciones: number;
    qty_sucio_lavanderia: number;
    qty_merma_baja: number;
    stock_minimo: number;
};

type TabKey = 'activos' | 'ceye' | 'roperia';

const ASSET_CATEGORIES: Record<string, string> = {
    equipo_biomedico: 'Equipo Biomédico',
    maquina: 'Máquina / Aparato',
    cama: 'Cama Hospitalaria',
    camilla: 'Camilla de Traslado',
    colchon: 'Colchón Hospitalario / Antiescaras',
    instrumental_menor: 'Instrumental Menor (Estetoscopio, Baumanómetro)',
    mobiliario: 'Mobiliario Clínico',
};

const LINEN_TYPES: Record<string, string> = {
    sabana: 'Sábana',
    funda: 'Funda de almohada',
    cobertor: 'Cobertor / Colcha',
    bata_paciente: 'Bata de paciente',
    campo_quirurgico: 'Campo quirúrgico de tela',
    toalla: 'Toalla',
    otro: 'Otro blanco',
};

const money = (v: number) => `$${(v ?? 0).toLocaleString('es-MX', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;

export default function HospitalAssetsIndex({
    assets = [],
    trays = [],
    linens = [],
}: {
    assets?: HospitalAsset[] | null;
    trays?: CEYETray[] | null;
    linens?: LinenItem[] | null;
}) {
    const page = usePage<SharedProps>();
    const flash = (page as unknown as { flash?: { toast?: unknown } }).flash;
    const toast =
        (typeof flash?.toast === 'string' && flash.toast) ||
        (typeof page.props.status === 'string' && page.props.status) ||
        null;

    const safeAssets = assets ?? [];
    const safeTrays = trays ?? [];
    const safeLinens = linens ?? [];

    const [activeTab, setActiveTab] = useState<TabKey>('activos');

    const totalLinenClean = safeLinens.reduce((acc, l) => acc + l.qty_limpio_almacen, 0);
    const totalLinenLaundry = safeLinens.reduce((acc, l) => acc + l.qty_sucio_lavanderia, 0);
    const incompleteTrays = safeTrays.filter((t) => t.estado === 'incompleto').length;

    return (
        <ClinicalLayout title="Inventario Hospitalario: Activos, CEyE y Ropería">
            <div className="space-y-6">
                {toast && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard
                        label="Equipos, Camas y Colchones"
                        value={safeAssets.length}
                        tone="clinical"
                        sub={`${safeAssets.filter((a) => a.estado === 'disponible').length} disponibles`}
                    />
                    <StatCard
                        label="Charolas Quirúrgicas (CEyE)"
                        value={safeTrays.length}
                        tone={incompleteTrays > 0 ? 'rose' : 'emerald'}
                        sub={incompleteTrays > 0 ? `${incompleteTrays} incompleta(s)` : 'Todas completas'}
                    />
                    <StatCard
                        label="Ropería Limpia en Almacén"
                        value={totalLinenClean}
                        tone="emerald"
                        sub={`${safeLinens.length} tipos de prenda`}
                    />
                    <StatCard
                        label="En Lavandería (Sucio)"
                        value={totalLinenLaundry}
                        tone="amber"
                        sub="Pendiente de retorno"
                    />
                </section>

                <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-3">
                    {(
                        [
                            { key: 'activos', label: 'Equipos, Camas, Camillas y Colchones', count: safeAssets.length },
                            { key: 'ceye', label: 'Instrumental Quirúrgico (CEyE)', count: safeTrays.length },
                            { key: 'roperia', label: 'Ropería y Blancos (Lavandería)', count: safeLinens.length },
                        ] as { key: TabKey; label: string; count: number }[]
                    ).map((tab) => {
                        const active = activeTab === tab.key;
                        return (
                            <button
                                key={tab.key}
                                type="button"
                                onClick={() => setActiveTab(tab.key)}
                                className={`inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-semibold transition ${
                                    active
                                        ? 'bg-slate-900 text-white shadow-xs'
                                        : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                                }`}
                            >
                                <span>{tab.label}</span>
                                <span
                                    className={`rounded-full px-1.5 py-0.5 text-[10px] ${
                                        active ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'
                                    }`}
                                >
                                    {tab.count}
                                </span>
                            </button>
                        );
                    })}
                </div>

                {/* ==================== TAB 1: ACTIVOS SERIALIZADOS ==================== */}
                {activeTab === 'activos' && (
                    <SectionCard
                        title="Activos Serializados (Equipos, Máquinas, Camas, Camillas, Colchones e Instrumental Menor)"
                        subtitle="Control 1 a 1 con número de serie, ubicación, resguardo personal (estetoscopios), mantenimiento preventivo y vida útil"
                    >
                        <Form
                            action="/inventario/activos"
                            method="post"
                            className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-4"
                        >
                            <input
                                name="codigo_activo"
                                required
                                placeholder="Código patrimonial (ej. EQ-001)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-xs uppercase"
                            />
                            <input
                                name="nombre"
                                required
                                placeholder="Nombre (ej. Cama eléctrica / Estetoscopio)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <select
                                name="categoria"
                                defaultValue="equipo_biomedico"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            >
                                {Object.entries(ASSET_CATEGORIES).map(([k, label]) => (
                                    <option key={k} value={k}>
                                        {label}
                                    </option>
                                ))}
                            </select>
                            <input
                                name="numero_serie"
                                placeholder="No. Serie"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-xs"
                            />
                            <input
                                name="marca"
                                placeholder="Marca"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="modelo"
                                placeholder="Modelo"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="ubicacion"
                                defaultValue="Almacén Central"
                                placeholder="Ubicación (Hab 201, Quirófano 1...)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="resguardo_persona"
                                placeholder="Resguardo (médico/enfermería, opc.)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="tarifa_hora"
                                type="number"
                                step="0.01"
                                min={0}
                                placeholder="Tarifa / hora (MXN)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="tarifa_dia"
                                type="number"
                                step="0.01"
                                min={0}
                                placeholder="Tarifa / día (MXN)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="proximo_mantenimiento"
                                type="date"
                                title="Próximo mantenimiento preventivo"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="vida_util_hasta"
                                type="date"
                                title="Vida útil / reemplazo (colchones)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <div className="sm:col-span-2 lg:col-span-4">
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                                >
                                    + Registrar activo hospitalario
                                </button>
                            </div>
                        </Form>

                        {safeAssets.length > 0 ? (
                            <div className="space-y-2.5 text-xs">
                                {safeAssets.map((a) => (
                                    <div
                                        key={a.id}
                                        className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 p-3.5"
                                    >
                                        <div>
                                            <div className="flex flex-wrap items-center gap-2 font-semibold text-slate-900">
                                                <span className="font-mono">{a.codigo_activo}</span>
                                                <span>{a.nombre}</span>
                                                <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-700">
                                                    {ASSET_CATEGORIES[a.categoria] ?? a.categoria}
                                                </span>
                                                <StatusPill
                                                    label={a.estado}
                                                    variant={
                                                        a.estado === 'disponible'
                                                            ? 'emerald'
                                                            : a.estado === 'mantenimiento' || a.estado === 'sanitizacion'
                                                              ? 'amber'
                                                              : a.estado === 'baja'
                                                                ? 'rose'
                                                                : 'sky'
                                                    }
                                                />
                                            </div>
                                            <div className="mt-0.5 text-slate-500">
                                                Ubicación: <strong>{a.ubicacion}</strong>
                                                {a.numero_serie ? ` · Serie: ${a.numero_serie}` : ''}
                                                {a.resguardo_persona ? ` · Resguardo: ${a.resguardo_persona}` : ''}
                                                {a.proximo_mantenimiento ? ` · Próx. mant.: ${a.proximo_mantenimiento}` : ''}
                                                {a.vida_util_hasta ? ` · Vida útil: ${a.vida_util_hasta}` : ''}
                                                {(a.tarifa_hora > 0 || a.tarifa_dia > 0) &&
                                                    ` · Tarifa: ${money(a.tarifa_hora)}/h · ${money(a.tarifa_dia)}/d`}
                                            </div>
                                        </div>

                                        <Form
                                            action={`/inventario/activos/${a.id}/estado`}
                                            method="post"
                                            className="flex flex-wrap items-center gap-1.5"
                                        >
                                            <select
                                                name="estado"
                                                defaultValue={a.estado}
                                                className="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs"
                                            >
                                                <option value="disponible">Disponible</option>
                                                <option value="en_uso">En uso</option>
                                                <option value="sanitizacion">Sanitización</option>
                                                <option value="mantenimiento">Mantenimiento</option>
                                                <option value="baja">Baja</option>
                                            </select>
                                            <input
                                                name="ubicacion"
                                                defaultValue={a.ubicacion}
                                                className="w-32 rounded-lg border border-slate-300 px-2 py-1 text-xs"
                                            />
                                            <button
                                                type="submit"
                                                className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                            >
                                                Actualizar
                                            </button>
                                        </Form>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin activos hospitalarios registrados todavía." />
                        )}
                    </SectionCard>
                )}

                {/* ==================== TAB 2: CHAROLAS CEyE ==================== */}
                {activeTab === 'ceye' && (
                    <SectionCard
                        title="Instrumental Quirúrgico por Charolas / Sets (CEyE)"
                        subtitle="Ciclo estéril → quirófano → sucio → esterilización con lote de autoclave y alerta de piezas faltantes"
                    >
                        <Form
                            action="/inventario/ceye"
                            method="post"
                            className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-6"
                        >
                            <input
                                name="codigo"
                                required
                                placeholder="Código (ej. CEYE-CG-01)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-xs uppercase"
                            />
                            <input
                                name="nombre"
                                required
                                placeholder="Nombre (ej. Charola Cirugía General)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs lg:col-span-2"
                            />
                            <input
                                name="especialidad"
                                defaultValue="Cirugía General"
                                placeholder="Especialidad"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="piezas_totales"
                                type="number"
                                min={1}
                                defaultValue={24}
                                placeholder="Piezas"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <input
                                name="lote_autoclave"
                                placeholder="Lote autoclave"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-xs"
                            />
                            <div className="sm:col-span-2 lg:col-span-6">
                                <button
                                    type="submit"
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                                >
                                    + Registrar charola quirúrgica
                                </button>
                            </div>
                        </Form>

                        {safeTrays.length > 0 ? (
                            <div className="space-y-2.5 text-xs">
                                {safeTrays.map((t) => (
                                    <div
                                        key={t.id}
                                        className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 p-3.5"
                                    >
                                        <div>
                                            <div className="flex items-center gap-2 font-semibold text-slate-900">
                                                <span className="font-mono">{t.codigo}</span>
                                                <span>{t.nombre}</span>
                                                <StatusPill
                                                    label={t.estado}
                                                    variant={
                                                        t.estado === 'esteril_disponible'
                                                            ? 'emerald'
                                                            : t.estado === 'incompleto'
                                                              ? 'rose'
                                                              : 'amber'
                                                    }
                                                />
                                            </div>
                                            <div className="mt-0.5 text-slate-500">
                                                {t.especialidad} · Piezas: <strong>{t.piezas_verificadas}/{t.piezas_totales}</strong> ·
                                                Ubicación: {t.ubicacion_actual}
                                                {t.lote_autoclave ? ` · Autoclave: ${t.lote_autoclave}` : ''}
                                            </div>
                                        </div>

                                        <Form
                                            action={`/inventario/ceye/${t.id}/estado`}
                                            method="post"
                                            className="flex flex-wrap items-center gap-1.5"
                                        >
                                            <select
                                                name="estado"
                                                defaultValue={t.estado}
                                                className="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs"
                                            >
                                                <option value="esteril_disponible">Estéril disponible</option>
                                                <option value="en_quirofano">En quirófano</option>
                                                <option value="sucio_recepcion">Sucio (recepción)</option>
                                                <option value="en_esterilizacion">En esterilización</option>
                                                <option value="incompleto">Incompleta (falta pieza)</option>
                                            </select>
                                            <input
                                                name="piezas_verificadas"
                                                type="number"
                                                min={0}
                                                max={t.piezas_totales}
                                                defaultValue={t.piezas_verificadas}
                                                title="Piezas verificadas"
                                                className="w-16 rounded-lg border border-slate-300 px-2 py-1 text-xs"
                                            />
                                            <input
                                                name="lote_autoclave"
                                                placeholder="Lote"
                                                className="w-24 rounded-lg border border-slate-300 px-2 py-1 font-mono text-xs"
                                            />
                                            <button
                                                type="submit"
                                                className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                                            >
                                                Mover
                                            </button>
                                        </Form>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin charolas de instrumental quirúrgico registradas." />
                        )}
                    </SectionCard>
                )}

                {/* ==================== TAB 3: ROPERÍA Y BLANCOS ==================== */}
                {activeTab === 'roperia' && (
                    <SectionCard
                        title="Ropería, Ropa de Cama y Blancos (Control Circulante)"
                        subtitle="Stock dividido en 4 cubetas: Limpio en Almacén · En Habitaciones · Sucio en Lavandería · Merma/Baja"
                    >
                        <Form
                            action="/inventario/roperia"
                            method="post"
                            className="mb-5 grid gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 sm:grid-cols-2 lg:grid-cols-5"
                        >
                            <input
                                name="codigo"
                                required
                                placeholder="Código (ej. ROP-SAB-01)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-xs uppercase"
                            />
                            <input
                                name="nombre"
                                required
                                placeholder="Nombre (ej. Sábana clínica individual)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <select
                                name="tipo"
                                defaultValue="sabana"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            >
                                {Object.entries(LINEN_TYPES).map(([k, label]) => (
                                    <option key={k} value={k}>
                                        {label}
                                    </option>
                                ))}
                            </select>
                            <input
                                name="qty_inicial"
                                type="number"
                                min={0}
                                defaultValue={50}
                                placeholder="Stock inicial limpio"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                            />
                            <button
                                type="submit"
                                className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700"
                            >
                                + Registrar prenda
                            </button>
                        </Form>

                        {safeLinens.length > 0 ? (
                            <div className="space-y-3 text-xs">
                                {safeLinens.map((l) => (
                                    <div key={l.id} className="rounded-xl border border-slate-200 p-4">
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div className="font-semibold text-slate-900">
                                                <span className="font-mono">{l.codigo}</span> · {l.nombre} (
                                                {LINEN_TYPES[l.tipo] ?? l.tipo})
                                            </div>
                                            <div className="flex flex-wrap gap-2 text-[11px]">
                                                <span className="rounded-full bg-emerald-50 px-2.5 py-0.5 font-semibold text-emerald-800">
                                                    Limpio: {l.qty_limpio_almacen}
                                                </span>
                                                <span className="rounded-full bg-sky-50 px-2.5 py-0.5 font-semibold text-sky-800">
                                                    Habitaciones: {l.qty_en_habitaciones}
                                                </span>
                                                <span className="rounded-full bg-amber-50 px-2.5 py-0.5 font-semibold text-amber-800">
                                                    Lavandería: {l.qty_sucio_lavanderia}
                                                </span>
                                                <span className="rounded-full bg-rose-50 px-2.5 py-0.5 font-semibold text-rose-800">
                                                    Merma/Baja: {l.qty_merma_baja}
                                                </span>
                                            </div>
                                        </div>

                                        <Form
                                            action={`/inventario/roperia/${l.id}/movimiento`}
                                            method="post"
                                            className="mt-3 flex flex-wrap items-center gap-2"
                                        >
                                            <select
                                                name="accion"
                                                defaultValue="dotar_piso"
                                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            >
                                                <option value="dotar_piso">Dotar a habitaciones (Limpio → Piso)</option>
                                                <option value="enviar_lavanderia">Enviar a lavandería (Piso → Sucio)</option>
                                                <option value="recibir_lavanderia">Recibir de lavandería (Sucio → Limpio)</option>
                                                <option value="baja_merma">Baja por desgaste / merma</option>
                                                <option value="compra_alta">Ingreso por compra (+Limpio)</option>
                                            </select>
                                            <input
                                                name="cantidad"
                                                type="number"
                                                min={1}
                                                defaultValue={5}
                                                className="w-20 rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                                            />
                                            <button
                                                type="submit"
                                                className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
                                            >
                                                Aplicar movimiento
                                            </button>
                                        </Form>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin prendas de ropería registradas todavía." />
                        )}
                    </SectionCard>
                )}
            </div>
        </ClinicalLayout>
    );
}
