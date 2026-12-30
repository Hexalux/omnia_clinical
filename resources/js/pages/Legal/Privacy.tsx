import { Link } from '@inertiajs/react';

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

                    <section id="google-api-data-policy">
                        <h2 className="text-base font-semibold text-slate-900">
                            VI. Uso de Datos de Google APIs (Google Calendar) y Uso Limitado / Google API User Data Policy
                        </h2>

                        <div className="mt-3 grid gap-4 md:grid-cols-2">
                            <div className="rounded-xl border border-slate-200 bg-slate-50/70 p-4 space-y-2.5 text-xs leading-relaxed text-slate-700">
                                <p className="font-semibold text-slate-900">Español</p>
                                <p>
                                    Cuando un profesional de la salud decide voluntariamente conectar su cuenta de{' '}
                                    <strong>Google Calendar</strong>, Omnia Clinical accede únicamente a los datos
                                    necesarios mediante los permisos (<em>scopes</em>) autorizados:
                                </p>
                                <ul className="list-disc pl-5 space-y-1">
                                    <li>
                                        <strong>Datos accedidos:</strong> dirección de correo electrónico de Google (
                                        <code className="font-mono">userinfo.email</code>), lista de calendarios y
                                        bloques de disponibilidad (<code className="font-mono">calendar.readonly</code>) y
                                        eventos de calendario (<code className="font-mono">calendar.events</code>),
                                        además de los tokens OAuth 2.0 necesarios para mantener la conexión.
                                    </li>
                                    <li>
                                        <strong>Uso de los datos:</strong> exclusivamente para sincronizar citas médicas
                                        de forma bidireccional, crear/actualizar/cancelar eventos (incluyendo enlaces
                                        opcionales de Google Meet para teleconsultas) y evitar traslapes de horario. En
                                        modo discreto se evita exponer datos clínicos sensibles del paciente.
                                    </li>
                                    <li>
                                        <strong>Compartición y terceros:</strong> los datos obtenidos de Google Calendar
                                        no se venden, no se usan para publicidad dirigida ni se transfieren a terceros
                                        (incluidos corredores de datos o plataformas publicitarias). Tampoco permiten
                                        acceso humano sin autorización expresa del usuario, salvo los supuestos mínimos
                                        legales o de seguridad.
                                    </li>
                                    <li>
                                        <strong>Inteligencia artificial (IA/ML):</strong> ningún dato sin procesar,
                                        agregado, anonimizado o derivado de Google Calendar se envía a proveedores
                                        externos de IA (como Google Gemini, Anthropic Claude u OpenAI) ni se utiliza
                                        para entrenar, desarrollar o mejorar modelos generalizados de IA o aprendizaje
                                        automático.
                                    </li>
                                    <li>
                                        <strong>Almacenamiento y protección:</strong> los tokens OAuth 2.0 se transmiten
                                        mediante HTTPS/TLS y se almacenan cifrados en reposo con{' '}
                                        <strong>AES-256-GCM</strong> en infraestructura aislada por clínica (PostgreSQL
                                        Row-Level Security), con control de acceso por roles y bitácora de auditoría.
                                    </li>
                                    <li>
                                        <strong>Retención y eliminación:</strong> los tokens y metadatos de
                                        sincronización se conservan únicamente mientras la integración permanezca
                                        activa. El usuario puede desconectar Google Calendar en cualquier momento desde{' '}
                                        <strong>Agenda → Google Calendar → Desconectar</strong> (lo que revoca el acceso
                                        y elimina los tokens almacenados) o revocar el permiso desde su cuenta de
                                        Google. También puede solicitar la eliminación definitiva escribiendo a{' '}
                                        <a href={`mailto:${legal.privacy_email}`} className="text-clinical-600 underline">
                                            {legal.privacy_email}
                                        </a>
                                        .
                                    </li>
                                </ul>
                                <p className="rounded-lg border border-clinical-200 bg-white p-2.5 text-slate-800">
                                    <strong>Declaración de Uso Limitado:</strong> El uso y la transferencia por parte de
                                    Omnia Clinical de información recibida de las APIs de Google Workspace a cualquier
                                    otra aplicación cumplirán con la{' '}
                                    <em>Google API Services User Data Policy</em>, incluidos los requisitos de Uso
                                    Limitado (<em>Limited Use</em>).
                                </p>
                            </div>

                            <div className="rounded-xl border border-slate-200 bg-slate-50/70 p-4 space-y-2.5 text-xs leading-relaxed text-slate-700" lang="en">
                                <p className="font-semibold text-slate-900">English</p>
                                <p>
                                    When a healthcare professional voluntarily connects their{' '}
                                    <strong>Google Calendar</strong> account, Omnia Clinical only accesses the data
                                    required through the explicitly authorized OAuth scopes:
                                </p>
                                <ul className="list-disc pl-5 space-y-1">
                                    <li>
                                        <strong>Data accessed:</strong> Google email address (
                                        <code className="font-mono">userinfo.email</code>), calendar list and busy/free
                                        availability (<code className="font-mono">calendar.readonly</code>), and
                                        calendar events (<code className="font-mono">calendar.events</code>), along with
                                        OAuth 2.0 tokens required to maintain the connection.
                                    </li>
                                    <li>
                                        <strong>Data use:</strong> solely to provide optional two-way medical
                                        appointment synchronization, create/update/cancel appointment events (including
                                        optional Google Meet links for teleconsultations), and prevent double-booking.
                                        Privacy mode prevents exposing sensitive patient medical data in Google
                                        Calendar.
                                    </li>
                                    <li>
                                        <strong>Data sharing:</strong> Google Calendar user data is never sold, used
                                        for targeted advertising, or transferred to third parties (including data
                                        brokers, ad platforms, or information resellers). Human access is prohibited
                                        except with explicit user consent or limited security/legal exceptions.
                                    </li>
                                    <li>
                                        <strong>AI / ML isolation:</strong> no raw, aggregated, anonymized, or derived
                                        Google Calendar data is sent to third-party AI providers (such as Google Gemini,
                                        Anthropic Claude, or OpenAI) or used to train, develop, or improve generalized
                                        AI/ML models.
                                    </li>
                                    <li>
                                        <strong>Storage &amp; protection:</strong> OAuth 2.0 tokens are transmitted over
                                        HTTPS/TLS and stored encrypted at rest using <strong>AES-256-GCM</strong> within
                                        tenant-isolated infrastructure (PostgreSQL Row-Level Security), role-based
                                        access controls, and audit logging.
                                    </li>
                                    <li>
                                        <strong>Retention &amp; deletion:</strong> tokens and sync metadata are retained
                                        only while the integration remains active. Users may disconnect anytime from{' '}
                                        <strong>Agenda → Google Calendar → Disconnect</strong> (which revokes access and
                                        deletes stored tokens) or revoke permissions in their Google Account settings.
                                        Permanent deletion can also be requested by emailing{' '}
                                        <a href={`mailto:${legal.privacy_email}`} className="text-clinical-600 underline">
                                            {legal.privacy_email}
                                        </a>
                                        .
                                    </li>
                                </ul>
                                <p className="rounded-lg border border-clinical-200 bg-white p-2.5 text-slate-800">
                                    <strong>Limited Use Disclosure:</strong> The use of raw or derived user data
                                    received from Google Workspace APIs by Omnia Clinical will adhere to the{' '}
                                    <em>Google API Services User Data Policy</em>, including the Limited Use
                                    requirements.
                                </p>
                            </div>
                        </div>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            VII. Software de Terceros: Inteligencia Artificial, WhatsApp/Meta, Pagos y Cookies
                        </h2>
                        <ul className="mt-2 list-disc space-y-2 pl-5 text-slate-700">
                            <li>
                                <strong>Proveedores de Inteligencia Artificial (Opcionales / BYOK):</strong> si una
                                clínica decide configurar su propia llave de API con <strong>OpenAI</strong>,{' '}
                                <strong>Google Gemini</strong> o <strong>Anthropic</strong> para apoyo en redacción
                                clínica, únicamente el texto enviado expresamente por el usuario se transmite al
                                proveedor elegido bajo los términos de su API. Desactivar el almacenamiento en API no
                                garantiza ausencia absoluta de retención temporal de seguridad/abuso por parte del
                                proveedor externo. Ningún dato de <strong>Google Calendar</strong> se envía a
                                proveedores de IA.
                            </li>
                            <li>
                                <strong>Mensajería WhatsApp (Meta Platforms):</strong> las confirmaciones y
                                recordatorios de citas enviados por WhatsApp se tramitan mediante{' '}
                                <strong>WhatsApp Cloud API</strong> (servidores fuera de México) conforme a las
                                políticas de Meta. Se recomienda no enviar diagnósticos ni información clínica sensible
                                en chats comerciales; el consentimiento de mensajería del paciente{' '}
                                <strong>nunca autoriza</strong> su inclusión en audiencias publicitarias.
                            </li>
                            <li>
                                <strong>Meta Pixel (solo páginas públicas):</strong> el sitio informativo público
                                (<code className="font-mono">/</code>, <code className="font-mono">/planes</code>,{' '}
                                <code className="font-mono">/terminos</code>, <code className="font-mono">/privacidad</code>)
                                utiliza Meta Pixel para medir solicitudes de demostración. Meta Pixel{' '}
                                <strong>nunca se carga dentro del expediente clínico</strong> ni en rutas autenticadas
                                con datos de pacientes.
                            </li>
                            <li>
                                <strong>Pagos (Mercado Pago):</strong> Omnia Clinical no almacena números de tarjeta,
                                códigos CVV ni credenciales bancarias; los cobros se procesan directamente en la
                                infraestructura certificada PCI-DSS de <strong>Mercado Pago</strong>.
                            </li>
                        </ul>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            VIII. Medidas de Seguridad Administrativas, Técnicas y Físicas
                        </h2>
                        <p className="mt-2">
                            Omnia Clinical implementa cifrado en tránsito (HTTPS/TLS), cifrado en reposo AES-256-GCM
                            para credenciales y certificados sensibles, aislamiento estricto por clínica mediante
                            PostgreSQL Row-Level Security (RLS), autenticación de dos factores (2FA/TOTP), control de
                            permisos basado en roles, acceso de soporte técnico únicamente bajo autorización temporal
                            revocable del cliente con enmascarado PHI y bitácora inmutable de auditoría alineada a la{' '}
                            <strong>NOM-024-SSA3-2012</strong>.
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            IX. Derechos ARCO y Revocación del Consentimiento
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
                            X. Cambios al Aviso de Privacidad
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
