# Fase 6 — Facturación SAT CFDI 4.0 (XML, Cadena Original, CSD y Puente PAC)

## Resumen
Implementa el motor nativo en Go para **CFDI 4.0** (Anexo 20 SAT): perfil fiscal por clínica con llave privada CSD cifrada en reposo, generación de XML `Version="4.0"`, construcción determinista de Cadena Original (`||4.0|...||`), firmado digital RSA-SHA256 (PKCS#8 / PKCS#1) y timbrado con adaptador PAC (modo simulación listo para conectar con HexaFact o puente PAC en producción).

## Componentes implementados
- **Migración**: `database/migrations/2026_12_04_000007_create_phase6_cfdi_billing_tables.go` (`fiscal_profiles`, `cfdi_invoices`).
- **Modelos**: `models/billing.go` (`FiscalProfile` con `CSDKeyEncrypted json:"-"`, `CfdiInvoice`).
- **Motor CFDI 4.0**: `billing/cfdi40.go` (`BuildCadenaOriginal`, `BuildXML`, `SignRSA`, `StampSimulation`).
- **Handlers**: `handlers/billing/billing.go` bajo `/facturacion/*`, protegidos por `RequireTenant`, `RequireLicense{"facturacion"}` y `RequirePermission{"facturacion.create"}`.
- **Frontend**: `resources/js/pages/Billing/Index.tsx`.

## Verificación
- `npm.cmd run types:check` & `npm.cmd run build`
- `go vet ./...` & `go test -v -count=1 ./...` (`TestPhase6Cfdi40XmlSigningAndStamping`)
