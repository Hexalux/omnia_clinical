import { Form, usePage } from '@inertiajs/react';
import { EmptyState, SectionCard, StatCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';
import type { SharedProps } from '../../types/app';

type Bed = { id: number; area: string; codigo: string; estado: string };
type Admission = {
    id: number;
    paciente_id: number;
    cama_id: number | null;
    estado: string;
    ingreso_en: string | null;
    alta_en: string | null;
    resumen_alta: string | null;
};
type Urgencia = {
    id: number;
    paciente_id: number;
    prioridad: string;
    estado: string;
    motivo: string | null;
    created_at: string;
};
type LabOrder = {
    id: number;
    folio: string | null;
    paciente_id: number;
    prioridad: string | null;
    estado: string;
};
type Patient = { id: number; nombres: string; apellidos: string | null };

type Props = {
    beds: Bed[];
    admissions: Admission[];
    urgencias: Urgencia[];
    labOrders: LabOrder[];
    patients: Patient[];
};

export default function HospitalIndex({ beds = [], admissions = [], urgencias = [], labOrders = [], patients = [] }: Props) {
    const page = usePage<SharedProps>();
    const toast = (page as unknown as { flash?: { toast?: unknown } }).flash?.toast;
    const availableBeds = beds.filter((b) => b.estado === 'disponible');
    const occupiedBeds = beds.filter((b) => b.estado !== 'disponible');
    const activeAdmissions = admissions.filter((a) => a.estado === 'activa');

    return (
        <ClinicalLayout title="Hospital, Urgencias y Laboratorio">
            <div className="space-y-6">
                {typeof toast === 'string' && (
                    <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard label="Camas Disponibles" value={availableBeds.length} tone="emerald" sub={`de ${beds.length} totales`} />
                    <StatCard label="Camas Ocupadas" value={occupiedBeds.length} tone="amber" sub={`${activeAdmissions.length} admisiones activas`} />
                    <StatCard label="Urgencias (Triage)" value={urgencias.length} tone="rose" sub="Episodios recientes" />
                    <StatCard label="Órdenes Laboratorio" value={labOrders.length} tone="clinical" sub="En seguimiento" />
                </section>

                <div className="grid gap-6 lg:grid-cols-2">
                    <SectionCard title="Mapa de Camas Hospitalarias" subtitle="Alta y disponibilidad bajo bloqueo transaccional FOR UPDATE">
                        <Form action="/hospital/camas" method="post" className="mb-4 grid gap-2 sm:grid-cols-4">
                            <select
                                name="tipo_cama"
                                defaultValue="hospitalizacion"
                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-sm"
                            >
                                <option value="hospitalizacion">Hospitalización</option>
                                <option value="urgencias_adultos">Urgencias Adultos</option>
                                <option value="urgencias_pediatria">Urgencias Pediatría</option>
                                <option value="uci">UCI</option>
                            </select>
                            <input
                                name="area"
                                required
                                placeholder="Área (ej. Piso 2, Triage)"
                                className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                            />
                            <input
                                name="codigo"
                                required
                                placeholder="Código (ej. URG-PED-01)"
                                className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
                            />
                            <button
                                type="submit"
                                className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700"
                            >
                                + Cama
                            </button>
                        </Form>

                        {beds.length > 0 ? (
                            <div className="grid gap-2 sm:grid-cols-2">
                                {beds.map((bed) => (
                                    <div key={bed.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-semibold text-slate-900">{bed.codigo}</div>
                                            <div className="text-xs text-slate-500">{bed.area}</div>
                                        </div>
                                        <StatusPill
                                            label={bed.estado}
                                            variant={bed.estado === 'disponible' ? 'emerald' : 'amber'}
                                        />
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="No hay camas hospitalarias registradas para esta clínica." />
                        )}
                    </SectionCard>

                    <SectionCard title="Admisiones y Altas Hospitalarias" subtitle="Asignación atómica de cama con liberación automática al alta">
                        <Form action="/hospital/admisiones" method="post" className="mb-4 grid gap-2 sm:grid-cols-3">
                            <select name="paciente_id" required className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
                                <option value="">Paciente...</option>
                                {patients.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        #{p.id} {p.nombres} {p.apellidos ?? ''}
                                    </option>
                                ))}
                            </select>
                            <select name="cama_id" required className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm">
                                <option value="">Cama disponible...</option>
                                {availableBeds.map((b) => (
                                    <option key={b.id} value={b.id}>
                                        {b.codigo} ({b.area})
                                    </option>
                                ))}
                            </select>
                            <button
                                type="submit"
                                className="rounded-lg bg-clinical-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-clinical-700"
                            >
                                Admitir paciente
                            </button>
                        </Form>

                        {admissions.length > 0 ? (
                            <div className="space-y-2">
                                {admissions.map((adm) => (
                                    <div key={adm.id} className="flex items-center justify-between gap-3 rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-medium text-slate-900">
                                                Admisión #{adm.id} · Paciente #{adm.paciente_id} · Cama #{adm.cama_id ?? '—'}
                                            </div>
                                            <div className="text-xs text-slate-500">{adm.resumen_alta ?? 'En estancia hospitalaria'}</div>
                                        </div>
                                        {adm.estado === 'activa' ? (
                                            <Form action={`/hospital/admisiones/${adm.id}/alta`} method="post">
                                                <button
                                                    type="submit"
                                                    className="rounded-lg border border-emerald-300 bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100"
                                                >
                                                    Dar de alta
                                                </button>
                                            </Form>
                                        ) : (
                                            <StatusPill label={adm.estado} variant="slate" />
                                        )}
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin admisiones hospitalarias registradas." />
                        )}
                    </SectionCard>
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <SectionCard title="Urgencias y Triage" subtitle="Episodios clasificados por prioridad clínica">
                        {urgencias.length > 0 ? (
                            <div className="space-y-2">
                                {urgencias.map((u) => (
                                    <div key={u.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-medium text-slate-900">Paciente #{u.paciente_id}</div>
                                            <div className="text-xs text-slate-500">{u.motivo ?? 'Sin motivo registrado'}</div>
                                        </div>
                                        <StatusPill
                                            label={u.prioridad}
                                            variant={u.prioridad === 'rojo' || u.prioridad === 'naranja' ? 'rose' : u.prioridad === 'amarillo' ? 'amber' : 'emerald'}
                                        />
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin episodios de urgencias activos." />
                        )}
                    </SectionCard>

                    <SectionCard title="Órdenes de Laboratorio" subtitle="Solicitudes clínicas y validación con hash SHA-256">
                        {labOrders.length > 0 ? (
                            <div className="space-y-2">
                                {labOrders.map((o) => (
                                    <div key={o.id} className="flex items-center justify-between rounded-xl border border-slate-200 p-3">
                                        <div>
                                            <div className="text-sm font-mono font-medium text-slate-900">{o.folio ?? `LAB-${o.id}`}</div>
                                            <div className="text-xs text-slate-500">Paciente #{o.paciente_id} · Prioridad: {o.prioridad ?? 'normal'}</div>
                                        </div>
                                        <StatusPill label={o.estado} variant={o.estado === 'completada' ? 'emerald' : 'sky'} />
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <EmptyState message="Sin órdenes de laboratorio registradas." />
                        )}
                    </SectionCard>
                </div>
            </div>
        </ClinicalLayout>
    );
}
