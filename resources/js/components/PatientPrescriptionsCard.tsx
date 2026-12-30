import { Form } from '@inertiajs/react';
import DgisCatalogAutocomplete from './DgisCatalogAutocomplete';

export type ElectronicPrescriptionItem = {
    id: number;
    folio: string;
    verification_code: string;
    doctor_name: string;
    doctor_cedula: string | null;
    diagnostico_cie10: string | null;
    status: string;
    expires_at: string;
    whatsapp_sent_at: string | null;
    created_at: string;
};

type Props = {
    patientId: number;
    patientPhone?: string | null;
    prescriptions?: ElectronicPrescriptionItem[] | null;
};

export default function PatientPrescriptionsCard({ patientId, patientPhone, prescriptions = [] }: Props) {
    const safeList = prescriptions ?? [];

    return (
        <section className="rounded-2xl border border-slate-200 bg-white p-6">
            <h3 className="text-base font-semibold text-slate-900">
                Recetas Electrónicas con Código QR y WhatsApp ({safeList.length})
            </h3>
            <p className="mt-0.5 text-xs text-slate-500">
                Emite recetas con QR público verificable en farmacia (NOM-072 / NOM-024) y envíalas por WhatsApp (requiere opt-in del paciente).
            </p>

            <Form
                action={`/expediente/pacientes/${patientId}/recetas-electronicas`}
                method="post"
                className="mt-4 space-y-2.5 rounded-xl border border-slate-200 bg-slate-50/70 p-4"
            >
                {({ processing }) => (
                    <>
                        <div className="grid gap-2 sm:grid-cols-3">
                            <input
                                name="doctor_cedula"
                                placeholder="Cédula profesional"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                            <input
                                name="doctor_institution"
                                placeholder="Institución de egreso"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                            <DgisCatalogAutocomplete
                                name="diagnostico_cie10"
                                catalog="cie10"
                                placeholder="Diagnóstico / buscar CIE-10..."
                                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                        </div>
                        <textarea
                            name="medicamentos"
                            required
                            rows={3}
                            placeholder="Medicamentos (uno por línea, ej. Amoxicilina 500mg — 1 cápsula cada 8 horas por 7 días)"
                            className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs"
                        />
                        <div className="grid gap-2 sm:grid-cols-4">
                            <input
                                name="dosis"
                                placeholder="Dosis general (opc.)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                            <input
                                name="frecuencia"
                                placeholder="Frecuencia (opc.)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                            <select
                                name="fraccion_controlada"
                                defaultValue=""
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            >
                                <option value="">Sin fracción controlada</option>
                                <option value="I">Fracción I</option>
                                <option value="II">Fracción II</option>
                                <option value="III">Fracción III</option>
                                <option value="IV">Fracción IV (Antibiótico)</option>
                            </select>
                            <input
                                name="valid_days"
                                type="number"
                                min={1}
                                max={180}
                                defaultValue={30}
                                placeholder="Vigencia (días)"
                                className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                            />
                        </div>
                        <input
                            name="indicaciones_generales"
                            placeholder="Indicaciones generales o medidas higiénico-dietéticas (opcional)"
                            className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                        />
                        <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
                            <label className="flex items-center gap-2 text-xs text-slate-700">
                                <input type="checkbox" name="send_whatsapp" value="true" />
                                Enviar receta por WhatsApp al emitir ({patientPhone ?? 'sin teléfono'})
                            </label>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-clinical-600 px-4 py-1.5 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                            >
                                {processing ? 'Emitiendo...' : 'Emitir Receta con QR'}
                            </button>
                        </div>
                    </>
                )}
            </Form>

            <div className="mt-4 space-y-2 text-xs">
                {safeList.length === 0 ? (
                    <p className="text-slate-400">Sin recetas electrónicas emitidas para este paciente.</p>
                ) : (
                    safeList.map((rx) => (
                        <div
                            key={rx.id}
                            className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-100 px-3.5 py-2.5"
                        >
                            <div>
                                <div className="font-mono font-semibold text-slate-900">
                                    {rx.folio}{' '}
                                    <span className="rounded bg-emerald-50 px-1.5 py-0.5 font-sans text-[10px] font-semibold uppercase text-emerald-800">
                                        {rx.status}
                                    </span>
                                </div>
                                <div className="text-[11px] text-slate-500">
                                    {rx.doctor_name} {rx.doctor_cedula ? `· Céd. ${rx.doctor_cedula}` : ''} · Vigencia:{' '}
                                    {new Date(rx.expires_at).toLocaleDateString('es-MX')}
                                    {rx.whatsapp_sent_at ? ' · Enviada por WhatsApp ✓' : ''}
                                </div>
                            </div>
                            <div className="flex flex-wrap items-center gap-2">
                                <a
                                    href={`/expediente/recetas-electronicas/${rx.folio}/imprimir`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    PDF con QR
                                </a>
                                <a
                                    href={`/verificar-receta/${rx.folio}?v=${rx.verification_code}`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="rounded-lg border border-sky-300 bg-sky-50 px-2.5 py-1 text-xs font-medium text-sky-800 hover:bg-sky-100"
                                >
                                    Verificar QR
                                </a>
                                <Form action={`/expediente/recetas-electronicas/${rx.folio}/whatsapp`} method="post">
                                    <input type="hidden" name="paciente_id" value={patientId} />
                                    <button
                                        type="submit"
                                        className="rounded-lg border border-emerald-300 bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-800 hover:bg-emerald-100"
                                    >
                                        Enviar WhatsApp
                                    </button>
                                </Form>
                            </div>
                        </div>
                    ))
                )}
            </div>
        </section>
    );
}
