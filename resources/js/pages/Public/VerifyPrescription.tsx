import { Head, Link } from '@inertiajs/react';

type Verification = {
    valid: boolean;
    status: 'vigente' | 'expirada' | 'cancelada' | 'invalida' | string;
    folio: string;
    clinic_name: string;
    doctor_name: string;
    doctor_cedula: string;
    doctor_institution: string;
    patient_initials: string;
    issued_at: string;
    expires_at: string;
    signature_prefix: string;
    item_count: number;
};

export default function VerifyPrescription({ verification }: { verification: Verification }) {
    const isValid = verification.valid && verification.status === 'vigente';
    const isExpired = verification.status === 'expirada';

    return (
        <>
            <Head title={`Verificación de Receta ${verification.folio || ''} | Omnia Clinical`} />
            <div className="min-h-screen bg-slate-50 px-4 py-12 text-slate-900">
                <div className="mx-auto max-w-lg overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
                    <div
                        className={`px-6 py-5 text-white ${
                            isValid ? 'bg-emerald-700' : isExpired ? 'bg-amber-600' : 'bg-rose-700'
                        }`}
                    >
                        <div className="text-xs font-semibold uppercase tracking-wider opacity-90">
                            Omnia Clinical · Validación QR (NOM-072 / NOM-024)
                        </div>
                        <h1 className="mt-1 text-xl font-bold">
                            {isValid
                                ? 'Receta Electrónica Auténtica y Vigente'
                                : isExpired
                                  ? 'Receta Electrónica Expirada'
                                  : 'Receta No Válida o Código Incorrecto'}
                        </h1>
                    </div>

                    <div className="space-y-4 p-6 text-sm">
                        {verification.status === 'invalida' ? (
                            <p className="text-slate-600">
                                No se encontró una receta válida que coincida con el folio y código de verificación
                                escaneados. Verifica el QR impreso o comunícate con la clínica emisora.
                            </p>
                        ) : (
                            <>
                                <div className="grid gap-2.5 rounded-xl border border-slate-200 bg-slate-50 p-4 text-xs">
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Folio</span>
                                        <span className="font-mono font-semibold text-slate-900">
                                            {verification.folio}
                                        </span>
                                    </div>
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Estado</span>
                                        <span className="font-semibold uppercase text-slate-900">
                                            {verification.status}
                                        </span>
                                    </div>
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Clínica emisora</span>
                                        <span className="font-medium text-slate-900">{verification.clinic_name}</span>
                                    </div>
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Médico emisor</span>
                                        <span className="font-medium text-slate-900">{verification.doctor_name}</span>
                                    </div>
                                    {verification.doctor_cedula && (
                                        <div className="flex justify-between gap-2">
                                            <span className="text-slate-500">Cédula profesional</span>
                                            <span className="font-mono font-medium text-slate-900">
                                                {verification.doctor_cedula}
                                            </span>
                                        </div>
                                    )}
                                    {verification.doctor_institution && (
                                        <div className="flex justify-between gap-2">
                                            <span className="text-slate-500">Institución de egreso</span>
                                            <span className="font-medium text-slate-900">
                                                {verification.doctor_institution}
                                            </span>
                                        </div>
                                    )}
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Paciente (LFPDPPP)</span>
                                        <span className="font-mono font-medium text-slate-900">
                                            {verification.patient_initials}
                                        </span>
                                    </div>
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Medicamentos prescritos</span>
                                        <span className="font-medium text-slate-900">{verification.item_count}</span>
                                    </div>
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Emitida</span>
                                        <span className="text-slate-700">{verification.issued_at}</span>
                                    </div>
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Vigencia hasta</span>
                                        <span className="text-slate-700">{verification.expires_at}</span>
                                    </div>
                                    <div className="flex justify-between gap-2">
                                        <span className="text-slate-500">Sello SHA-256</span>
                                        <span className="font-mono text-slate-700">
                                            {verification.signature_prefix}…
                                        </span>
                                    </div>
                                </div>
                                <p className="text-[11px] text-slate-500">
                                    Por privacidad de datos personales (LFPDPPP), esta pantalla pública muestra solo las
                                    iniciales del paciente y los metadatos de autenticidad para verificación en farmacia.
                                </p>
                            </>
                        )}

                        <div className="pt-2 text-center">
                            <Link href="/" className="text-xs font-semibold text-clinical-700 hover:underline">
                                Omnia Clinical
                            </Link>
                        </div>
                    </div>
                </div>
            </div>
        </>
    );
}
