# Changelog — Omnia Clinical

Todos los cambios relevantes de Omnia Clinical se documentan en este archivo siguiendo [Semantic Versioning](https://semver.org/).

## [v1.16.2] - 2027-01-02

### Mejorado — Calculadora de Add-Ons → Contratar con esta configuración
- **`Public/Plans.tsx`, `PublicLayout.tsx` y `HireTrialModal.tsx`:** el botón de la calculadora ahora dice **`Contratar con esta configuración →`** y abre el modal de contratación con el plan base elegido, el ciclo (**mensual / anual -20%**) y el desglose completo de Add-Ons y total (visible en el modal y enviado en `notes` a `contrataciones@hexalux.mx`).

## [v1.16.1] - 2027-01-01

### Corregido — CSP para Agenda Compartida de Hexalux
- **`security/headers.go`:** agregado `https://hexalux.mx` a `connect-src` en páginas públicas y extendido `isPublicMarketingPath` a `/planes`, `/especialidades`, `/seguridad-nom024` y `/directorio` para que `HexaluxDemoModal` pueda consultar horarios y agendar en vivo sin ser bloqueado por Content-Security-Policy.

## [v1.16.0] - 2027-01-01

### Agregado — Agenda Compartida Hexalux, Contratación con 60 Días de Prueba y Retención de 90 Días
- **Estándar comercial reutilizable:** documentado en [`docs/ESTANDAR_COMERCIAL_HEXALUX.md`](docs/ESTANDAR_COMERCIAL_HEXALUX.md) para Omnia Clinical, LexOficial, MozzarellaCloud y Hexalux360.
- **CTAs divididos en planes (`Welcome.tsx` y `Public/Plans.tsx`):** cada tarjeta ahora incluye **`Contratar · 60 días prueba`** (modal `HireTrialModal.tsx` con casilla obligatoria de Términos y Aviso de Privacidad, envía a `contrataciones@hexalux.mx` vía `POST /contratar`) y **`Agenda tu demo`** (modal `HexaluxDemoModal.tsx` conectado a la agenda compartida en tiempo real de `hexalux.mx/api/demo-agenda`, con respaldo automático a `/solicitar-demo`).
- **Ciclo de vida y borrado permanente (solo `super_admin`):** migración `2027_01_01_000046_add_tenant_retention_fields.go` (`deshabilitado_en`, `purgar_despues_de`). Al inhabilitar una clínica se programa una ventana de retención de **90 días**; solo el `super_admin` puede eliminar permanentemente sus datos vía `POST /admin/tenants/{id}/purgar` tras cumplirse el plazo y confirmando el nombre exacto de la clínica.

## [v1.15.2] - 2027-01-01

### Mejorado — Precios con IVA Incluido y Calculadora Interactiva de Add-Ons
- **`Welcome.tsx` y `Public/Plans.tsx`:** todos los precios actualizados a **MXN con IVA incluido**. Simplificado el texto de cada tarjeta: en ciclo anual muestra únicamente el total anual + ahorro (>2 meses) + *Sin plazo forzoso\**; en mensual muestra únicamente el precio por mes + *Sin plazo forzoso\**.
- **`Public/Plans.tsx`:** nueva **Calculadora Interactiva de Add-Ons** (plan base + usuarios, sedes, camas hospitalización, camas urgencias, quirófanos y almacenamiento) con total en vivo en mensual/anual (-20%), ahorro exacto y botón de cotización directa.

## [v1.15.1] - 2027-01-01

### Mejorado — Precios y Planes en Inicio (`Welcome.tsx`) y `/planes` (`Public/Plans.tsx`)
- **Switch Facturación mensual / anual (-20%)** en la página de inicio (`Welcome.tsx`), mostrando precio equivalente por mes, total anual, módulos incluidos y badge exacto de ahorro (**>2 meses**: `$1,896`, `$4,056`, `$11,976`, `$35,760` y `Desde $67,200 MXN`).
- **Leyenda profesional `Cancela cuando quieras*`:** visible en tarjetas mensuales y con nota legal al pie aclarando que surte efecto al concluir el periodo previamente pagado sin penalización ni reembolso proporcional.

## [v1.15.0] - 2027-01-01

### Unificado — Omnia Edge + Print Agent + Versionador (`v1.1.0` daemon)
- **`cmd/omnia-edge/main.go` + `main_test.go`:** unificados **sincronización offline**, **impresión LAN TCP 9100 / Windows Spooler seguro (`$env:OMNIA_PRINTER_NAME`)** y **verificador automático contra `GET /api/version`** en un solo binario Go sin CGO ni PostgreSQL.
- Nuevos endpoints locales: `GET /edge/version`, `GET /edge/printers` y `POST /edge/print`.
- Recompilados binarios unificados (`v1.1.0`) para Windows, Linux, macOS y Android + paquete Debian **`omnia-edge_1.1.0_amd64.deb`** con icono oficial.

## [v1.14.5] - 2027-01-01

### Mejorado — `/catalogos`
- **Precio en pesos MXN con 2 decimales:** cambiado el campo de **Nuevo servicio** en `Catalogs/Index.tsx` de `Precio (centavos MXN)` (`60000`) a `Precio (MXN)` (`$ 600.00`, `step="0.01"`). `handlers/catalogs/catalogs.go` acepta `price` redondeado a 2 decimales y conserva compatibilidad con `price_cents`.

## [v1.14.4] - 2027-01-01

### Agregado — Instaladores Omnia Edge con Iconos Oficiales (Debian `.deb` y Android `.apk`)
- **`packaging/debian/build_deb.py` + `omnia-edge.png`:** generador puro Python de paquete Debian **`omnia-edge_1.0.0_amd64.deb`** (`5.68 MB`) con servicio `systemd`, `/etc/omnia-edge/edge.env`, lanzador `.desktop` e icono oficial `hicolor/256x256`.
- **`mobile/omnia-edge-android/`:** proyecto Android listo para compilar con `MainActivity.java` (WebView + fallback offline), `AndroidManifest.xml` e iconos `mipmap-mdpi` a `mipmap-xxxhdpi`.
- **`.github/workflows/build-edge-android.yml`:** workflow de GitHub Actions que compila automáticamente el **`.apk`** (`omnia-edge-android-apk`) con JDK 17 + Android SDK + Gradle.
- **`packaging/INSTALL.md`:** guía de instalación rápida para Debian y Android.

## [v1.14.3] - 2027-01-01

### Agregado — Omnia Edge PR B, PR C y PR D (Cola Offline, SW y Daemon Ligero)
- **PR B (`resources/js/lib/offlineQueue.ts` + `ClinicalLayout.tsx`):** cola local idempotente con `crypto.randomUUID()`, `fetch('/api/v1/sync/push')`, reconexión automática (`online`/`offline`) e indicador global de estado/pendientes en el encabezado.
- **PR C (`public/sw.js` + `Consultations.tsx`):** Service Worker ligero (cachea únicamente `/build/assets/*` e `/images/*`, nunca respuestas clínicas de API) y cola offline automática al marcar **`Llegó`** sin internet.
- **PR D (`cmd/omnia-edge/main.go` + `main_test.go`):** daemon ligero en Go puro (sin CGO, sin PostgreSQL requerido) con almacén local atómico JSONL (`./data/omnia-edge-outbox.jsonl`), endpoints locales (`/edge/health`, `/edge/queue`, `/edge/enqueue`, `/edge/sync`) y worker de sincronización hacia `/api/v1/sync/push`. Compilado para **Android (`arm64`)**, **Windows (`amd64`)**, **Linux (`amd64`)** y **macOS (`arm64`)**.

## [v1.14.0] - 2027-01-01

### Agregado — Omnia Edge PR A (Backend Sync Idempotente + Android SQLite3)
- **Migración `2027_01_01_000045_create_sync_outbox_log.go`:** tabla `public.sync_outbox_log` con `UNIQUE (tenant_id, client_mutation_id)`, índices de cursor y política **PostgreSQL RLS** `sync_outbox_log_tenant_isolation`.
- **`actions/sync_offline.go` + `actions/sync_offline_test.go`:** validación estricta (`UUID`, `device_id`, allowlist `nota_clinica` | `signos_vitales` | `venta_pos` | `cita_estado`), procesamiento por lotes idempotente (máx. 50) con *dead-letter* (`rejected`), proyección automática de `cita_estado` + `pago_estado`, `ListSyncDeltas` y `GetSyncStatus`.
- **`handlers/api/syncops/syncops.go` + `routes/api.go`:** endpoints protegidos bajo `RequireBearerToken` + `NoStoreClinical` + `RateLimit`: `POST /api/v1/sync/push` (`MaxBytesReader` 2 MB), `GET /api/v1/sync/pull` y `GET /api/v1/sync/status`.
- **`docs/PLAN_OMNIA_EDGE_OFFLINE.md`:** actualizado para fijar **SQLite3 (WAL)** como motor embebido principal para **Android** y mini-PCs (sin requerir PostgreSQL en el dispositivo).

## [v1.13.0] - 2027-01-01

### Agregado — Flujo Completo de Cita → Consulta → Cobro
- **Migración `2027_01_01_000044_add_agenda_cita_workflow_and_pago_estado.go`:** agrega `llego_en`, `en_consulta_en`, `fin_consulta_en`, `pago_estado` (`pendiente` | `pagado` | `incluido_paquete`) e índice `(tenant_id, estado, pago_estado, inicia_en)` en `salud.agenda_citas`.
- **Transiciones separadas clínico vs cobro (`legacy/unified_web.go`, `legacy/expediente_advanced.go`, `handlers/agenda/agenda.go`):**
  - Nuevos estados: `llego`, `en_consulta`, `fin_consulta`, `completada`, `reprogramada`, `no_asistio`.
  - Al abrir consulta (`AtenderAgendaCita`) la cita pasa directo a **`en_consulta`** (ahorrando pasos al médico sin asistente).
  - Nueva ruta **`POST /expediente/citas/{cita}/finalizar`**: cierra el encuentro (`completado`) y pasa la cita a `fin_consulta` (o `completada` si se marca `pagado` / `incluido_paquete`).
  - Reprogramar cita (`RescheduleAgendaCita`) marca automáticamente `reprogramada`.
- **UI (`Agenda/Index.tsx`, `Consultations.tsx`, `PatientShow.tsx`):**
  - Cola de **Consultas del Día** ordenada con `en_consulta` y `llego` (FIFO por llegada) al inicio, KPIs *En sala (Llegó)* y *Por cobrar*, botones rápidos **`Llegó`** y **`Cobrar y completar`**.
  - Botón **`Finalizar consulta`** dentro de `PatientShow.tsx` cuando hay un encuentro en borrador vinculado a una cita.

## [v1.12.3] - 2026-12-31

### Seguridad Backend (`backend-security-coder`)
- **`cmd/omnia-print-agent/main.go`:** eliminada interpolación `%q` en script PowerShell (`sendWindowsSpooler`); `printerName` ahora se pasa vía variable de entorno `$env:OMNIA_PRINTER_NAME` para neutralizar inyección de comandos (CWE-78).
- **`handlers/clinicalattachments/attachments.go`, `handlers/directory/directory.go` y `handlers/profile/profile.go`:** agregado `http.MaxBytesReader` previo a `ParseMultipartForm` para acotar el cuerpo HTTP antes de parsear subidas.

## [v1.12.2] - 2026-12-31

### Corregido
- **`resources/js/layouts/ClinicalLayout.tsx`:** el sidebar de escritorio renderizaba `{group.icon}` como texto crudo (`home`, `stethoscope`, `card`, `plug`, `settings`); ahora usa `renderGroupIcon(group.icon)` igual que el drawer móvil para mostrar los iconos SVG lineales.

## [v1.12.1] - 2026-12-31

### PR 3 (`ui-ux-pro-max`): Tipografía Clínica *Medical Clean* y Tabular Nums
- **`resources/views/app.html`:** actualizado enlace a `fonts.bunny.net` con **Figtree** (encabezados) + **Noto Sans** (cuerpo) + `display=swap` (recomendación *Medical Clean* para lectura clínica en consultorios, clínicas y hospitales).
- **`resources/css/app.css`:** definidos `--font-sans` (`Noto Sans`), `--font-heading` (`Figtree`) y utilidad `.font-clinical-nums` (`tabular-nums`) para signos vitales, precios, folios, camas y resultados LOINC.

## [v1.12.0] - 2026-12-31

### PR 2 (`ui-ux-pro-max`): Fluidez Percibida, Skeletons, Agenda Móvil y Breadcrumbs
- **`resources/js/components/UiPrimitives.tsx`:** agregados `CardSkeleton` y `TableSkeleton` (`animate-pulse`, `aria-busy="true"`) listos para carga asíncrona en vistas densas.
- **`resources/js/layouts/ClinicalLayout.tsx`:** indicador superior sutil de progreso en transiciones Inertia (`router.on('start' | 'finish')`) y `overflow-x-clip` para compatibilidad con *sticky headers*.
- **`resources/js/pages/Agenda/Index.tsx`:** vista **Lista** automática por defecto en pantallas móviles (`< 768px`) cuando no se fuerza vista previa.
- **`resources/js/pages/Clinical/PatientShow.tsx`:** breadcrumbs semánticos (`Expediente Clínico / #ID · Nombre`) sobre el encabezado del paciente.

## [v1.11.4] - 2026-12-31

### PR 1 (`ui-ux-pro-max`): Cero Emojis UI y Legibilidad >= 12px Global
- **`resources/js/components/UiIcons.tsx`:** agregados 11 iconos lineales SVG (`CalendarIcon`, `FileTextIcon`, `PrinterIcon`, `HeartIcon`, `ScaleIcon`, `RulerIcon`, `ThermometerIcon`, `ActivityIcon`, `BarChartIcon`, `SparklesIcon`, `MapPinIcon`).
- **Eliminación total de emojis UI a color:** sustituidos en `PatientShow.tsx`, `Messages/Inbox.tsx`, `Public/DirectoryDoctorShow.tsx` y `Public/DirectoryIndex.tsx`.
- **Migración global `text-[9/10/11px]` → `text-xs`:** **133 ocurrencias** en 36 archivos (Público, Componentes compartidos, Tenant y Super-Admin; se conserva `PrescriptionDesigner.tsx` para escala física impresa).

## [v1.11.3] - 2026-12-31

### Coherencia Visual, Iconografía y Legibilidad (`ui-review` / `ui-a11y`)
- **`resources/js/components/UiIcons.tsx`:** nuevo conjunto ligero de iconos SVG lineales en `currentColor` (`aria-hidden="true"`, cero dependencias externas).
- **Reemplazo de emojis UI por iconos consistentes** en `ClinicalLayout.tsx` (navegación, pin, cerrar, modo día/noche), `Dashboard.tsx`, `Knowledge/Index.tsx` y `Clinical/Laboratory.tsx`.
- **Legibilidad mínima `>= 12px`:** migradas **118 ocurrencias** de `text-[9/10/11px]` a `text-xs` en `UiPrimitives.tsx`, `ClinicalLayout.tsx`, `Dashboard.tsx`, `Knowledge/Index.tsx`, `Agenda/Index.tsx`, `Clinical/Laboratory.tsx`, `Clinical/PatientShow.tsx` y `Admin/Index.tsx` (preservando `PrescriptionDesigner.tsx` para escala física de receta impresa).

## [v1.11.2] - 2026-12-31

### Accesibilidad, Diseño Móvil y Endurecimiento de Seguridad (Skills AAS)
- **`resources/css/app.css`:** agregados `@media (prefers-reduced-motion: reduce)`, anillos globales `focus-visible` (claro `#0f766e` / oscuro `#2dd4bf`), `overflow-x: clip` en `.omnia-app`, utilidad `.pb-safe` (`env(safe-area-inset-bottom)`) y contraste WCAG AA en botones oscuros (`#0f766e` sobre `#f8fafc`, `5.47:1`).
- **`security/csv.go` + `security/csv_test.go`:** helper `security.CSVCell` contra inyección de fórmulas CSV (CWE-1236), aplicado en `AdminExportSuscripcionesCSV` (`handlers/webops/admin.go`) y `ExportSTPS` (`handlers/opsclosure/opsclosure.go`).
- **`handlers/mercadopago/mp.go`:** atributo `Secure` dinámico en la cookie OAuth `omnia_mp_oauth` cuando el origen es `https://`.
- **Manuales PDF (Tomos I–IV):** paginación exacta (14 / 8 / 9 / 7 págs), recorte de barra de Chrome en Figuras 2 y 7 del Tomo I, índice alineado y metadatos unificados en `v1.11.1`.

## [v1.11.1] - 2026-12-31

### Seguridad y Accesibilidad (Auditorías `security-reviewer` + `alexa`)
- **`security/password_policy.go`:** unificado `where lower(trim(role)) in ('superadmin', 'super_admin')` en `RegistrationGateOpen` para evitar que `/register` quede abierto.
- **`security/envelope.go`:** comportamiento *fail-closed* en `APP_ENV=production` si faltan `OMNIA_ENCRYPTION_KEYS` / `APP_KEY` (sin fallback estático).
- **`security/ratelimit.go`:** `clientIP` ahora confía en `r.IP()` en lugar del encabezado `X-Forwarded-For` no validado.
- **`handlers/tenantadmin/tenantadmin.go`:** bloqueado bypass por rol `superadmin` en `canManageClinic` cuando hay sesión de soporte activa.
- **`handlers/api/tokens/tokens.go`:** incrementado `rate.Hit` ante todo fallo de autenticación y verificación `legacy.IsUserActive(r, user.ID)` antes de emitir tokens Bearer.
- **`actions/prescription_templates.go` y `handlers/prescriptiontemplates/prescriptiontemplates.go`:** validación de *magic bytes* (`http.DetectContentType`), nombres aleatorios `crypto/rand`, verificación de propiedad `tenant_id` en `ShowLogo`, `http.MaxBytesReader` y códigos HTTP correctos (`400`/`422`).
- **`resources/views/app.html`:** agregado `viewport-fit=cover` para respetar *safe areas* en iOS.

## [v1.11.0] - 2026-12-31

### Agregado
- **Colección completa de Manuales Editoriales en PDF en `/base-conocimiento`:** publicados Tomo II (*Consultorio Integral / Farmacia POS*), Tomo III (*Clínica Integral: 3 consultorios, 2 salas spa, 2 recepcionistas, Finanzas, CFDI 4.0, RRHH, Checador STPS, Laboratorio LOINC*) y Tomo IV (*Hospital Omnia: CEDIS, habitaciones/camas, quirófanos, CEyE y ropería*).

### Corregido
- **Enlace roto en menú lateral (`ClinicalLayout.tsx`):** corregido `Recetas Electrónicas` de `/recetas` (**404**) a `/inventario/recetas` tras auditoría en vivo de las 13 rutas operativas (`omnia_manuals_local`, 242 tablas con RLS).

## [v1.10.3] - 2026-12-31

### Agregado
- **Videotutoriales publicados en Base de Conocimiento (`/base-conocimiento`):** conectados los 6 enlaces oficiales de YouTube (con duraciones reales, logo reveal, cursor animado, voz de ElevenLabs y música ambiental) en `handlers/knowledge/knowledge.go`.

## [v1.10.1] - 2026-12-30

### Mejorado
- **Diseñador de Recetas Médicas (`PrescriptionDesigner.tsx`, `actions/prescription_templates.go`):**
  - Reordenamiento de variables dentro de cada zona (arrastrar chip antes/después de otro o mover entre zonas) y botones rápidos `◀` / `▶` sin necesidad de borrar y volver a agregar.
  - Control de **alineación por zona** (`Izq` / `Centro` / `Der`) y **posición del logotipo** en el encabezado (`Izq` / `Centro` / `Der`, ej. logo a la izquierda + datos del médico centrados).
  - Retrocompatible con el JSONB existente (`align` y `logo_position` opcionales en `layout_json`, sin migración adicional).

## [v1.10.0] - 2026-12-30

### Agregado
- **Diseñador de Recetas Médicas (`/recetas/disenador`):**
  - Migración `000043_create_prescription_templates.go` (`public.prescription_templates`).
  - Acciones en `actions/prescription_templates.go` y pruebas en `actions/prescription_templates_test.go`: 3 plantillas base (*Clásica Media Carta*, *Moderna Carta*, *Compacta Consultorio*), catálogo de variables arrastrables (`prescriptor`, `establecimiento`, `validación`, `paciente`, `prescripción`), subida de logotipo (`PNG`/`JPG`/`WebP` ≤ 2 MB) y validador en tiempo real del **Reglamento de Insumos para la Salud (Arts. 29–31)**, **LGS Art. 83** y **NOM-004-SSA3-2012**.
  - Interfaz visual **Drag & Drop** con 4 zonas (`Encabezado`, `Paciente`, `Medicamentos`, `Pie/Firma/QR`), selector de tamaño de papel y vista previa en vivo (`resources/js/pages/Clinical/PrescriptionDesigner.tsx`).

## [v1.9.0] - 2026-12-30

### Agregado
- **Base de Conocimiento (`/base-conocimiento`):** nuevo apartado accesible para todos los usuarios y clínicas con manuales descargables en PDF y biblioteca de videotutoriales (`handlers/knowledge/knowledge.go`, `resources/js/pages/Knowledge/Index.tsx`, enlace en menú **Principal**).
- **Manual de Usuario — Consultorio (`v1.8.0`):** edición editorial en PDF con portada, ficha de créditos, índice, cabecera con logo oficial de Omnia Clinical, 13 capturas reales en vivo y contraportada (`docs/MANUAL_USUARIO_CONSULTORIO.pdf`, `public/manuales/MANUAL_USUARIO_CONSULTORIO.pdf`, `docs/MANUAL_USUARIO_CONSULTORIO.md` y `docs/manual_assets/`).

## [v1.8.0] - 2026-12-30

### Agregado
- **Catálogo de Laboratorio MX (LOINC / NOM-007-SSA3-2011):**
  - Migración `000042_create_lab_loinc_catalog_and_results.go` con tablas `lab_analitos`, `lab_analito_rangos` (soporte para rangos globales y *overrides* por clínica/sexo/edad), `lab_estudios_catalogo`, `lab_estudio_analitos` y `lab_resultados_analitos`.
  - Archivo embebido `actions/data/catalogo_laboratorio_mx.json` con **19 analitos LOINC reales** y **7 perfiles/estudios comerciales** (`QS6`, `PLIP`, `PTIR`, `BHC-BASE`, `GLU`, `PSA-T`, `HBA1C`).
  - Acciones en `actions/lab_catalog.go`: siembra idempotente (`SeedLabCatalogMX`), desglose con deduplicación automática de analitos (`ExpandLabOrderAnalytes`), prioridad de rangos por clínica/sexo/edad (`PickReferenceRange`), agrupación de tubos de muestra (`TubeRecommendationForSample`), evaluación automática `BAJO` / `NORMAL` / `ALTO` (`EvaluateLabResult`) y captura cruda (`CaptureLabAnalyteResult`).
  - Pruebas unitarias en `actions/lab_catalog_test.go`.
  - Rutas en `routes/web.go` y handlers en `handlers/labops/labops.go`: `POST /laboratorio/catalogo/sembrar`, `POST /laboratorio/ordenes/{orden}/desglosar`, `GET /laboratorio/ordenes/{orden}/hoja-trabajo` y `POST /laboratorio/resultados/{id}/capturar`.
  - Vistas actualizadas en `Catalogs/Index.tsx` y `Clinical/Laboratory.tsx` (KPIs, catálogo LOINC, hoja de trabajo deduplicada y captura con semáforo en tiempo real).

## [v1.7.0] - 2026-12-30

### Mejorado
- **Agenda + ícono dinámico de Google Calendar (`Agenda/Index.tsx`):** se eliminó el banner superior grande (~160 px liberados) e integró un botón compacto con el ícono oficial multicolor de Google Calendar en la barra del calendario: a color vivo con punto verde cuando está conectado (abre popover con cuenta, última sync, webhook, *Sincronizar*, *Preferencias*, *MCP IA* y *Desconectar*), en ámbar cuando requiere reconexión, y en escala de grises cuando está desconectado (clic directo inicia OAuth).
- **Expediente Clínico más fluido (`Clinical/Index.tsx`):** se añadieron indicadores compactos arriba con enlaces directos a `/laboratorio` y `/hospital`, y los formularios grandes (*Registrar paciente*, *Nueva nota clínica*) ahora se despliegan bajo demanda desde botones en cabecera para priorizar la cola de pacientes por atender.
- **Cartas de Consentimiento NOM-004 (`InformedConsents.tsx`):** se reemplazaron los 10 botones sueltos por una lista desplegable agrupada (`9 Obligatorias · NOM-004 Numeral 10.1.2` + `Uso general / Consultorio`) acompañada del numeral normativo activo y un banner informativo colapsable de una línea.
- **Hospital y barra lateral (`Hospital/Index.tsx`, `ClinicalLayout.tsx`):** pestañas más cortas con scroll horizontal fluido en móvil y corrección del anclaje del panel lateral izquierdo flotante (`absolute` dentro de su contenedor) para evitar desalineaciones en monitores anchos.

## [v1.6.0] - 2026-12-30

### Mejorado
- **Panel lateral izquierdo auto-ocultable (`ClinicalLayout.tsx`):** en escritorio (`lg+`) inicia compactado en riel de íconos (`64px`), se expande suavemente como overlay flotante al pasar el ratón sin desplazar el contenido e incluye botón **📌** para fijar/desfijar (persistido en `localStorage`). Todos los grupos del menú arrancan colapsados con comportamiento tipo acordeón al dar clic.
- **Accesos rápidos superiores en el expediente (`PatientShow.tsx`):** se reubicaron `+ Nueva Consulta`, `Agenda`, `Recetas QR` y los accesos compactos (`Cartas NOM-004`, `Imprimir`, `Volver`) en la barra superior junto al nombre del paciente.
- **Barra lateral derecha auto-ocultable de Consultas (`PatientShow.tsx`):** las consultas recientes y medicamentos activos ahora viven en una pestaña lateral derecha compacta (`Consultas`) con contador que se despliega al pasar el ratón e incluye botón **📌** para fijarla en monitores anchos (en móvil/tablet se mantiene accesible debajo del expediente).

## [v1.5.3] - 2026-12-30

### Corregido
- **`Dashboard.tsx`:** uso de `mod.status === 'active'` (con etiqueta `Activo`/`Planeado`) y `mod.name` conforme al tipo `ModuleStatus`, resolviendo el fallo de TypeScript en CI y despliegue.

## [v1.5.2] - 2026-12-30

### Agregado
- **Nuevo apartado `Consultas del Día` (`/consultas`):** añadido en el menú lateral (**Atención Clínica**) para que el médico vea de un vistazo sus citas de hoy, próximos 7 días y prospectos, con filtros rápidos y botón directo **Abrir consulta →** (incluye enlaces a Google Meet cuando aplica).

### Corregido y Mejorado (Auditoría UI/UX `alexa`)
- **Botón `+ Nueva Consulta` estirado en laptop (`PatientShow.tsx`):** corregido el estiramiento vertical causado por el grid de la columna derecha (`self-start` + `items-center`), barra lateral izquierda con scroll interno en `lg+`, pestañas deslizables horizontalmente en pantallas angostas y sub-grid de resumen más amplio (`xl:grid-cols-2 2xl:grid-cols-1`).
- **Drawer móvil real en `ClinicalLayout.tsx`:** el menú lateral en `<lg` ahora se abre como cajón flotante (`fixed`) con backdrop semitransparente y auto-cierre al navegar, sin aplastar `<main>`. Encabezado móvil `sticky` con *safe-area insets* y ancho fluido `lg:w-64 xl:w-72`.
- **Modernización de cards (`UiPrimitives.tsx` y `Dashboard.tsx`):** `StatCard` con `tabular-nums`, íconos y tendencias opcionales; `SectionCard` con divisor de encabezado; `StatusPill` con punto indicador y `ring-1`; `EmptyState` enriquecido; y `Dashboard.tsx` con franja de accesos directos (`/consultas`, `/agenda`, `/expediente`).
- **Formularios de `Clinical/Index.tsx`:** grids internos responsivos (`lg:grid-cols-1 xl:grid-cols-2`) y `text-base sm:text-sm` para evitar zoom automático en Safari iOS.

## [v1.5.1] - 2026-12-30

### Mejorado
- **Cobertura completa del Modo Día / Modo Noche en Tenants y Super-Admin:**
  - Tokens `.dark .omnia-app` ampliados a botones/pestañas activas `bg-slate-900`/`bg-slate-800` (con acento teal `#0d9488` de alto contraste), tablas (`thead`, `th`, `td`, hover de filas), gradientes (`via-white`, `to-sky-50/60`), estados `red`/`blue`/`purple`/`violet`/`indigo`/`yellow` y estados `hover`.
  - Elevación sutil (`shadow-xs`) y padding responsivo en `UiPrimitives.tsx` (`StatCard`, `SectionCard`) compartidos en Dashboard, Agenda, Expediente, Administración, Certificación, Farmacia, Hospital, Finanzas, Perfil y Panel Super-Admin.

## [v1.5.0] - 2026-12-30

### Agregado
- **Agenda y Citas (`/agenda`):**
  - Buscador predictivo en vivo de pacientes (`GET /agenda/pacientes?q=...`) por nombre completo o teléfono, con vinculación directa de `paciente_id` y soporte para prospectos/nuevos pacientes (PR #64, #65).
  - Conversión de **Prospecto a paciente con expediente** desde el detalle de la cita (`POST /agenda/{appointment}/convertir-paciente`), prellenando nombre/apellidos, heredando teléfono/correo y permitiendo abrir la consulta en el mismo paso (PR #68, #69).
- **Expediente Clínico (`/expediente`):**
  - Cola de **Pacientes por atender (Agenda · Hoy y próximos 7 días)** en la parte superior de `/expediente` con acceso directo **Abrir consulta** (`/expediente/citas/{id}/atender`) y enmascarado PHI en modo soporte (PR #82, #83).
  - Formulario de **Contacto de emergencia (NOM-004)** accesible directamente desde la pestaña **Identificación y Antecedentes** y mediante clic en la tarjeta superior (PR #82, #83).
  - Buscador predictivo oficial DGIS (`GET /expediente/catalogos/buscar`) conectado al catálogo **CIE-10** (14,498 diagnósticos) en **Plantillas Dinámicas por Especialidad**, **Recetas Electrónicas QR** y **Notas de Egreso Hospitalario NOM-004** (PR #84, #85).
  - Selectores oficiales DGIS para **Entidades Federativas** y **Derechohabiencia (GIIS)** en la tarjeta **Demografía NOM-024 / DGIS** (PR #80, #81).
  - Rediseño del expediente del paciente con ficha fija lateral, alerta de alergias, barra vertical de signos vitales, resumen clínico, línea de tiempo de consultas recientes y **cálculo automático de IMC en vivo** con insignia de estado (PR #86, #87).
- **Perfil Profesional y Directorio Médico (`/profile` y `/directorio`):**
  - Migración `000039`: columna `photo_url` en `public.medical_directory_profiles` con subida segura (JPG/PNG/WebP, máx. 2 MB) y ruta pública `GET /directorio/fotos/{filename}` protegida contra *path traversal* (PR #70, #71).
  - Migración `000041`: tarjeta independiente **Perfil Profesional y Credenciales Médicas** en `/profile` (`POST /profile/profesional`) con fotografía, especialidad principal, subespecialidad/segunda especialidad, cédula profesional, cédula de especialidad y universidad; sincronizada automáticamente con el Directorio Médico Público (PR #78, #79).
- **Sedes / Sucursales vs Consultorios / Salas (Opción A):**
  - Migración `000040`: `tipo_sede` (`clinica`, `cedis`, `farmacia`, `laboratorio`) en `public.sucursales` y `limite_sedes` en `public.planes` (PR #74, #75).
  - Separación independiente de capacidad `sedes_used/sedes_limit` y `consultorios_used/consultorios_limit`; exclusión de sedes `cedis` en asignación de consultorios y en la evaluación del pilar **CLUES NOM-024**.
- **Diseño Global Responsivo y Modo Día / Modo Noche:**
  - Barra lateral colapsable (`«` / `»`, `288px` ↔ `72px`) persistida en `localStorage` en `ClinicalLayout.tsx` (PR #90, #91).
  - Layout responsivo de **2 columnas amplias en laptop** (`lg`/`xl`) en `PatientShow.tsx` (3ª columna en `2xl >= 1536px`) y grids `md:grid-cols-2 xl:grid-cols-3` en `SpecialtyTemplatesCard.tsx` para evitar campos comprimidos (PR #90, #91).
  - **Modo Día / Modo Noche** clínico global (`#0B1220` / `#111B2E` con acentos teal `#14B8A6`) con script anti-parpadeo en `app.html` y botón ☀️/🌙 en escritorio y móvil (PR #92, #93).
- **Legal y Seguridad de Software de Terceros (`/terminos`, `/privacidad`, `/seguridad-nom024`):**
  - Cláusulas reforzadas sobre **IA BYOK** (OpenAI/Google Gemini/Anthropic como apoyo de redacción, sin sustituir criterio médico ni enviar datos de Google Calendar), **WhatsApp Cloud API / Meta**, alcance de **Meta Pixel** (exclusivo en páginas públicas), **Mercado Pago** (sin almacenamiento de tarjetas/CVV), delimitación Responsable vs Encargado y gobernanza de Soporte Autorizado / LFPDPPP (PR #88, #89).

### Corregido
- **Google Calendar OAuth:** manejo tipado de `invalid_grant` (`ErrTokenRevoked`), persistencia de `refresh_token` rotado, pausa automática de sincronización en tokens revocados y botón directo **Reconectar Google Calendar** (PR #64, #65).
- **Zona horaria en Agenda:** parseo de fechas `datetime-local` con `time.ParseInLocation` usando la zona horaria del navegador/clínica (`America/Mexico_City` por defecto con `time/tzdata`), corrigiendo el desfase de 6 horas UTC y las confirmaciones por WhatsApp (PR #64, #65).
- **Timeout 503 en `POST /agenda`:** eliminado auto-bloqueo de fila (deadlock) en PostgreSQL entre la transacción externa y `gcal.PushCita`, y agregado timeout acotado de 8 s en llamadas externas a Google Calendar (PR #66, #67).
- **Administración de clínica:** separación de conteos entre sucursales y consultorios/salas permitiendo crear el primer consultorio y editar la sucursal en planes con límite 1 (PR #72, #73).
- **Resolución de tenant en `GET /profile`:** respaldo a `user.TenantID` fuera del middleware `RequireTenant` para mostrar el módulo de Directorio Médico y foto (PR #76, #77).
- **Dependencias Go:** `go mod tidy` moviendo `github.com/skip2/go-qrcode` a dependencia directa en `go.mod` (PR #64, #65).

### Base de datos / Migraciones
- `2026_12_19_000039_add_photo_url_to_medical_directory_profiles`
- `2026_12_19_000040_add_tipo_sede_and_plan_limite_sedes`
- `2026_12_19_000041_add_doctor_professional_fields_to_users`

---

## [v1.4.0] y anteriores
- `v1.4.0` — Planes y precios oficiales MXN, médicos ilimitados, descuento anual -20%, WhatsApp y Mercado Pago en todos los planes.
- `v1.3.1`–`v1.3.3` — Meta Pixel en páginas públicas, CTAs de WhatsApp (`Contact`) y modal de solicitud de demo (`Lead`).
- `v1.3.0` — Acceso de soporte autorizado por el cliente, RLS, enmascarado PHI y bitácora NOM-004/024.
- `v1.2.0`–`v1.2.5` — Páginas legales LFPDPPP, 2FA autoservicio, panel SMTP dinámico y selector de calendario de Google.
- `v1.1.0` — Calendario visual, sincronización bidireccional Google Calendar y servidor MCP (`/api/mcp`).
- `v1.0.0` — Lanzamiento público en producción sobre Laravel for Go + React 19 + Inertia v3 + PostgreSQL 17 RLS.
