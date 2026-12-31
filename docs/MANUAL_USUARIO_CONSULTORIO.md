# Manual de Usuario — Omnia Clinical (Consultorio)

> **Versión del sistema:** `v1.8.0`  
> **Edición:** Consultorio Médico (Primera Edición · Diciembre 2026)  
> **Acceso:** `https://omniaclinical.hexalux.mx`  
> **Marco normativo:** NOM-004-SSA3-2012 (Expediente Clínico), NOM-024-SSA3-2012 (SIRES), NOM-007-SSA3-2011 (Laboratorio Clínico), NOM-031-SSA2-1999 (Vacunación) y LFPDPPP.

---

## Tabla de contenido

1. [Configuración de Usuarios y Permisos](#1-configuración-de-usuarios-y-permisos)
2. [Sucursales, Sedes y Consultorios (CLUES)](#2-sucursales-sedes-y-consultorios-clues)
3. [Perfil Profesional y Directorio Médico](#3-perfil-profesional-y-directorio-médico)
4. [Catálogo de Servicios, Insumos y Laboratorio LOINC](#4-catálogo-de-servicios-insumos-y-laboratorio-loinc)
5. [Manejo de Agenda y Citas](#5-manejo-de-agenda-y-citas)
6. [Alta de Paciente y Conversión de Prospectos](#6-alta-de-paciente-y-conversión-de-prospectos)
7. [Manejo del Expediente Médico y Consultas del Día](#7-manejo-del-expediente-médico-y-consultas-del-día)
8. [Plantillas Dinámicas por Especialidad](#8-plantillas-dinámicas-por-especialidad)
9. [Cartas de Consentimiento Informado (NOM-004)](#9-cartas-de-consentimiento-informado-nom-004)
10. [Futuras Integraciones (Google Calendar, Mercado Pago y WhatsApp)](#10-futuras-integraciones-google-calendar-mercado-pago-y-whatsapp)
11. [Mapa de Manuales Siguientes](#11-mapa-de-manuales-siguientes)

---

## 1. Configuración de Usuarios y Permisos

**Ruta:** Menú lateral → **Configuración y Seguridad** → **Administración de Clínica** → pestaña **Usuarios y Permisos** (`/administracion`).

![Administración de la Clínica — Usuarios y Permisos](manual_assets/01_administracion.png)

En Omnia Clinical los **médicos son ilimitados** y los **asientos de usuario** se controlan según tu plan. Cada usuario puede ligarse a un perfil de médico o asistente.

1. Abre **Administración de Clínica** en la pestaña **Usuarios y Permisos**.
2. Captura **Nombre completo**, **Correo electrónico** y selecciona el **Rol**.
3. Asigna los permisos en lenguaje claro (*Agenda*, *Expediente*, *Seguridad / Administración*).
4. Guarda el usuario; el sistema enviará un correo de activación para definir su contraseña, aceptar Términos/Privacidad y habilitar **2FA**.

---

## 2. Sucursales, Sedes y Consultorios (CLUES)

**Ruta:** **Administración de Clínica** → pestaña **Sucursales, Salas y CLUES** (`/administracion`).

![Sucursales, Sedes y Consultorios CLUES](manual_assets/02_sucursales.png)

1. En **Sucursales y Sedes Sanitarias**, ingresa nombre, **tipo de sede** (*Clínica*, *Farmacia*, *Laboratorio* o *CEDIS*), dirección, teléfono, **CLUES**, **Responsable sanitario** y su **cédula**. Pulsa **+ Sucursal**.
2. En **Consultorios / Salas y Especialidad NOM vinculada**, captura nombre de la sala, código (`C-101`), especialidad NOM y sucursal. Pulsa **Crear consultorio / sala con plantilla NOM**.

---

## 3. Perfil Profesional y Directorio Médico

**Ruta:** **Configuración y Seguridad** → **Mi Perfil** (`/profile`).

![Mi Perfil Profesional y Directorio Médico Público](manual_assets/03_perfil.png)

1. Sube tu **foto profesional** (`JPG`, `PNG` o `WebP`, máximo 2 MB).
2. Registra **especialidad**, **subespecialidad**, **cédula profesional**, **cédula de especialidad** y **universidad**.
3. Si deseas aparecer en `/directorio`, activa la casilla de autorización y agrega **costo de consulta** y **semblanza profesional**.

---

## 4. Catálogo de Servicios, Insumos y Laboratorio LOINC

**Rutas:** `/catalogos` y `/laboratorio`.

![Catálogo de Servicios y Sucursales](manual_assets/04_catalogos.png)

![Laboratorio Clínico LOINC NOM-007-SSA3-2011](manual_assets/04b_laboratorio_loinc.png)

- En **Catálogos**, da de alta servicios, procedimientos e insumos con categoría, código y precio MXN.
- En **Laboratorio**, el catálogo mexicano LOINC / NOM-007-SSA3-2011 incluye **19 analitos** y **7 perfiles comerciales** (`QS6`, `PLIP`, `PTIR`, `BHC-BASE`, `GLU`, `PSA-T`, `HBA1C`) con deduplicación automática, tubos sugeridos e indicadores `BAJO` / `NORMAL` / `ALTO`.

---

## 5. Manejo de Agenda y Citas

**Ruta:** `/agenda`.

![Agenda y Calendario Clínico v1.7.0 con ícono Google Calendar](manual_assets/05_agenda_v170.png)

- El **ícono dinámico de Google Calendar** muestra color vivo si está conectado, ámbar si requiere reconexión y gris si está desconectado (clic lanza OAuth).
- Usa **+ Nueva cita** para buscar pacientes en tiempo real o registrar prospectos.

---

## 6. Alta de Paciente y Conversión de Prospectos

1. Desde `/agenda`, abre una cita de **Prospecto** → **Convertir a paciente**.
2. Desde `/expediente`, pulsa **+ Registrar paciente** (CURP cifrada en BD).
3. En la ficha del paciente (`/expediente/pacientes/{id}`) → **Identificación y Antecedentes**, completa **Entidad federativa (DGIS)**, **Derechohabiencia** y **Contacto de emergencia (NOM-004)**.

![Demografía NOM-024 / DGIS](manual_assets/06_demografia_nom024.png)

---

## 7. Manejo del Expediente Médico y Consultas del Día

**Rutas:** `/consultas`, `/expediente` y `/expediente/pacientes/{id}`.

![Expediente Clínico v1.7.0](manual_assets/07_expediente_v170.png)

![Ficha del Paciente v1.6.0](manual_assets/07b_paciente_v160.png)

- Barra lateral izquierda auto-ocultable (`📌` para fijar).
- Accesos rápidos superiores junto al nombre: **`+ Nueva Consulta`**, **`Agenda`**, **`Recetas QR`**, **Cartas NOM-004**, **Imprimir** y **Volver**.
- Barra lateral derecha auto-ocultable con historial de **Consultas** y medicamentos activos.

---

## 8. Plantillas Dinámicas por Especialidad

Dentro del expediente → **Especialidad (Plantillas NOM)**.

![Plantillas Dinámicas por Especialidad y Cartilla de Vacunación](manual_assets/08_plantillas_nom.png)

- Búsqueda en tiempo real dentro del catálogo **DGIS CIE-10 (14,498 claves)**.
- **Cartilla Digital de Vacunación (NOM-031-SSA2-1999)** integrada en Medicina Familiar y Pediatría.

---

## 9. Cartas de Consentimiento Informado (NOM-004)

**Ruta:** `/consentimientos`.

![Cartas de Consentimiento Informado NOM-004 v1.7.0](manual_assets/09_consentimientos_v170.png)

- Lista desplegable agrupada con las **9 cartas obligatorias** (Numeral 10.1.2) y el formato **Universal**.
- Dos testigos obligatorios, firma autógrafa digitalizada, impresión oficial y revocación por escrito.

---

## 10. Futuras Integraciones (Google Calendar, Mercado Pago y WhatsApp)

![Configuración de WhatsApp Business](manual_assets/10_whatsapp.png)

![Configuración de Mercado Pago y Terminales Point](manual_assets/10_mercadopago.png)

- **Google Calendar + MCP:** sincronización bidireccional desde el ícono de `/agenda`.
- **WhatsApp Business:** recordatorios, confirmaciones, recetas QR y bandeja `/mensajes`.
- **Mercado Pago / Point:** terminales físicas y cobros en línea bajo PCI-DSS.

---

## 11. Mapa de Manuales Siguientes

| Manual | Enfoque | Estado |
| :--- | :--- | :--- |
| **1. Consultorio** | Usuarios, sucursales, perfil, catálogos/LOINC, agenda, pacientes, expediente, plantillas, consentimientos e integraciones. | ✅ v1.8.0 |
| **2. Consultorio con Farmacia** | POS, recetas surtidas, inventario FEFO/Kárdex y compras. | ⏳ Pendiente |
| **3. Clínica** | Caja/finanzas, CFDI 4.0, RRHH/checador y laboratorio LOINC completo. | ⏳ Pendiente |
| **4. Hospital** | Admisión, camas, urgencias, quirófanos, equipos y epicrisis NOM-004. | ⏳ Pendiente |
