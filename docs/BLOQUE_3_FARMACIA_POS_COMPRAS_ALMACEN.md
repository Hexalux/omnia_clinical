# Bloque 3 — Farmacia, Inventario, POS, Caja, Compras y Almacén General (BD real `omnia_medical`)

Conecta directamente el backend Go (`legacy/supply.go` + `handlers/api/supply/supply.go`) a las tablas reales de `omnia_medical`:
- `salud.medicamentos`, `salud.farmacia_almacenes`, `salud.farmacia_movimientos`
- `salud.pos_turnos`, `salud.pos_ventas`
- `salud.compras_proveedores`, `salud.compras_ordenes`
- `public.articulos_generales`

## Rutas API v1 (`/api/v1/abasto/*`)
- `GET /api/v1/abasto/medicamentos`, `GET /api/v1/abasto/almacenes`, `GET /api/v1/abasto/movimientos`
- `GET /api/v1/abasto/pos/turnos`, `GET /api/v1/abasto/pos/ventas`
- `GET /api/v1/abasto/compras/proveedores`, `GET /api/v1/abasto/compras/ordenes`
- `GET /api/v1/abasto/almacen-general/articulos`
