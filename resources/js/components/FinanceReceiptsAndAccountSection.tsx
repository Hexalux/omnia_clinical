import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import { EmptyState, SectionCard, StatusPill } from './UiPrimitives';

export type FinancePatientOption = { id: number; nombres: string; apellidos: string | null };
export type FinanceSucursalOption = { id: number; nombre: string; direccion: string | null; telefono: string | null };

export type SalesReceiptItem = {
    id: number;
    paciente_id: number | null;
    folio: string;
    cliente_nombre: string;
    requiere_factura: boolean;
    metodo_pago: string;
    estado: string;
    subtotal: number;
    iva: number;
    total: number;
    created_at: string;
};

export type TenantSocialProfileData = {
    facebook: string | null;
    instagram: string | null;
    tiktok: string | null;
    whatsapp: string | null;
    website: string | null;
    mensaje_pie: string;
};

export type UnifiedTimelineEntry = {
    fuente: string;
    folio: string;
    concepto: string;
    monto: number;
    estado: string;
    metodo: string;
    fecha: string;
    print_url?: string;
    cuenta_id?: number | null;
    admision_id?: number | null;
};

export type PatientUnifiedAccountData = {
    paciente_id: number;
    paciente_nombre: string;
    total_pagado_ambulatorio: number;
    saldo_hospital_abierto: number;
    total_hospital_pagado: number;
    hospital_accounts: { id: number; admision_id: number | null; saldo: number; estado: string }[];
    receipts: SalesReceiptItem[];
    timeline: UnifiedTimelineEntry[];
};

type DraftLine = {
    cantidad: number;
    tipo: 'producto' | 'tratamiento' | 'servicio';
    descripcion: string;
    precio_unitario: number;
};

const mxn = (n: number) =>
    new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(n ?? 0);

export default function FinanceReceiptsAndAccountSection({
    patients = [],
    sucursales = [],
    receipts = [],
    socialProfile,
    selectedPacienteId = 0,
    patientAccount = null,
    patientQuery = '',
}: {
    patients?: FinancePatientOption[] | null;
    sucursales?: FinanceSucursalOption[] | null;
    receipts?: SalesReceiptItem[] | null;
    socialProfile?: TenantSocialProfileData | null;
    selectedPacienteId?: number;
    patientAccount?: PatientUnifiedAccountData | null;
    patientQuery?: string;
}) {
    const safePatients = patients ?? [];
    const safeSucursales = sucursales ?? [];
    const safeReceipts = receipts ?? [];

    const [lines, setLines] = useState<DraftLine[]>([
        { cantidad: 1, tipo: 'servicio', descripcion: '', precio_unitario: 0 },
    ]);
    const [requiereFactura, setRequiereFactura] = useState(false);
    const [aplicarIVA, setAplicarIVA] = useState(false);
    const [patientSearch, setPatientSearch] = useState(patientQuery ?? '');
    // El paciente de la nota se guarda aparte de la búsqueda, para que buscar otro paciente
    // no convierta la nota en venta de mostrador.
    const [receiptPatientId, setReceiptPatientId] = useState<string>(
        selectedPacienteId > 0 ? String(selectedPacienteId) : '',
    );
    const [receiptPatientOption, setReceiptPatientOption] = useState<FinancePatientOption | null>(
        safePatients.find((p) => p.id === selectedPacienteId) ?? null,
    );
    const receiptPatientOptions =
        receiptPatientOption && !safePatients.some((p) => p.id === receiptPatientOption.id)
            ? [receiptPatientOption, ...safePatients]
            : safePatients;

    const searchPatients = (q: string) => {
        const params: Record<string, string> = {};
        if (q.trim() !== '') params.paciente_q = q.trim();
        if (selectedPacienteId > 0) params.paciente_id = String(selectedPacienteId);
        router.get('/finanzas', params, { preserveScroll: true, preserveState: true });
    };

    const updateLine = (idx: number, patch: Partial<DraftLine>) =>
        setLines((prev) => prev.map((l, i) => (i === idx ? { ...l, ...patch } : l)));
    const addLine = () =>
        setLines((prev) => [...prev, { cantidad: 1, tipo: 'producto', descripcion: '', precio_unitario: 0 }]);
    const removeLine = (idx: number) =>
        setLines((prev) => (prev.length > 1 ? prev.filter((_, i) => i !== idx) : prev));

    // Cada línea se redondea a centavos antes de sumar, igual que el servidor.
    const lineAmount = (l: DraftLine) =>
        Math.round((Number(l.cantidad) || 0) * (Number(l.precio_unitario) || 0) * 100) / 100;
    const subtotal = Math.round(lines.reduce((acc, l) => acc + lineAmount(l), 0) * 100) / 100;
    const iva = aplicarIVA ? Math.round(subtotal * 0.16 * 100) / 100 : 0;
    const total = Math.round((subtotal + iva) * 100) / 100;

    return (
        <div className="space-y-6">
            {/* ==================== NOTA DE VENTA RÁPIDA / MOSTRADOR + FACTURA OPCIONAL ==================== */}
            <SectionCard
                title="Caja Rápida y Notas de Venta (Folio Contable Único)"
                subtitle="Venta rápida a Público en General o ligada a paciente; captura datos fiscales solo si el cliente solicita factura"
            >
                <Form action="/finanzas/notas-venta" method="post" className="space-y-4">
                    {({ processing }) => (
                        <>
                            <input
                                type="hidden"
                                name="items_json"
                                value={JSON.stringify(
                                    lines.map((l) => ({
                                        ...l,
                                        importe_linea: lineAmount(l),
                                    })),
                                )}
                            />

                            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                                <select
                                    name="paciente_id"
                                    value={receiptPatientId}
                                    onChange={(e) => {
                                        const id = e.target.value;
                                        setReceiptPatientId(id);
                                        setReceiptPatientOption(
                                            receiptPatientOptions.find((p) => String(p.id) === id) ?? null,
                                        );
                                    }}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="">Público en General (venta rápida mostrador)</option>
                                    {receiptPatientOptions.map((p) => (
                                        <option key={p.id} value={p.id}>
                                            Paciente #{p.id} · {[p.nombres, p.apellidos].filter(Boolean).join(' ')}
                                        </option>
                                    ))}
                                </select>
                                <input
                                    name="cliente_nombre"
                                    placeholder="Nombre en nota (opcional si eligió paciente)"
                                    className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                />
                                <select
                                    name="sucursal_id"
                                    defaultValue={safeSucursales[0] ? String(safeSucursales[0].id) : ''}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="">Sucursal matriz</option>
                                    {safeSucursales.map((s) => (
                                        <option key={s.id} value={s.id}>
                                            {s.nombre}
                                        </option>
                                    ))}
                                </select>
                                <select
                                    name="metodo_pago"
                                    defaultValue="efectivo"
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="efectivo">Efectivo</option>
                                    <option value="tarjeta">Tarjeta</option>
                                    <option value="transferencia">Transferencia</option>
                                    <option value="mixto">Mixto</option>
                                </select>
                            </div>

                            {/* Partidas dinámicas */}
                            <div className="space-y-2 rounded-xl border border-slate-200 bg-slate-50/70 p-3">
                                <div className="flex items-center justify-between text-xs font-semibold text-slate-700">
                                    <span>Productos, Tratamientos o Servicios</span>
                                    <button
                                        type="button"
                                        onClick={addLine}
                                        className="rounded-md bg-slate-900 px-2.5 py-1 text-[11px] font-semibold text-white"
                                    >
                                        + Agregar línea
                                    </button>
                                </div>
                                {lines.map((line, idx) => (
                                    <div key={idx} className="grid gap-2 sm:grid-cols-12 items-center">
                                        <input
                                            type="number"
                                            min={0.1}
                                            step="0.1"
                                            value={line.cantidad}
                                            onChange={(e) => updateLine(idx, { cantidad: Number(e.target.value) })}
                                            placeholder="Cant."
                                            className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs sm:col-span-2"
                                        />
                                        <select
                                            value={line.tipo}
                                            onChange={(e) =>
                                                updateLine(idx, {
                                                    tipo: e.target.value as DraftLine['tipo'],
                                                })
                                            }
                                            className="rounded-lg border border-slate-300 bg-white px-2 py-1.5 text-xs sm:col-span-2"
                                        >
                                            <option value="producto">Producto</option>
                                            <option value="tratamiento">Tratamiento</option>
                                            <option value="servicio">Servicio</option>
                                        </select>
                                        <input
                                            required
                                            value={line.descripcion}
                                            onChange={(e) => updateLine(idx, { descripcion: e.target.value })}
                                            placeholder="Descripción del producto, tratamiento o servicio"
                                            className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs sm:col-span-4"
                                        />
                                        <input
                                            type="number"
                                            min={0}
                                            step="0.01"
                                            value={line.precio_unitario}
                                            onChange={(e) =>
                                                updateLine(idx, { precio_unitario: Number(e.target.value) })
                                            }
                                            placeholder="P. Unit."
                                            className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs sm:col-span-2"
                                        />
                                        <div className="flex items-center justify-between text-xs font-semibold text-slate-900 sm:col-span-2">
                                            <span>{mxn(line.cantidad * line.precio_unitario)}</span>
                                            {lines.length > 1 && (
                                                <button
                                                    type="button"
                                                    onClick={() => removeLine(idx)}
                                                    className="text-rose-600 hover:underline text-[11px]"
                                                >
                                                    ✕
                                                </button>
                                            )}
                                        </div>
                                    </div>
                                ))}
                            </div>

                            {/* Opciones IVA + Factura */}
                            <div className="flex flex-wrap items-center justify-between gap-3">
                                <div className="flex flex-wrap gap-4 text-xs text-slate-700">
                                    <label className="flex items-center gap-1.5">
                                        <input
                                            type="checkbox"
                                            name="aplicar_iva"
                                            value="1"
                                            checked={aplicarIVA}
                                            onChange={(e) => setAplicarIVA(e.target.checked)}
                                        />
                                        Aplicar IVA (16%)
                                    </label>
                                    <label className="flex items-center gap-1.5 font-semibold text-indigo-800">
                                        <input
                                            type="checkbox"
                                            name="requiere_factura"
                                            value="1"
                                            checked={requiereFactura}
                                            onChange={(e) => setRequiereFactura(e.target.checked)}
                                        />
                                        El cliente requiere factura (registrar datos fiscales)
                                    </label>
                                </div>
                                <div className="text-sm font-bold text-slate-900">
                                    Total nota: {mxn(total)} {aplicarIVA ? `(incluye IVA ${mxn(iva)})` : ''}
                                </div>
                            </div>

                            {requiereFactura && (
                                <div className="grid gap-2.5 rounded-xl border border-indigo-200 bg-indigo-50/50 p-3.5 sm:grid-cols-2 lg:grid-cols-4">
                                    <input
                                        name="factura_razon_social"
                                        required
                                        placeholder="Razón Social / Nombre fiscal *"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs lg:col-span-2"
                                    />
                                    <input
                                        name="factura_rfc"
                                        required
                                        placeholder="RFC *"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 font-mono text-xs uppercase"
                                    />
                                    <input
                                        name="factura_cp"
                                        placeholder="C.P. Fiscal"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 font-mono text-xs"
                                    />
                                    <input
                                        name="factura_regimen"
                                        placeholder="Régimen fiscal (ej. 612)"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        name="factura_uso_cfdi"
                                        defaultValue="G03"
                                        placeholder="Uso CFDI (ej. D01 / G03)"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 font-mono text-xs uppercase"
                                    />
                                    <input
                                        name="factura_email"
                                        type="email"
                                        placeholder="Correo para factura"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                    <input
                                        name="factura_telefono"
                                        placeholder="Teléfono"
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                </div>
                            )}

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                            >
                                Emitir Nota de Venta con Folio Único
                            </button>
                        </>
                    )}
                </Form>

                {safeReceipts.length > 0 && (
                    <div className="mt-5 space-y-2 border-t border-slate-100 pt-4 text-xs">
                        {safeReceipts.slice(0, 10).map((r) => (
                            <div
                                key={r.id}
                                className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3"
                            >
                                <div>
                                    <span className="font-mono font-bold text-slate-900">{r.folio}</span> ·{' '}
                                    <span className="font-semibold text-slate-800">{r.cliente_nombre}</span> ·{' '}
                                    {r.metodo_pago}
                                    {r.requiere_factura && (
                                        <span className="ml-1.5 rounded bg-indigo-50 px-1.5 py-0.5 text-[10px] font-semibold text-indigo-700">
                                            Requiere CFDI
                                        </span>
                                    )}
                                </div>
                                <div className="flex items-center gap-2">
                                    <span className="font-bold text-slate-900">{mxn(r.total)}</span>
                                    <a
                                        href={`/finanzas/notas-venta/${r.id}/imprimir`}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="rounded-lg border border-slate-300 bg-white px-2.5 py-1 font-semibold text-slate-700 hover:bg-slate-50"
                                    >
                                        Imprimir Nota
                                    </a>
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </SectionCard>

            {/* ==================== CUENTA UNIFICADA POR PACIENTE (OPCIÓN A) ==================== */}
            <SectionCard
                title="Historial de Pagos Unificado por Paciente + Cuenta Hospitalaria (Opción A)"
                subtitle="Consulta en un solo lugar compras, notas de venta, cobros ambulatorios y cuentas hospitalarias manteniendo el saldo de cada hospitalización separado"
            >
                <div className="mb-4 flex flex-wrap items-center gap-2">
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            searchPatients(patientSearch);
                        }}
                        className="flex items-center gap-2"
                    >
                        <input
                            type="search"
                            value={patientSearch}
                            onChange={(e) => setPatientSearch(e.target.value)}
                            placeholder="Buscar paciente por nombre"
                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                        />
                        <button type="submit" className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
                            Buscar
                        </button>
                    </form>
                    <select
                        value={selectedPacienteId > 0 ? String(selectedPacienteId) : ''}
                        onChange={(e) => {
                            const val = e.target.value;
                            const params: Record<string, string> = {};
                            if (val) params.paciente_id = val;
                            if (patientQuery) params.paciente_q = patientQuery;
                            router.get('/finanzas', params, { preserveScroll: true });
                        }}
                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                    >
                        <option value="">Selecciona un paciente para ver su historial completo...</option>
                        {safePatients.map((p) => (
                            <option key={p.id} value={p.id}>
                                #{p.id} · {[p.nombres, p.apellidos].filter(Boolean).join(' ')}
                            </option>
                        ))}
                    </select>
                </div>

                {patientAccount ? (
                    <div className="space-y-4">
                        <div className="grid gap-3 sm:grid-cols-3 text-xs">
                            <div className="rounded-xl border border-emerald-200 bg-emerald-50/70 p-3">
                                <div className="text-emerald-800 font-semibold">Pagado Ambulatorio / Mostrador</div>
                                <div className="mt-1 text-lg font-bold text-emerald-950">
                                    {mxn(patientAccount.total_pagado_ambulatorio)}
                                </div>
                            </div>
                            <div className="rounded-xl border border-amber-200 bg-amber-50/70 p-3">
                                <div className="text-amber-800 font-semibold">Saldo Hospitalario Abierto (Separado)</div>
                                <div className="mt-1 text-lg font-bold text-amber-950">
                                    {mxn(patientAccount.saldo_hospital_abierto)}
                                </div>
                            </div>
                            <div className="rounded-xl border border-sky-200 bg-sky-50/70 p-3">
                                <div className="text-sky-800 font-semibold">Abonos a Cuentas Hospitalarias</div>
                                <div className="mt-1 text-lg font-bold text-sky-950">
                                    {mxn(patientAccount.total_hospital_pagado)}
                                </div>
                            </div>
                        </div>

                        {patientAccount.timeline.length > 0 ? (
                            <div className="space-y-2 text-xs">
                                {patientAccount.timeline.map((ev, i) => (
                                    <div
                                        key={`${ev.folio}-${i}`}
                                        className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3"
                                    >
                                        <div>
                                            <span className="font-mono font-bold text-slate-900">{ev.folio}</span> ·{' '}
                                            <span className="font-medium text-slate-800">{ev.concepto}</span>
                                            <div className="text-[11px] text-slate-500">
                                                {new Date(ev.fecha).toLocaleString('es-MX')} · {ev.metodo}
                                            </div>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            <span className="font-bold text-slate-900">{mxn(ev.monto)}</span>
                                            <StatusPill
                                                label={ev.fuente}
                                                variant={
                                                    ev.fuente.startsWith('hospital')
                                                        ? 'amber'
                                                        : ev.estado === 'pagada' || ev.estado === 'pagado'
                                                          ? 'emerald'
                                                          : 'slate'
                                                }
                                            />
                                            {ev.print_url && (
                                                <a
                                                    href={ev.print_url}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="font-semibold text-clinical-700 hover:underline"
                                                >
                                                    Ver / Imprimir
                                                </a>
                                            )}
                                        </div>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Este paciente aún no tiene movimientos financieros registrados." />
                        )}
                    </div>
                ) : (
                    <EmptyState message="Selecciona un paciente arriba para ver su historial unificado de pagos, compras y hospitalizaciones." />
                )}
            </SectionCard>

            {/* ==================== REDES SOCIALES Y PIE DE NOTA ==================== */}
            <SectionCard
                title="Pie de Nota de Venta y Redes Sociales de la Clínica"
                subtitle="Se imprimen automáticamente en el pie de página de cada Nota de Venta junto con '¡Gracias por su compra!'"
            >
                <Form action="/finanzas/redes-sociales" method="post" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    <input
                        name="mensaje_pie"
                        defaultValue={socialProfile?.mensaje_pie ?? '¡Gracias por su compra!'}
                        placeholder="Mensaje de pie de página"
                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                    />
                    <input
                        name="facebook"
                        defaultValue={socialProfile?.facebook ?? ''}
                        placeholder="Facebook (ej. @clinicaomnia)"
                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                    />
                    <input
                        name="instagram"
                        defaultValue={socialProfile?.instagram ?? ''}
                        placeholder="Instagram (ej. @clinicaomnia)"
                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                    />
                    <input
                        name="tiktok"
                        defaultValue={socialProfile?.tiktok ?? ''}
                        placeholder="TikTok (opcional)"
                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                    />
                    <input
                        name="whatsapp"
                        defaultValue={socialProfile?.whatsapp ?? ''}
                        placeholder="WhatsApp (ej. 961 123 4567)"
                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                    />
                    <input
                        name="website"
                        defaultValue={socialProfile?.website ?? ''}
                        placeholder="Sitio web (opcional)"
                        className="rounded-lg border border-slate-300 px-3 py-2 text-xs"
                    />
                    <div className="sm:col-span-2 lg:col-span-3">
                        <button
                            type="submit"
                            className="rounded-lg bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                        >
                            Guardar pie de nota y redes sociales
                        </button>
                    </div>
                </Form>
            </SectionCard>
        </div>
    );
}
