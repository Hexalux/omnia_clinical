# Plan Maestro de Futuras Implementaciones e Investigaciones — Omnia Clinical

> Documento vivo para ordenar investigaciones previas, requisitos regulatorios (NOM / SSA / DGIS), análisis competitivo y la hoja de ruta por olas de implementación en **Omnia Clinical** (SaaS y On-Premise).

---

## 1. Fase 0 — Qué investigar primero (antes de programar)

Antes de escribir código para las nuevas olas, se deben completar estas **5 investigaciones** para evitar retrabajo y definir contratos de datos exactos:

| # | Investigación | Qué validar / entregar | Prioridad |
| :-: | :--- | :--- | :---: |
| **I-1** | **Auditoría del Expediente Clínico actual** *(Punto 8)* | Revisar modelos, migraciones y UI actuales para confirmar qué ya existe y qué falta en: datos de identificación del paciente (demográficos + contacto de emergencia), antecedentes médicos/heredofamiliares, alergias y medicamentos activos, consulta médica (motivo, exploración, diagnóstico CIE-10, tratamiento), signos vitales, prescripciones, estudios de laboratorio/imagen integrados y si el laboratorio propio ya permite subir resultados/archivos. | **Alta** |
| **I-2** | **Normatividad NOM / SSA / DGIS y Reportes oficiales** *(Puntos 7, 10 y 11)* | Consultar y descargar normas oficiales desde `http://www.dgis.salud.gob.mx/contenidos/normatividad/normas_gobmx.html`. Validar brechas contra **NOM-004-SSA3-2012**, **NOM-024-SSA3-2012** (ruta de certificación **SIRES**), encuadre regulatorio de **NOM-241-SSA1-2025** (ScDM), y estructura exacta de **Reportes SSA / SUIVE** y normas de especialidades prioritarias. | **Alta** |
| **I-3** | **Benchmarking competitivo: `lumasvi.com` y `salvir.com`** *(Punto 12)* | Analizar propuesta de valor, módulos, flujos de expediente/plantillas, recetas, directorio médico, precios, límites de almacenamiento y diferenciadores frente a Omnia Clinical. | **Alta** |
| **I-4** | **Estrategia de cuotas de almacenamiento por Tenant** *(Punto 13)* | Evaluar viabilidad técnica y comercial: separar **almacenamiento de archivos/adjuntos** (fotos clínicas, PDFs, radiografías, firmas — fácil y preciso medir por `tenant_id` en disco/S3) vs. **tamaño de base de datos compartida en SaaS** (costoso e impreciso medir MB exactos por tenant en PostgreSQL compartido; recomendable controlar por cuota de archivos + límite de usuarios/asientos). | **Media** |
| **I-5** | **Revisión de integraciones actuales (WhatsApp, Correo, PDF/QR)** *(Puntos 2 y 6)* | Verificar el estado actual de los módulos de mensajería/WhatsApp, colas (`omnia-clinical-queue`), scheduler (`omnia-clinical-scheduler`) y generación PDF (`clinicalpdf` / Gotenberg) para reutilizarlos en recetas con QR y recordatorios 24 h. | **Media** |

---

## 2. Catálogo completo de iniciativas capturadas

### 2.1 Indicadores y Tableros de Negocio / Operación *(Punto 1)*
- **Modo SaaS (Panel Super-Admin)**:
  - Informes de negocio: cobros, ingresos (MRR/ARR), pagos pendientes/vencidos, renovaciones.
  - Distribución de tenants por plan, estado (activos/suspendidos/prueba), add-ons contratados y capacidad usada.
  - Métricas de soporte autorizado (sesiones, tiempos de respuesta, tickets atendidos) y salud de plataforma/respaldos.
- **Modo On-Premise / Clínica (Panel Dirección / Administración)**:
  - **Atención médica**: cantidad de pacientes atendidos por consultorio, por médico y por periodo.
  - **Farmacia**: surtido de recetas, inventario actual de farmacia, alertas de stock mínimo y caducidades.
  - **Abastecimiento y CEDIS**: compras a proveedores, seguimiento de entrega de mercancía, inventario de CEDIS y traspasos entre almacenes/sucursales.

### 2.2 Receta Electrónica con QR y WhatsApp *(Punto 2)*
- Generación de **receta electrónica con código QR** verificable (folio, cédula, vigencia, hash de integridad) cumpliendo reglas de prescripción (**Ley General de Salud Arts. 226 y 240 / Reglamento de Insumos para la Salud Arts. 28–32**, antibióticos y controlados fracciones I, II y III).
- Envío directo de la receta al paciente por **WhatsApp** (y correo opcional).

### 2.3 Directorio Médico con Consentimiento Legal Revocable *(Punto 3)*
- Directorio médico público para que pacientes busquen doctores y **agenden citas en línea**.
- **Elegibilidad**: habilitado únicamente para médicos en los **2 primeros planes** (`consultorio-esencial` y `consultorio-integral`).
- **Consentimiento legal obligatorio**:
  - Redactar documento legal específico donde el médico autoriza expresamente ser publicitado en el directorio.
  - Si acepta → aparece publicado; si no acepta → no aparece.
  - **Código / enlace de publicación por consultorio** (para compartir o incrustar).
  - **Revocable en cualquier momento** por el médico (despublicación inmediata + registro en bitácora legal).

### 2.4 Evidencia Clínica, Consentimientos y Firma Autógrafa *(Punto 4)*
- Subida de **fotos clínicas** ligadas directamente al expediente del paciente (con control de acceso y auditoría NOM-024).
- **Consentimientos informados** con soporte para:
  - **Firma autógrafa digitalizada** (captura en pantalla táctil / pad de firma, estampada con sello de tiempo y hash).
  - Carga de **consentimiento firmado autógrafamente en papel** (escaneo/foto PDF vinculada al expediente).

### 2.5 Resultados de Laboratorios e Imagenología *(Punto 5)*
- Subida de **documentos PDF y fotos** de resultados de **laboratorios externos**, radiografías e imagenología ligados al expediente/orden.
- **Laboratorio propio**: verificar si el módulo actual permite adjuntar resultados y archivos directamente desde el flujo de laboratorio; si no existe, implementarlo (alineado a **NOM-007-SSA3-2011** y **NOM-229-SSA1-2002**).

### 2.6 Integración Propia con WhatsApp Business Cloud API, Webhook y Opt-in *(Punto 6 ampliado)*
- **Arquitectura de integración directa con Meta Cloud API (`POST /{phone-number-id}/messages`, `type: template`)**:
  - **Webhook propio** en Omnia Clinical (`GET` verificación + `POST` recepción firmada con `X-Hub-Signature-256`) exclusivamente para envío informativo, captura de respuestas (`CONFIRMAR` / `BAJA`), registro de opt-in entrante y actualización de estados de entrega (`sent`, `delivered`, `read`, `failed`).
  - **Alcance de envíos (plantillas categoría `Utility`)**:
    1. Confirmación de agenda al instante (`appointment_update`).
    2. Recordatorio automático **24 horas antes** por WhatsApp y correo (`appointment_update`).
    3. Envío de **recetas electrónicas con QR** (PDF/enlace seguro).
    4. Notificación y envío de **resultados de estudios** de laboratorio/imagenología.
- **Sistema de Opt-in obligatorio y auditable por Meta (tabla `patient_whatsapp_consents`)**:
  - Guarda prueba comprobable: `tenant_id`, `paciente_id`, `phone_e164`, `scope` (`appointments`, `prescriptions`, `lab_results`), `channel` (`web_checkbox` | `reception_qr_inbound` | `reception_tablet_signature` | `reception_staff_logged`), `consent_text_version`, `accepted_at`, `ip_address` / `captured_by_user_id`, `evidence_ref` (ej. `wa_message_id` o firma digital), `revoked_at` (baja inmediata al responder `BAJA`).
  - **Canales de captura de opt-in**:
    - **Agendamiento en línea**: checkbox explícito junto a Términos y Condiciones (*"Acepto recibir por WhatsApp la confirmación de mi cita, recordatorio 24 h antes, recetas y resultados de estudios"*).
    - **Paciente presencial en consultorio (prioritarios)**:
      1. **QR en mostrador de recepción (Opción 1 — más segura y automática)**: el paciente escanea el QR de la clínica con mensaje pre-llenado (*"Hola, soy [Nombre] y quiero recibir la confirmación de mi cita"*). Al enviarlo, el webhook propio de Omnia detecta el mensaje entrante, registra automáticamente el opt-in con `wa_message_id` y abre la ventana de 24 h.
      2. **Registro presencial en recepción con constancia (Opción 2/3)**: casilla de autorización en tablet/alta de paciente con firma digitalizada o registro auditable por recepcionista (`fecha/hora`, `recepcionista`, constancia firmada) + mecanismo de baja automática respondiendo `BAJA`.
- **Requisitos operativos previos**: número WhatsApp Business verificado, cuenta Meta Business verificada y plantillas `Utility` aprobadas en Meta Business Suite.

### 2.7 Reportes Oficiales SSA / SUIVE *(Punto 7)*
- Investigar y diseñar la exportación de reportes estadísticos exigidos por la Secretaría de Salud (**SUIVE**, epidemiología, enfermedades crónicas).

### 2.8 Completitud del Expediente Clínico Base *(Punto 8)*
- Verificar/completar en el núcleo:
  - Datos de identificación del paciente (demográficos + **contacto de emergencia**).
  - **Antecedentes médicos**: historial familiar, alergias y medicamentos actuales.
  - **Consultas médicas**: motivo, exploración física, diagnóstico (CIE-10) y tratamiento.
  - Estudios de laboratorio, resultados e imágenes integradas.
  - Prescripciones y signos vitales.

### 2.9 Plantillas Dinámicas por Especialidad *(Puntos 9 y 11)*
Arquitectura en dos capas:
1. **Núcleo base (100% NOM-004 + NOM-024)**: aplica para medicina general y cualquier consulta sin campos innecesarios.
2. **Motor de plantillas dinámicas por especialidad**: formularios adaptados por especialidad.

#### Especialidades Prioritarias (Primera entrega)
| Especialidad | Norma de referencia | Requerimientos funcionales clave |
| :--- | :--- | :--- |
| **Nutrición** | NOM-008-SSA3-2017 | Antropometría completa, seguimiento de obesidad/IMC, metas nutricionales. |
| **Odontología** | NOM-013-SSA2-2015 | **Odontograma digital** (inicial y de seguimiento), consentimientos específicos, control de infecciones. |
| **Medicina Interna** | NOM-015-SSA2-2010 / NOM-030-SSA2-2009 | Diabetes (HbA1c, pie diabético, fondo de ojo), Hipertensión (riesgo cardiovascular, bitácora TA, metas), base para SUIVE. |
| **Fisioterapia y Rehabilitación** | NOM-015-SSA3-2012 | Valoraciones funcionales, escalas de movilidad y notas de evolución por sesión. |

#### Especialidades de Segunda Entrega (Roadmap extendido)
| Especialidad / Área | Norma de referencia | Requerimientos funcionales clave |
| :--- | :--- | :--- |
| **Ginecología y Obstetricia** | NOM-007-SSA2-2016 | Control prenatal por trimestres, partograma, riesgo obstétrico, tamiz neonatal, recién nacido. |
| **Pediatría** | NOM-031-SSA2-1999 | Curvas de crecimiento (peso/talla/IMC), cartilla de vacunación, control del niño sano. |
| **Medicina Estética** | NOM-004 / Consentimientos | **Mapa facial interactivo**, registro fotográfico antes/después, insumos/lotes aplicados. |
| **Psicología / Psiquiatría** | NOM-025-SSA2-2014 | Escalas psicométricas y de riesgo, consentimientos de internamiento, control de fármacos. |
| **Tricología** | NOM-004 / Especialidad | Ficha capilar, seguimiento fotográfico y tratamientos. |
| **Anestesiología** | NOM-006-SSA3-2011 | Valoración preanestésica, hoja transanestésica (signos continuos), nota postanestésica. |
| **Urgencias** | NOM-027-SSA3-2013 | Clasificación Triage, hoja de atención y tiempos de respuesta. |
| **Oncología / Cuidados Paliativos** | NOM-011-SSA3-2014 / NOM-041-SSA2-2011 | Escalas de dolor, directrices anticipadas, tamizaje y esquemas de quimioterapia. |
| **Hemodiálisis y Nefrología** | NOM-003-SSA3-2010 | Bitácora por sesión, parámetros de máquina, peso seco y serologías. |

### 2.10 Marco Regulatorio Base y Servicios Auxiliares *(Puntos 10 y 11)*
- **NOM-024-SSA3-2012** (SIRES): seguridad, control de accesos, integridad/inalterabilidad, firma electrónica, respaldos, interoperabilidad CIE-10 y CURP.
- **NOM-004-SSA3-2012**: estructura documental del expediente clínico, conservación (mínimo 5 años) y confidencialidad.
- **NOM-241-SSA1-2025**: revisar encuadre de *Software como Dispositivo Médico (ScDM)* para no cruzar inadvertidamente a diagnóstico automatizado sin registro sanitario.
- **Servicios auxiliares**:
  - **NOM-007-SSA3-2011** (Laboratorios clínicos): órdenes, valores de referencia, validación por químico responsable.
  - **NOM-229-SSA1-2002** (Imagenología y Rayos X): dosis de radiación, justificación médica e interpretación radiológica.
  - **Ley General de Salud (Arts. 226 y 240) / Reglamento de Insumos para la Salud (Arts. 28–32)** (Receta electrónica y farmacia): reglas de prescripción de antibióticos y controlados fracciones I, II y III (nota: `NOM-072-SSA1-2012` aplica a etiquetado de medicamentos, no a prescripción).
  - **NOM-010-SSA2-2010** (VIH / ITS): confidencialidad reforzada y seguimiento antirretroviral.
- Fuente oficial de descarga de normas: `http://www.dgis.salud.gob.mx/contenidos/normatividad/normas_gobmx.html`.

### 2.11 Cuotas de Almacenamiento por Tenant *(Punto 13)*
- **Recomendación inicial a validar en I-4**:
  - **Sí segmentar y medir almacenamiento de archivos/adjuntos** (fotos clínicas, PDFs de laboratorio, radiografías, consentimientos firmados) por `tenant_id` (tabla `tenant_storage_objects` o columna `size_bytes` en adjuntos) → permite definir cuotas claras por plan (ej. 5 GB / 20 GB / 100 GB) y paquetes add-on de almacenamiento.
  - **No segmentar por MB exactos de filas PostgreSQL en SaaS multi-tenant compartido**, ya que calcular tamaño físico por tenant en tablas compartidas con índices/TOAST/VACUUM es costoso e impreciso; la carga de BD ya se controla eficazmente mediante límites de usuarios, consultorios, camas y retención.

---

## 3. Orden recomendado de ejecución (Roadmap por Olas)

```mermaid
flowchart LR
    F0["Fase 0\nInvestigaciones I-1 a I-5"] --> O1["Ola 1\nNúcleo NOM-004/024,\nAdjuntos, Firma,\nReceta QR y WhatsApp"]
    O1 --> O2["Ola 2\nIndicadores KPIs\nSaaS y On-Premise\n+ Cuotas de Storage"]
    O2 --> O3["Ola 3\nPlantillas Especialidad\n(Nutrición, Odontología,\nMed. Interna, Fisio)\n+ Reportes SSA/SUIVE"]
    O3 --> O4["Ola 4\nDirectorio Médico\n(Planes 1 y 2 +\nConsentimiento Revocable)"]
```

### Detalle de ejecución por Ola
1. **Fase 0 — Investigaciones (1–2 sesiones)**:
   - Ejecutar **I-1** (auditoría real del expediente en el código), **I-2** (normas DGIS + brechas NOM-004/024/241/SUIVE), **I-3** (análisis de `lumasvi.com` y `salvir.com`), **I-4** (diseño de cuotas de almacenamiento) e **I-5** (estado de WhatsApp/PDF).
2. **Ola 1 — Valor clínico inmediato y retención**:
   - Cerrar brechas del expediente base (Punto 8).
   - Adjuntos clínicos + laboratorio propio/externo + consentimientos con firma autógrafa digitalizada (Puntos 4 y 5) con conteo de `size_bytes` por tenant desde el día uno (Punto 13).
   - Receta electrónica con QR + envío por WhatsApp + confirmación instantánea y recordatorio 24 h (Puntos 2 y 6).
3. **Ola 2 — Visibilidad gerencial y monetización**:
   - Tableros de **Indicadores** para Super-Admin SaaS y para operación On-Premise/Clínica (Punto 1).
   - Panel y límites de cuota de almacenamiento de archivos por plan (Punto 13).
4. **Ola 3 — Diferenciación por especialidad y cumplimiento SSA**:
   - Motor de plantillas dinámicas + las 4 especialidades prioritarias: **Nutrición, Odontología (odontograma), Medicina Interna y Fisioterapia/Rehabilitación** (Puntos 9 y 11).
   - Exportación de reportes **SSA / SUIVE** (Punto 7).
5. **Ola 4 — Canal de adquisición para consultorios**:
   - **Directorio Médico** público para los 2 primeros planes, con consentimiento legal expreso, código de publicación y revocación inmediata (Punto 3).

---

## 4. Resultados de Fase 0 (Auditoría de Código, Competencia y Normatividad)

### 4.1 Auditoría histórica inicial de Omnia Clinical (I-1 e I-5 — brechas implementadas en Olas 1–4)

> *Nota de estado*: Las brechas listadas abajo corresponden a la auditoría inicial de Fase 0 y fueron **implementadas** en las Olas 1A–4 (contacto de emergencia, medicamentos activos, `clinical_attachments`, firma autógrafa digitalizada, receta electrónica QR, `SendTemplate` + webhook Meta + opt-in, KPIs, 13 plantillas NOM, SUIVE-1 y Directorio Médico).

| Área | Ya existía antes de Fase 0 | Implementado en Olas 1–4 |
| :--- | :--- | :--- |
| **Identificación y Demografía** (`legacy/expediente_advanced.go`) | Nombres, apellidos, fecha nac., sexo, tipo sangre, teléfono, correo, CURP cifrada y 12 claves demográficas DGIS (entidad, municipio, localidad, CP, derechohabiencia, lengua indígena, escolaridad). | Agregar **contacto de emergencia** (`nombre`, `telefono`, `parentesco`). |
| **Antecedentes y Alergias** (`AntecedentesRecord`) | `AHF` (heredofamiliares), `APP`, `APNP`, `AGO` y `Alergias`. | Agregar tabla/sección estructurada de **medicamentos actuales activos** del paciente. |
| **Consulta y Signos Vitales** (`ClinicalNoteRecord`, `SignosVitalesRecord`) | Notas clínicas versionadas/inmutables con firma SHA-256 + enmiendas NOM-024; signos vitales (peso, talla, temperatura, TA, FC, FR). | Estructurar campos separados en consulta (**motivo, exploración, diagnóstico CIE-10 principal/secundarios, tratamiento**) + SpO2/IMC automático. |
| **Consentimientos y Evidencia** (`ConsentimientoRecord`) | Consentimiento en texto con firma hash del profesional. | Agregar **firma autógrafa digitalizada** (canvas táctil PNG/SVG + hash + timestamp), carga de consentimiento escaneado y **fotos clínicas** ligadas al expediente (`clinical_attachments` con `size_bytes`). |
| **Laboratorio e Imagenología** (`LabOrder`, `legacy/lab_advanced.go`) | Catálogo de estudios (`propio` / `maquila`), convenios, muestras, órdenes y resultado en texto (`ResultText`). | Agregar carga de **PDFs e imágenes** tanto para **laboratorios externos / radiografías** como para **laboratorio propio**. |
| **Receta Electrónica** (`RecetaSolicitudRecord`) | Folio, `nota_hash`, enlace a farmacia y generación PDF (`clinicalpdf`). | Embeber **código QR verificable**, endpoint público `/verificar-receta/{folio}`, firma autógrafa digitalizada del médico y envío directo por WhatsApp. |
| **WhatsApp Business Cloud API** (`integrations/whatsapp.go`, `handlers/api/webhooks`) | Cliente base Graph API v21.0 (`SendText`) y constante `ErrConsentRequired`. | Implementar `SendTemplate` (`type: template`, categoría `Utility`), **webhook propio** (`GET` verify + `POST` HMAC `X-Hub-Signature-256`), tabla `patient_whatsapp_consents` (opt-in web + **QR en recepción** + baja `BAJA`) y cron de recordatorios 24 h. |

### 4.2 Benchmarking: `lumasvi.com` vs `salvir.com` vs Omnia Clinical (I-3)

- **LUMASVI Doctors (`lumasvi.com`)**: destaca en **receta electrónica con QR y endpoint público de validación**, firma autógrafa digitalizada, directorio médico con agenda en línea, asistente WhatsApp y pruebas largas (60 días). Orientado a consultorio.
- **Salvir (`salvir.com`)**: compite agresivamente en precio para consultorio individual (**\$169 MXN/mes** o **\$1,690 MXN/año** IVA incluido, pacientes ilimitados), presume **certificación oficial NOM-024 (DGIS/SIRES)**, recordatorios WhatsApp, adjuntos PDF/JPG/PNG e indicadores simples.
- **Posicionamiento de Omnia Clinical**: Omnia ya supera ampliamente a ambos en alcance **clínico-hospitalario** (Hospitalización, Quirófanos, Urgencias, Farmacia/CEDIS, Inventario, Compras, RRHH/Nómina, CFDI 4.0 y modo On-Premise). Cerrar la **Ola 1** (WhatsApp Cloud API + Opt-in QR, Receta QR, Adjuntos/Firma) y la **Ola 2** (Indicadores) iguala sus fortalezas de consultorio manteniendo la ventaja hospitalaria y empresarial.

#### Estrategia de Fusión para la Landing Page de Omnia (`resources/js/pages/Welcome.tsx`)
Comparando las páginas públicas de `lumasvi.com`, `salvir.com` y nuestra `Welcome.tsx` actual, estos son los elementos clave a fusionar en la landing de Omnia:

| Elemento | Qué funciona en Lumasvi / Salvir | Cómo fusionarlo en `Welcome.tsx` de Omnia Clinical |
| :--- | :--- | :--- |
| **Hero dual (Consultorio + Hospital)** | Lumasvi separa CTA para médicos y pacientes; Salvir abre con simplicidad + NOM-024 + prueba sin fricción. | Mantener posicionamiento ERP médico completo, pero agregar **dos caminos claros en el Hero**: *"Soy consultorio independiente"* (agenda + ECE + receta QR + WhatsApp) y *"Soy clínica u hospital"* (hospitalización + farmacia FEFO + CFDI 4.0 + On-Premise), con botón de **demo guiada** y **acceso a prueba**. |
| **Pilar visual "Reduce ausencias con WhatsApp"** | Ambos destacan recordatorios/confirmaciones automáticas por WhatsApp y reducción de *no-shows* (Salvir añade ficha previa del paciente). | Incorporar bloque dedicado a **Agenda + WhatsApp oficial con Opt-in comprobable (Meta Cloud API)**: confirmación al instante, recordatorio 24 h y QR en recepción. |
| **Receta QR verificable + Firma digitalizada** | Lumasvi convierte la receta con QR público y firma digitalizada en argumento de venta estrella. | Añadir tarjeta/captura interactiva mostrando la **Receta Electrónica con QR**, validación pública de autenticidad y envío directo al WhatsApp del paciente. |
| **Especialidades sin campos estorbosos** | Salvir resalta historias personalizables por especialidad (nutrición, psicología, fisioterapia, odontología). | Agregar banda de **Plantillas por especialidad** (Nutrición, Odontología con odontograma, Medicina Interna, Fisioterapia, Ginecología, Pediatría) destacando cumplimiento NOM. |
| **Sección de Seguridad y Confianza** | Salvir dedica bloque exclusivo a cifrado, respaldos diarios, LFPDPPP y NOM-024/004. | Reforzar el bloque de confianza de Omnia destacando **PostgreSQL 17 con RLS por clínica, MFA TOTP, auditoría inmutable SHA-256, modo SaaS o On-Premise en servidor propio** y acceso de soporte solo con consentimiento revocable. |
| **Directorio Médico (Ola 4)** | Lumasvi atrae tráfico orgánico con buscador público de médicos por especialidad/ciudad. | Cuando se libere la Ola 4, incorporar enlace superior **"Directorio Médico"** exclusivo para médicos de los planes 1 y 2 con consentimiento expreso. |
| **Tabla de Planes y Transparencia** | Salvir muestra precios transparentes sin letras chiquitas; Lumasvi ofrece mensual vs anual. | Mostrar comparativa clara de los planes reales de Omnia (**Consultorio Esencial, Consultorio Integral, Clínica, Hospital Completo y Corporativo On-Premise** con médicos ilimitados), con toggle Mensual / Anual. |

### 4.3 Hallazgos Regulatorios clave (I-2)
- **SUIVE-1 (NOM-017-SSA2-2012)**: requiere conteo semanal de casos nuevos por **CIE-10**, desglosados por **edad y sexo**, vinculados a la clave **CLUES** de la unidad médica. Omnia **ya cuenta con CLUES en sucursales, sexo, fecha de nacimiento y catálogo CIE-10**, por lo que la exportación SUIVE-1 es directa una vez que el diagnóstico CIE-10 esté estructurado en consulta.
- **NOM-024 (SIRES)**: Omnia ya cubre la base técnica (CURP cifrada, catálogos DGIS, inmutabilidad SHA-256, auditoría, RBAC/2FA, respaldos); la Ola 1 cierra los faltantes documentales NOM-004.
- **NOM-241-SSA1-2025 (ScDM)**: diseñar plantillas e indicadores exclusivamente como apoyo documental y administrativo (sin diagnóstico clínico automatizado) para evitar clasificación como dispositivo médico.

---

## 5. Orden recomendado para comenzar a programar (Ola 1 paso a paso)

1. **Entrega 1A — WhatsApp Business Cloud API + Webhook propio + Opt-in (Web y QR de recepción)** + recordatorio 24 h y confirmación instantánea de cita.
2. **Entrega 1B — Brechas del Expediente Base + Adjuntos Clínicos (`clinical_attachments` con conteo `size_bytes`) + Firma Autógrafa Digitalizada + Resultados PDF/Imagen (lab propio y externo)**.
3. **Entrega 1C — Receta Electrónica con QR verificable + envío por WhatsApp**.
4. **Entrega 2 — Indicadores (KPIs) Super-Admin SaaS y Operación On-Premise**.
5. **Entrega 3 — Plantillas Dinámicas (Nutrición, Odontología, Medicina Interna, Fisioterapia) + Reporte SUIVE-1**.
6. **Entrega 4 — Directorio Médico (Planes 1 y 2) con consentimiento legal revocable**.

