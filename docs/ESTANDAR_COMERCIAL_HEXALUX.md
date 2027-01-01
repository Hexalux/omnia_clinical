# Estándar Comercial Hexalux (Planes, Precios, Agenda Compartida y Retención)

Documento de referencia reutilizable para **Omnia Clinical**, **LexOficial**, **MozzarellaCloud** y **Hexalux360**.

## 1. Disposición de Planes y Precios

- **Selector superior**: Switch `Pago Mensual` / `Pago Anual de Contado (-20%)`.
- **Impuestos**: Todos los precios se muestran en **MXN con IVA incluido**.
- **Descuento anual**: **20% de descuento** en pago anual de contado (equivale a **más de 2 meses de ahorro**).
- **Vista Mensual**: Precio por mes + leyenda `IVA incluido · Sin plazo forzoso*`.
- **Vista Anual**: Precio total anual + badge `Ahorras $X MXN (>2 meses)` + leyenda `IVA incluido · Sin plazo forzoso*`.
- **Leyenda legal obligatoria al pie de los planes**:
  > **\* Cancela cuando quieras:** la cancelación puede solicitarse en cualquier momento sin penalización y surtirá efecto al concluir el periodo de facturación vigente previamente pagado. No aplican reembolsos proporcionales por periodos ya iniciados. Todos los precios están expresados en MXN e **incluyen IVA**.
- **Calculadora interactiva de Add-Ons**: Permite elegir el plan base y sumar capacidades opcionales (usuarios, sedes, camas, quirófanos, storage, etc.) aplicando automáticamente el mismo `-20%` anual e IVA incluido.

## 2. Botones de Acción (CTA) por Tarjeta de Plan

Cada tarjeta divide la acción en dos botones claros:

1. **`Agenda tu demo`** → Abre el selector de fecha y horario conectado a la **Agenda Compartida de Hexalux** (`hexalux.mx`).
2. **`Contratar · 60 días de prueba`** → Abre el formulario de alta/contratación con **casilla obligatoria** de aceptación de Términos y Condiciones y Aviso de Privacidad (sin marcarla no es posible enviar).

## 3. Agenda de Demos Compartida (`hexalux.mx`)

Una única agenda centralizada evita traslapes entre los 4 productos del ecosistema (**Omnia Clinical**, **LexOficial**, **MozzarellaCloud**, **Hexalux360**) y prepara la integración futura con **CRM Hexalux360**.

- **Endpoints públicos** (con CORS para `*.hexalux.mx`):
  - `GET https://hexalux.mx/api/demo-agenda/slots?date=YYYY-MM-DD`
    - Devuelve disponibilidad por hora **sin exponer datos personales** de otras reservas:
      `{ "date": "2027-01-05", "slots": [{ "hora": "09:00", "disponible": true }, ...] }`
  - `POST https://hexalux.mx/api/demo-agenda`
    - Payload: `{ producto, plan, nombre, telefono, correo, fecha, hora, notas }`
    - `producto` ∈ `['omnia_clinical', 'lexoficial', 'mozzarellacloud', 'hexalux360']`
    - Índice único en PostgreSQL para `(fecha, hora)` cuando `estado IN ('pendiente', 'confirmada')`. Responde `409 Conflict` si el horario ya fue ocupado.
- **Panel Admin (`https://hexalux.mx/admin/agenda.html`)**:
  - Lista filtrable por fecha, producto y estado (`pendiente`, `confirmada`, `completada`, `cancelada`).

## 4. Modelo de Contratación Recomendado (SaaS Clínico / B2B)

- **Recomendación**: **Alta guiada híbrida** (autoservicio controlado para prueba de 60 días + notificación automática a `contrataciones@hexalux.mx`).
  - Reduce fricción comercial (el cliente prueba el mismo día).
  - Mantiene trazabilidad legal (aceptación explícita de Términos y Privacidad con fecha/hora e IP).
  - Evita spam y permite que el equipo de Hexalux acompañe la activación, CFDI 4.0 y facturación antes de pasar a producción pagada.

## 5. Política de Deshabilitación y Borrado Permanente (90 días)

- **Exclusivo de `super_admin`**.
- Cuando un tenant/cliente cancela o no contrata tras su periodo de prueba:
  1. Se **inhabilita** (`is_active = false`, `estado = 'suspendido'`, `deshabilitado_en = now()`, `purgar_despues_de = now() + 90 días`).
  2. Durante esos 90 días sus datos se conservan en modo inactivo y pueden reactivarse si regulariza su plan.
  3. Cumplidos los **90 días** (`purgar_despues_de <= now()`), solo el **`super_admin`** puede ejecutar la **eliminación permanente** de la cuenta y sus datos desde el panel administrativo, con confirmación explícita por nombre y registro en bitácora de auditoría.
