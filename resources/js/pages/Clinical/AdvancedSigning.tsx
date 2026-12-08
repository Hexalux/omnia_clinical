import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type CertificadoSafe = {
    id: number;
    user_id: number;
    fingerprint: string;
    disabled_at: string | null;
    created_at: string;
};

type FirmaAvanzada = {
    id: number;
    nota_id: number;
    certificado_id: number;
    document_hash: string;
    created_at: string;
};

type RevisionJuridica = {
    id: number;
    scope: string;
    decision: string;
    valid_until: string;
};

export default function AdvancedSigning({
    certificados = [],
    firmas = [],
    revisiones = [],
}: {
    certificados?: CertificadoSafe[] | null;
    firmas?: FirmaAvanzada[] | null;
    revisiones?: RevisionJuridica[] | null;
}) {
    const safeCerts = certificados ?? [];
    const safeFirmas = firmas ?? [];
    const safeRevisiones = revisiones ?? [];

    return (
        <ClinicalLayout title="Firma Avanzada y Revisión Jurídica">
            <div className="space-y-6">
                <div className="flex justify-end">
                    <Link
                        href="/expediente"
                        className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white"
                    >
                        Volver al expediente
                    </Link>
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Enrolar certificado profesional</h2>
                        <Form action="/expediente/firma-avanzada/certificados" method="post" className="mt-4 space-y-3">
                            {({ processing }) => (
                                <>
                                    <textarea
                                        name="certificate"
                                        required
                                        rows={3}
                                        placeholder="-----BEGIN CERTIFICATE-----"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                    <textarea
                                        name="private_key"
                                        rows={2}
                                        placeholder="Llave privada PEM (opcional, se cifra con envelope AES-256-GCM)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                    >
                                        Registrar certificado
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>

                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-base font-semibold text-slate-900">Revisión jurídica</h2>
                        <Form
                            action="/expediente/firma-avanzada/revision-juridica"
                            method="post"
                            className="mt-4 space-y-3"
                        >
                            {({ processing }) => (
                                <>
                                    <input
                                        name="scope"
                                        required
                                        placeholder="Alcance (ej. NOM-024-SSA3-2012)"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <textarea
                                        name="evidence"
                                        required
                                        rows={2}
                                        placeholder="Dictamen / evidencia jurídica..."
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white"
                                    >
                                        Guardar revisión jurídica
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h3 className="text-sm font-semibold text-slate-900">Certificados ({safeCerts.length})</h3>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeCerts.map((c) => (
                                <div key={c.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <p className="font-mono text-[11px]">{c.fingerprint.slice(0, 20)}…</p>
                                    <p className="text-slate-500">{c.disabled_at ? 'Deshabilitado' : 'Activo'}</p>
                                </div>
                            ))}
                        </div>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h3 className="text-sm font-semibold text-slate-900">Firmas avanzadas ({safeFirmas.length})</h3>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeFirmas.map((f) => (
                                <div key={f.id} className="rounded-lg border border-slate-100 p-2.5">
                                    Nota #{f.nota_id} · <span className="font-mono">{f.document_hash.slice(0, 14)}…</span>
                                </div>
                            ))}
                        </div>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h3 className="text-sm font-semibold text-slate-900">
                            Revisiones jurídicas ({safeRevisiones.length})
                        </h3>
                        <div className="mt-3 space-y-2 text-xs">
                            {safeRevisiones.map((r) => (
                                <div key={r.id} className="rounded-lg border border-slate-100 p-2.5">
                                    <p className="font-semibold">{r.scope}</p>
                                    <p className="text-slate-500">{r.decision}</p>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
