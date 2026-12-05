# Fase 5 — Farmacia (Libro Inmutable), Inventario, POS y RRHH

## Resumen
Implementa el libro inmutable encadenado por SHA-256 para movimientos de farmacia (prohibiendo existencias negativas), ventas de Punto de Venta (POS) con aritmética exacta en centavos y registro de personal con RFC y NSS cifrados en reposo.

## Componentes implementados
- **Migración**: `database/migrations/2026_12_04_000006_create_phase5_pharmacy_pos_rrhh_tables.go` (`pharmacy_items`, `pharmacy_ledger`, `pos_sales`, `employees`).
- **Modelos**: `models/pharmacy_pos_rrhh.go` (`PharmacyItem`, `PharmacyLedger`, `POSSale`, `Employee` con `RFCEncrypted`/`NSSEncrypted json:"-"`).
- **Handlers**: `handlers/pharmacy/pharmacy.go` bajo `/farmacia/*`, protegidos por `RequireTenant`, `RequireLicense{"farmacia"}` y `RequirePermission{"farmacia.read"}`.
- **Frontend**: `resources/js/pages/Pharmacy/Index.tsx`.

## Verificación
- `npm.cmd run types:check` & `npm.cmd run build`
- `go vet ./...` & `go test -v -count=1 ./...` (`TestPhase5PharmacyImmutableLedgerPosAndRrhhEncryption`)
