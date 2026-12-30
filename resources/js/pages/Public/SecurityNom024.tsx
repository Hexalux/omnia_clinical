import PublicLayout from '../../layouts/PublicLayout';

const PILLARS = [
    {
        title: '1. Aislamiento PostgreSQL 17 RLS',
        body: 'Cada clínica opera aislada a nivel de base de datos mediante Row-Level Security (RLS) forzado con rol no-superusuario, impidiendo filtraciones entre tenants.',
    },
    {
        title: '2. Expediente Inmutable SHA-256 (NOM-024 / NOM-004)',
        body: 'Las notas clínicas firmadas, recetas con QR, consentimientos con firma autógrafa digitalizada y adjuntos quedan sellados con hash SHA-256 y enmiendas versionadas.',
    },
    {
        title: '3. Soporte Técnico Zero-Trust Revocable',
        body: 'Ningún agente de soporte puede ver expedientes sin un permiso temporal otorgado explícitamente por la clínica, con MFA obligatorio, alerta por correo y revocación en 1 clic.',
    },
    {
        title: '4. WhatsApp Oficial con Opt-in Comprobable',
        body: 'Integración directa con Meta Cloud API usando plantillas Utility, registro auditable de opt-in (web o QR en recepción), verificación HMAC y baja automática al responder BAJA.',
    },
    {
        title: '5. Privacidad LFPDPPP y MFA TOTP',
        body: 'Cifrado de CURP y credenciales SMTP, verificación en dos pasos (TOTP) para todos los usuarios, iniciales enmascaradas en verificación pública de recetas y protección anti-extracción.',
    },
    {
        title: '6. Soberanía On-Premise sin Deadlocks',
        body: 'Instalación en servidores propios del hospital mediante omnia:setup con entrega por enlace de activación de un solo uso para que el proveedor nunca conozca la contraseña del titular.',
    },
];

export default function PublicSecurityNom024(props: { canonicalUrl?: string; year?: number; whatsappNumber?: string }) {
    return (
        <PublicLayout
            description="Arquitectura de seguridad clínica de Omnia Clinical: PostgreSQL RLS, inmutabilidad SHA-256, soporte Zero-Trust revocable, LFPDPPP y despliegue On-Premise."
            canonicalPath="/seguridad-nom024"
            {...props}
        >
            {({ openDemo }) => (
                <div>
                    <section className="bg-[#0F172A] text-white py-16 px-4 sm:px-6 lg:px-8">
                        <div className="max-w-5xl mx-auto">
                            <span className="inline-block rounded-full bg-teal-500/20 px-3 py-1 text-xs font-bold text-teal-300">
                                Arquitectura de Grado Hospitalario
                            </span>
                            <h1 className="mt-4 text-3xl sm:text-4xl font-extrabold">
                                Seguridad verificable para Directores Médicos, TI y Auditorías Sanitarias
                            </h1>
                            <p className="mt-3 text-sm sm:text-base text-slate-300 max-w-3xl leading-relaxed">
                                Software construido apegado a las NOM-004-SSA3-2012 y NOM-024-SSA3-2012,
                                NOM-005-SSA-2026, NOM-007-SSA2-2016 y LFPDPPP, tanto en nube SaaS como On-Premise.
                            </p>
                        </div>
                    </section>

                    <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14">
                        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
                            {PILLARS.map((p) => (
                                <div key={p.title} className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                                    <h2 className="text-base font-extrabold text-[#172554]">{p.title}</h2>
                                    <p className="mt-2 text-xs leading-relaxed text-slate-600">{p.body}</p>
                                </div>
                            ))}
                        </div>

                        <div className="mt-10 grid gap-6 md:grid-cols-2">
                            <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                                <h2 className="text-base font-extrabold text-[#172554]">
                                    Acceso de Soporte Autorizado por el Cliente
                                </h2>
                                <p className="mt-2 text-xs leading-relaxed text-slate-600">
                                    El equipo de soporte de Hexalux <strong>no puede acceder</strong> a los datos de
                                    ninguna clínica sin consentimiento activo y con fecha de vencimiento (4h a 7 días)
                                    encendido por el administrador de la clínica en <strong>Configuración → Seguridad</strong>.
                                    El permiso es revocable en un clic, los expedientes salen enmascarados por defecto y
                                    toda consulta queda registrada con motivo en la bitácora NOM-004/024.
                                </p>
                            </div>
                            <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                                <h2 className="text-base font-extrabold text-[#172554]">
                                    Gobernanza de Software de Terceros e Incidentes
                                </h2>
                                <p className="mt-2 text-xs leading-relaxed text-slate-600">
                                    Los subprocesadores opcionales (Google Calendar, Formas Digitales PAC, Mercado Pago,
                                    Meta/WhatsApp y motores de IA BYOK) operan con secretos cifrados por tenant
                                    (AES-256-GCM) y principio de mínimo privilegio. Ante cualquier incidente de seguridad
                                    que afecte datos personales, notificamos al Responsable conforme a la LFPDPPP y
                                    garantizamos exportación íntegra de expedientes al concluir el servicio.
                                </p>
                            </div>
                        </div>

                        <div className="mt-12 rounded-2xl bg-[#172554] p-8 text-white flex flex-wrap items-center justify-between gap-4">
                            <div>
                                <h3 className="text-lg font-extrabold">¿Requieres ficha técnica de seguridad o arquitectura On-Premise?</h3>
                                <p className="mt-1 text-xs text-slate-200">
                                    Agenda una sesión técnica con el equipo de ingeniería de Hexalux.
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => openDemo('Evaluación Seguridad / On-Premise')}
                                className="rounded-full bg-teal-500 px-5 py-2.5 text-xs font-bold text-white hover:bg-teal-400 transition"
                            >
                                Solicitar revisión técnica →
                            </button>
                        </div>
                    </section>
                </div>
            )}
        </PublicLayout>
    );
}
