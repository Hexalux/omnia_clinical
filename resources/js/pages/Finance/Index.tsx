import { Form, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import FinanceReceiptsAndAccountSection, {
    type FinancePatientOption,
    type FinanceSucursalOption,
    type PatientUnifiedAccountData,
    type SalesReceiptItem,
    type TenantSocialProfileData,
} from '../../components/FinanceReceiptsAndAccountSection';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Liquidacion = {
    id: number;
    profesional_id: number;
    periodo_inicio: string;
    periodo_fin: string;
    total_cobrado: number;
    total_comision_bancaria: number;
    total_neto: number;
    total_honorarios: number;
    estado: string;
};
type Cotizacion = {
    id: number;
    folio: string | null;
    prospecto_nombre: string | null;
    total: number;
    estado: string;
    vigente_hasta: string | null;
};
type NominaCorrida = { id: number; periodo_id: number; estado: string; created_at: string };
type Empleado = { id: number; modalidad_trabajo: string | null; estado: string; fecha_contratacion: string | null };

type Props = {
    liquidaciones: Liquidacion[];
    cotizaciones: Cotizacion[];
    corridas: NominaCorrida[];
    empleados: Empleado[];
    patients?: FinancePatientOption[] | null;
    sucursales?: FinanceSucursalOption[] | null;
    sales_receipts?: SalesReceiptItem[] | null;
    social_profile?: TenantSocialProfileData | null;
    selected_paciente_id?: number;
    paciente_q?: string;
    patient_account?: PatientUnifiedAccountData | null;
};

const mxn = (n: number) =>
    new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(n ?? 0);

export default function FinanceIndex({
    liquidaciones = [],
    cotizaciones = [],
    corridas = [],
    empleados = [],
    patients = [],
    sucursales = [],
    sales_receipts = [],
    social_profile = null,
    selected_paciente_id = 0,
    paciente_q = '',
    patient_account = null,
}: Props) {
    const page = usePage<SharedProps>();
    const toast = (page as unknown as { flash?: { toast?: unknown } }).flash?.toast;

    const [bruto, setBruto] = useState(2500);
    const [pctCom, setPctCom] = useState(2.9);
    const [pctHon, setPctHon] = useState(65);

    const calc = useMemo(() => {
        const comBase = Math.round(bruto * (pctCom / 100) * 100) / 100;
        const ivaCom = Math.round(comBase * 0.16 * 100) / 100;
        const comTotal = Math.round((comBase + ivaCom) * 100) / 100;
        const neto = Math.max(0, Math.round((bruto - comTotal) * 100) / 100);
        const honorario = Math.round(neto * (pctHon / 100) * 100) / 100;
        return { comTotal, neto, honorario, clinica: Math.round((neto - honorario) * 100) / 100 };
    }, [bruto, pctCom, pctHon]);

    return (
        <ClinicalLayout title="Finanzas, Honorarios, Cotizador y Nómina">
            <div className="space-y-6">
                {typeof toast === 'string' && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard label="Liquidaciones Honorarios" value={liquidaciones.length} tone="clinical" />
                    <StatCard label="Cotizaciones Clínicas" value={cotizaciones.length} tone="emerald" />
                    <StatCard label="Corridas de Nómina" value={corridas.length} tone="amber" />
                    <StatCard label="Personal Activo (Sin PII)" value={empleados.length} sub="CURP/RFC/NSS protegidos en backend" />
                </section>

                <FinanceReceiptsAndAccountSection
                    patients={patients}
                    sucursales={sucursales}
                    receipts={sales_receipts}
                    socialProfile={social_profile}
                    selectedPacienteId={selected_paciente_id}
                    patientQuery={paciente_q}
                    patientAccount={patient_account}
                />

                <SectionCard
                    title="Simulador de Honorarios Netos"
                    subtitle="Cálculo exacto en centavos descontando comisión bancaria + IVA 16%"
                >
                    <div className="grid gap-4 md:grid-cols-4">
                        <label className="block text-xs font-medium text-slate-600">
                            Monto cobrado (MXN)
                            <input
                                type="number"
                                value={bruto}
                                onChange={(e) => setBruto(Number(e.target.value))}
                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900"
                            />
                        </label>
                        <label className="block text-xs font-medium text-slate-600">
                            Comisión bancaria (%)
                            <input
                                type="number"
                                step="0.1"
                                value={pctCom}
                                onChange={(e) => setPctCom(Number(e.target.value))}
                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900"
                            />
                        </label>
                        <label className="block text-xs font-medium text-slate-600">
                            % Honorario médico
                            <input
                                type="number"
                                value={pctHon}
                                onChange={(e) => setPctHon(Number(e.target.value))}
                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900"
                            />
                        </label>
                        <div className="rounded-xl bg-clinical-50 p-3 text-xs space-y-1">
                            <div className="flex justify-between"><span>Comisión + IVA:</span><strong>{mxn(calc.comTotal)}</strong></div>
                            <div className="flex justify-between"><span>Neto clínica:</span><strong>{mxn(calc.neto)}</strong></div>
                            <div className="flex justify-between text-clinical-800"><span>Honorario médico:</span><strong>{mxn(calc.honorario)}</strong></div>
                            <div className="flex justify-between text-emerald-800"><span>Remanente clínica:</span><strong>{mxn(calc.clinica)}</strong></div>
                        </div>
                    </div>
                </SectionCard>

                <div className="grid gap-6 lg:grid-cols-2">
                    <SectionCard title="Cotizador Clínico" subtitle="Genera presupuestos con folio único y huella criptográfica SHA-256">
                        <Form action="/finanzas/cotizaciones" method="post" className="mb-4 grid gap-2 sm:grid-cols-4">
                            <input name="prospecto_nombre" required placeholder="Paciente / Prospecto" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm sm:col-span-2" />
                            <input name="subtotal" type="number" step="0.01" required placeholder="Subtotal" className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm" />
                            <button type="submit" className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700">
                                + Cotizar
                            </button>
                        </Form>
                        {cotizaciones.length > 0 ? (
                            <div className="space-y-2">
                                {cotizaciones.map((c) => (
                                    <div key={c.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-medium text-slate-900">{c.folio ?? `COT-${c.id}`} · {c.prospecto_nombre ?? 'Paciente'}</div>
                                            <div className="text-xs text-slate-500">Vigente hasta {c.vigente_hasta ?? '—'} · Total {mxn(c.total)}</div>
                                        </div>
                                        <StatusPill label={c.estado} variant="sky" />
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin cotizaciones registradas." />
                        )}
                    </SectionCard>

                    <SectionCard title="Corridas de Nómina" subtitle="Aprobación controlada con bloqueo FOR UPDATE">
                        {corridas.length > 0 ? (
                            <div className="space-y-2">
                                {corridas.map((cor) => (
                                    <div key={cor.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-medium text-slate-900">Corrida #{cor.id} · Periodo #{cor.periodo_id}</div>
                                            <div className="text-xs text-slate-500">Estado: {cor.estado}</div>
                                        </div>
                                        {cor.estado === 'borrador' ? (
                                            <Form action={`/finanzas/nomina/corridas/${cor.id}/aprobar`} method="post">
                                                <button type="submit" className="rounded-lg border border-emerald-300 bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100">
                                                    Aprobar
                                                </button>
                                            </Form>
                                        ) : (
                                            <StatusPill label={cor.estado} variant="emerald" />
                                        )}
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin corridas de nómina registradas." />
                        )}
                    </SectionCard>
                </div>
            </div>
        </ClinicalLayout>
    );
}
