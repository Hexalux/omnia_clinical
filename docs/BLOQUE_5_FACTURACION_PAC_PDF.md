# Bloque 5 — Facturación CFDI 4.0 con HexaFact/PAC, Complementos SAT y PDFs Clínicos

## Alcance implementado
1. **Conexión directa a tablas reales de facturación en `omnia_medical`**:
   - `public.facturacion_comprobantes` (`GET /api/v1/facturacion/comprobantes`)
   - `public.facturacion_csd` (`GET /api/v1/facturacion/csd`) — proyecta únicamente metadatos públicos del certificado; **nunca** expone `llave_privada_pem` ni `password_cifrado`.
2. **Adaptador PAC real HexaFact + Modo Simulación (`billing/hexafact.go`)**:
   - Controlado por variables de entorno: `PAC_MODE=simulation|hexafact`, `HEXAFACT_BASE_URL`, `HEXAFACT_API_TOKEN`.
   - Timbrado (`POST /api/v1/facturacion/timbrar`) con `Idempotency-Key` y validación estructural de complementos SAT:
     - `pagos` (REP 2.0)
     - `carta_porte` (Carta Porte 3.1)
     - `retenciones` (Retenciones 2.0)
     - `global` (Factura Global)
   - Cancelación SAT (`POST /api/v1/facturacion/cancelar`) validando motivos oficiales `01`, `02`, `03`, `04` y `folio_sustitucion` obligatorio en motivo `01`.
3. **Motor de impresión y PDFs clínicos (`clinicalpdf/renderer.go`)**:
   - Endpoint `POST /api/v1/impresion/pdf/clinico` para recetas, resúmenes clínicos, órdenes de laboratorio y notas de evolución.
   - Renderizado `html/template` con escape automático contra XSS + puente HTTP nativo a **Gotenberg** (`GOTENBERG_URL`) que produce `application/pdf`, con respaldo determinista a HTML imprimible cuando Gotenberg no está activo.

## Archivos clave
- `billing/hexafact.go`
- `legacy/billing.go`
- `clinicalpdf/renderer.go`
- `handlers/api/billingops/billingops.go`
- `tests/feature/block5_billing_pdf_test.go`
