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

export default function LegalTerms({ legal }: { legal: LegalConfig }) {
    return (
        <div className="min-h-screen bg-slate-50 py-10 px-4 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-4xl rounded-2xl border border-slate-200 bg-white p-8 sm:p-10 shadow-sm">
                <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-200 pb-6">
                    <div className="flex items-center gap-3">
                        <img src="/images/omnia-mark.svg" alt="Omnia Clinical" className="size-10 rounded-xl" />
                        <div>
                            <h1 className="text-2xl font-bold text-slate-900">Términos y Condiciones de Uso</h1>
                            <p className="text-xs text-slate-500">
                                Versión {legal.terms_version} · Vigencia a partir del {legal.effective_date}
                            </p>
                        </div>
                    </div>
                    <div className="flex items-center gap-3 text-xs font-medium">
                        <Link href="/privacidad" className="text-clinical-600 hover:underline">
                            Ver Aviso de Privacidad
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
                        <h2 className="text-base font-semibold text-slate-900">1. Identidad del Proveedor</h2>
                        <p className="mt-2">
                            La plataforma tecnológica <strong>Omnia Clinical</strong> es operada y licenciada por{' '}
                            <strong>{legal.entity_name}</strong>, con Registro Federal de Contribuyentes (RFC){' '}
                            <strong>{legal.rfc}</strong> y domicilio en <strong>{legal.address}</strong> (en lo
                            sucesivo, el <strong>&ldquo;Proveedor&rdquo;</strong>). Al activar una cuenta, instalar la
                            plataforma o utilizar cualquier módulo de Omnia Clinical, el establecimiento médico,
                            hospital, clínica o profesional de la salud (el <strong>&ldquo;Cliente&rdquo;</strong>)
                            acepta íntegramente estos Términos y Condiciones y nuestro{' '}
                            <Link href="/privacidad" className="text-clinical-600 underline">
                                Aviso de Privacidad Integral
                            </Link>
                            .
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            2. Objeto y Modalidades de Licenciamiento
                        </h2>
                        <p className="mt-2">
                            Omnia Clinical es una plataforma de software para gestión clínica, expediente clínico
                            electrónico, agenda médica, hospitalización, farmacia, inventario, laboratorio y facturación
                            CFDI 4.0, disponible bajo dos modalidades:
                        </p>
                        <ul className="mt-2 list-disc pl-6 space-y-1">
                            <li>
                                <strong>Modalidad SaaS Multi-Tenant:</strong> acceso en la nube mediante suscripción
                                periódica, con aislamiento lógico por clínica (Row-Level Security en PostgreSQL) y
                                aceptación obligatoria por cada clínica/tenant al activar su cuenta administrativa.
                            </li>
                            <li>
                                <strong>Modalidad Corporativo On-Premise:</strong> licencia desplegada en
                                infraestructura dedicada o propia del Cliente, cuya aceptación de estos Términos se
                                formaliza una sola vez por el administrador principal de la instalación.
                            </li>
                        </ul>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            3. Planes, Licencias de Capacidad y Add-ons
                        </h2>
                        <p className="mt-2">
                            Cada suscripción define los módulos habilitados y los límites contratados de usuarios
                            activos, médicos, consultorios/sucursales, camas de hospitalización, camas de urgencias y
                            quirófanos, ampliables mediante paquetes adicionales (Add-ons). Las licencias de usuario son
                            personales e intransferibles; queda prohibido compartir credenciales entre distintas
                            personas para evadir los límites de asientos contratados o comprometer la trazabilidad
                            clínica exigida por la <strong>NOM-004-SSA3-2012</strong> y{' '}
                            <strong>NOM-024-SSA3-2012</strong>.
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            4. Deslinde de Responsabilidad Médica y Sanitaria
                        </h2>
                        <p className="mt-2">
                            Omnia Clinical es estrictamente una herramienta tecnológica de registro, organización y
                            gestión administrativa. El Proveedor <strong>no presta servicios médicos</strong>, no emite
                            diagnósticos ni sustituye el criterio clínico profesional. El Cliente y sus profesionales de
                            la salud son los únicos responsables de la veracidad de la información clínica, prescripción
                            de medicamentos, consentimientos informados, avisos ante COFEPRIS/DGIS y cumplimiento de las
                            Normas Oficiales Mexicanas aplicables.
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            5. Propiedad de los Datos y Portabilidad
                        </h2>
                        <p className="mt-2">
                            Todos los expedientes clínicos, datos de pacientes, recetas, comprobantes fiscales y
                            catálogos ingresados por el Cliente son <strong>propiedad exclusiva del Cliente</strong>. El
                            Proveedor actúa únicamente como <strong>Encargado del Tratamiento</strong> conforme a la
                            LFPDPPP. En caso de terminación del servicio, el Cliente podrá solicitar la exportación de
                            sus datos en formatos estándar antes de su eliminación segura, respetando los plazos mínimos
                            de conservación del expediente clínico (5 años conforme a la NOM-004-SSA3-2012).
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            6. Seguridad, 2FA, Inteligencia Artificial e Integraciones de Terceros
                        </h2>
                        <p className="mt-2">
                            El Cliente es responsable de custodiar sus contraseñas, certificados CSD/e.firma, tokens de
                            API/MCP y activar la <strong>autenticación de dos factores (2FA/TOTP)</strong> en las
                            cuentas de sus médicos y personal. Cuando el Cliente habilite integraciones opcionales
                            (como <strong>Google Calendar</strong>, timbrado CFDI 4.0 vía <strong>Formas Digitales</strong>
                            , cobros vía <strong>Mercado Pago</strong>, mensajería vía <strong>Meta / WhatsApp Cloud API</strong>,
                            correo transaccional o agentes de IA vía <strong>MCP</strong>), reconoce que dichas
                            plataformas de terceros se rigen además por sus propios términos, SLA y políticas de
                            disponibilidad, y que <strong>{legal.entity_name}</strong> no responde por interrupciones,
                            cambios de API o bloqueos originados en dichos proveedores externos.
                        </p>
                        <ul className="mt-2.5 list-disc space-y-1.5 pl-5 text-slate-700">
                            <li>
                                <strong>Uso de Inteligencia Artificial (BYOK — OpenAI, Google Gemini, Anthropic):</strong>{' '}
                                las funciones de asistencia con IA son estrictamente herramientas de apoyo a la
                                redacción. Sus salidas pueden contener errores u omisiones,{' '}
                                <strong>no confirman diagnósticos ni sustituyen el criterio clínico</strong>, y requieren
                                revisión, validación y firma obligatoria del profesional de la salud.
                            </li>
                            <li>
                                <strong>Procesamiento de pagos:</strong> Omnia Clinical{' '}
                                <strong>no almacena números de tarjeta, CVV ni credenciales bancarias</strong>; los
                                pagos de suscripción y cobros con terminal o enlaces se procesan directamente a través
                                de <strong>Mercado Pago</strong>.
                            </li>
                            <li>
                                <strong>Responsabilidad clínica y frente al paciente:</strong> el médico o clínica
                                (Responsable) es el único obligado a identificar a sus pacientes, entregar su propio
                                Aviso de Privacidad, recabar los consentimientos informados NOM-004 y verificar la
                                veracidad de toda la información clínica y fiscal capturada.
                            </li>
                        </ul>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            7. Propiedad Intelectual y Uso Prohibido
                        </h2>
                        <p className="mt-2">
                            El código fuente, arquitectura, marcas, logotipos, interfaces y documentación de Omnia
                            Clinical son propiedad exclusiva de <strong>{legal.entity_name}</strong>. Queda prohibida la
                            ingeniería inversa, redistribución no autorizada, pruebas de intrusión sin permiso escrito o
                            uso de la plataforma para actividades ilícitas.
                        </p>
                    </section>

                    <section>
                        <h2 className="text-base font-semibold text-slate-900">
                            8. Limitación de Responsabilidad y Jurisdicción
                        </h2>
                        <p className="mt-2">
                            En la máxima medida permitida por la legislación mexicana, la responsabilidad total del
                            Proveedor derivada del uso de la plataforma no excederá el monto efectivamente pagado por el
                            Cliente durante los últimos 3 (tres) meses de suscripción. Estos Términos se rigen por las
                            leyes federales de los <strong>Estados Unidos Mexicanos</strong>, sometiéndose las partes a
                            la jurisdicción de los tribunales competentes en México.
                        </p>
                    </section>

                    <section className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-xs text-slate-600">
                        <p>
                            <strong>Contacto y aclaraciones:</strong> {legal.entity_name} · RFC {legal.rfc} · Domicilio:{' '}
                            {legal.address} · Correo:{' '}
                            <a href={`mailto:${legal.privacy_email}`} className="text-clinical-600 underline">
                                {legal.privacy_email}
                            </a>
                        </p>
                    </section>
                </article>
            </div>
        </div>
    );
}
