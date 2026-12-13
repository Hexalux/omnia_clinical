import { Head, Link } from '@inertiajs/react';

type LegalConfig = {
    entity_name: string;
    rfc: string;
    address: string;
    privacy_email: string;
    deployment_mode: string;
    terms_version: string;
    privacy_version: string;
    effective_date: string;
};

export default function LegalPrivacy({ legal }: { legal: LegalConfig }) {
    return (
        <div className="min-h-screen bg-slate-50 py-10 px-4 sm:px-6 lg:px-8">
            <Head title="Aviso de Privacidad Integral — Omnia Clinical" />
            <div className="mx-auto max-w-4xl rounded-2xl border border-slate-200 bg-white p-8 sm:p-10 shadow-sm">
                <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-200 pb-6">
                    <div className="flex items-center gap-3">
                        <img src="/images/omnia-mark.svg" alt="Omnia Clinical" className="size-10 rounded-xl" />
                        <div>
                            <h1 className="text-2xl font-bold text-slate-900">Aviso de Privacidad Integral</h1>
                            <p className="text-xs text-slate-500">
                                Conforme a la LFPDPPP (México) · Versión {legal.privacy_version} · Vigente desde{' '}
                                {legal.effective_date}
                            </p>
                        </div>
                    </div>
                    <div className="flex items-center gap-3 text-xs font-medium">
                        <Link href="/terminos" className="text-clinical-600 hover:underline">
                            Ver Términos y Condiciones
                        </Link>
                        <Link
                            href="/login"
                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-slate-700 hover:bg-slate-50"
                        >
                            Iniciar sesión
                        </Link>
                    </div>
                </div>

                <article className="mt-6 space-y-6 text-sm leading-relaxed text-slate-700">
                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            I. Identidad y Domicilio del Responsable
                        </h2>
                        <p className="mt-2">
                            Con fundamento en la <strong>Ley Federal de Protección de Datos Personales en Posesión de
                            los Particulares (LFPDPPP)</strong> y su Reglamento vigentes en los Estados Unidos Mexicanos,{' '}
                            <strong>{legal.entity_name}</strong>, con RFC <strong>{legal.rfc}</strong> y domicilio en{' '}
                            <strong>{legal.address}</strong>, operador de la plataforma <strong>Omnia Clinical</strong>,
                            es responsable del uso y protección de los datos personales que recaba directamente de sus
                            clientes, administradores y usuarios autorizados.
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            II. Distinción de Roles respecto a Datos Sensibles de Salud (PHI)
                        </h2>
                        <p className="mt-2">
                            Respecto a los datos personales y <strong>datos personales sensibles de salud</strong> de
                            los pacientes registrados en el Expediente Clínico Electrónico (antecedentes, diagnósticos
                            CIE-10, notas clínicas, signos vitales, recetas, estudios de laboratorio e ingresos
                            hospitalarios):
                        </p>
                        <ul className="mt-2 list-disc pl-6 space-y-1">
                            <li>
                                La <strong>Clínica, Hospital o Médico Cliente</strong> es el único{' '}
                                <strong>Responsable</strong> del tratamiento frente al paciente, obligado a recabar su
                                propio Aviso de Privacidad y consentimiento expreso (Art. 9 LFPDPPP y NOM-004-SSA3-2012).
                            </li>
                            <li>
                                <strong>{legal.entity_name} (Omnia Clinical)</strong> actúa exclusivamente como{' '}
                                <strong>Encargado del Tratamiento</strong> (Art. 50 del Reglamento de la LFPDPPP),
                                tratando dicha información únicamente bajo las instrucciones tecnológicas del Cliente, sin
                                comercializarla ni utilizarla para fines propios o entrenamiento de modelos de IA
                                externos.
                            </li>
                        </ul>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">III. Datos Personales Recabados</h2>
                        <ul className="mt-2 list-disc pl-6 space-y-1">
                            <li>
                                <strong>Datos de identificación y contacto de usuarios/clínicas:</strong> nombre completo,
                                correo electrónico, teléfono, rol profesional, cédula profesional y CLUES de sucursal.
                            </li>
                            <li>
                                <strong>Datos fiscales y de facturación CFDI 4.0:</strong> RFC, razón social, régimen
                                fiscal, código postal y certificados de sello digital (CSD) cifrados en reposo.
                            </li>
                            <li>
                                <strong>Datos de autenticación y seguridad:</strong> contraseñas cifradas (hash),
                                secretos TOTP 2FA cifrados, dirección IP, navegador/User-Agent y registros de auditoría
                                clínica.
                            </li>
                            <li>
                                <strong>Datos de integraciones autorizadas:</strong> cuando un médico conecta{' '}
                                <strong>Google Calendar</strong>, almacenamos su correo de Google y tokens OAuth 2.0
                                cifrados con AES-256-GCM únicamente para sincronizar citas y disponibilidad.
                            </li>
                        </ul>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">IV. Finalidades del Tratamiento</h2>
                        <p className="mt-2">
                            <strong>Finalidades primarias (necesarias para el servicio):</strong> provisión y operación
                            de la plataforma clínica, autenticación segura y 2FA, aislamiento multi-tenant, emisión y
                            timbrado de comprobantes CFDI 4.0, sincronización de agenda (cuando el usuario la active),
                            soporte técnico, respaldo de información y cumplimiento de obligaciones legales y fiscales.
                        </p>
                        <p className="mt-2">
                            <strong>Finalidades secundarias:</strong> envío de avisos sobre actualizaciones de seguridad
                            y mejoras funcionales del software. Puedes oponerte en cualquier momento escribiendo a{' '}
                            <a href={`mailto:${legal.privacy_email}`} className="text-clinical-600 underline">
                                {legal.privacy_email}
                            </a>
                            .
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            V. Transferencias Nacionales e Internacionales de Datos (Proveedores en México y EE.UU.)
                        </h2>
                        <p className="mt-2">
                            Para operar la plataforma en modalidad SaaS o cuando el Cliente active integraciones
                            específicas, ciertos datos pueden ser procesados por subencargados de infraestructura y
                            servicios ubicados en <strong>México y Estados Unidos de América</strong>, bajo acuerdos de
                            confidencialidad y medidas de seguridad equivalentes conforme a los{' '}
                            <strong>Artículos 36 y 37 de la LFPDPPP</strong>:
                        </p>
                        <div className="mt-3 overflow-x-auto">
                            <table className="w-full border-collapse text-xs border border-slate-200">
                                <thead className="bg-slate-50 text-slate-700">
                                    <tr>
                                        <th className="border border-slate-200 px-3 py-2 text-left">Proveedor / Categoría</th>
                                        <th className="border border-slate-200 px-3 py-2 text-left">País</th>
                                        <th className="border border-slate-200 px-3 py-2 text-left">Finalidad</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr>
                                        <td className="border border-slate-200 px-3 py-2 font-medium">
                                            Infraestructura Cloud / VPS y Respaldos (S3 opcional)
                                        </td>
                                        <td className="border border-slate-200 px-3 py-2">Estados Unidos / México</td>
                                        <td className="border border-slate-200 px-3 py-2">
                                            Alojamiento cifrado de aplicación, base de datos PostgreSQL y respaldos.
                                        </td>
                                    </tr>
                                    <tr>
                                        <td className="border border-slate-200 px-3 py-2 font-medium">
                                            Google LLC (Google Calendar API — Opcional)
                                        </td>
                                        <td className="border border-slate-200 px-3 py-2">Estados Unidos</td>
                                        <td className="border border-slate-200 px-3 py-2">
                                            Sincronización de agenda activada voluntariamente por el médico (con modo
                                            discreto para ocultar datos sensibles del paciente).
                                        </td>
                                    </tr>
                                    <tr>
                                        <td className="border border-slate-200 px-3 py-2 font-medium">
                                            Proveedor de Correo Transaccional (Resend / SMTP)
                                        </td>
                                        <td className="border border-slate-200 px-3 py-2">Estados Unidos</td>
                                        <td className="border border-slate-200 px-3 py-2">
                                            Envío de enlaces de activación, recuperación de contraseña y avisos de
                                            seguridad.
                                        </td>
                                    </tr>
                                    <tr>
                                        <td className="border border-slate-200 px-3 py-2 font-medium">
                                            Formas Digitales (PAC autorizado SAT)
                                        </td>
                                        <td className="border border-slate-200 px-3 py-2">México</td>
                                        <td className="border border-slate-200 px-3 py-2">
                                            Timbrado y cancelación de comprobantes fiscales CFDI 4.0 ante el SAT.
                                        </td>
                                    </tr>
                                    <tr>
                                        <td className="border border-slate-200 px-3 py-2 font-medium">
                                            Meta / WhatsApp Cloud API y Mercado Pago (Opcionales)
                                        </td>
                                        <td className="border border-slate-200 px-3 py-2">Estados Unidos / México</td>
                                        <td className="border border-slate-200 px-3 py-2">
                                            Recordatorios de cita o conciliación de pagos únicamente si la clínica los
                                            configura expresamente.
                                        </td>
                                    </tr>
                                </tbody>
                            </table>
                        </div>
                        <p className="mt-2 text-xs text-slate-600">
                            El uso y transferencia de información recibida desde las APIs de Google cumple estrictamente
                            con la <em>Google API Services User Data Policy</em>, incluidos los requisitos de Uso
                            Limitado (<em>Limited Use</em>).
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            VI. Medidas de Seguridad Administrativas, Técnicas y Físicas
                        </h2>
                        <p className="mt-2">
                            Omnia Clinical implementa cifrado en tránsito (HTTPS/TLS), cifrado en reposo AES-256-GCM
                            para credenciales y certificados sensibles, aislamiento estricto por clínica mediante
                            PostgreSQL Row-Level Security (RLS), autenticación de dos factores (2FA/TOTP), control de
                            permisos basado en roles y bitácora inmutable de auditoría alineada a la{' '}
                            <strong>NOM-024-SSA3-2012</strong>.
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            VII. Derechos ARCO y Revocación del Consentimiento
                        </h2>
                        <p className="mt-2">
                            Como titular de datos personales de cuenta, tienes derecho a{' '}
                            <strong>Acceder, Rectificar, Cancelar u Oponerte (Derechos ARCO)</strong> al tratamiento de
                            tus datos, así como a revocar tu consentimiento, enviando una solicitud al correo{' '}
                            <a href={`mailto:${legal.privacy_email}`} className="font-semibold text-clinical-600 underline">
                                {legal.privacy_email}
                            </a>{' '}
                            indicando: (1) nombre completo y correo registrado, (2) documento oficial que acredite tu
                            identidad o representación legal, y (3) descripción clara del derecho que deseas ejercer.
                            Responderemos en un plazo máximo de <strong>20 días hábiles</strong> y, de resultar
                            procedente, lo haremos efectivo dentro de los <strong>15 días hábiles</strong> siguientes
                            conforme a la LFPDPPP.
                        </p>
                        <p className="mt-2 text-xs text-slate-600">
                            * Si eres paciente de una clínica que utiliza Omnia Clinical, deberás dirigir tu solicitud
                            ARCO directamente a dicha clínica o médico (Responsable de tu expediente clínico).
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            VIII. Cambios al Aviso de Privacidad
                        </h2>
                        <p className="mt-2">
                            Cualquier modificación sustancial a este Aviso de Privacidad será publicada en esta misma
                            dirección (<code className="font-mono">/privacidad</code>) indicando la nueva versión y
                            fecha de vigencia.
                        </p>
                    </section>
                </article>
            </div>
        </div>
    );
}
