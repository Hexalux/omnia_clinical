# Omnia Clinical

Plataforma clínica multi-tenant migrada de Laravel PHP (`Omnia_Medical`) a **Laravel Go (`go.laravel.com v0.2.0`) + React 19 + TypeScript + Inertia v3 + Tailwind CSS v4 + PostgreSQL 17 (RLS)**.

## Módulos y Documentación
Consulta el índice completo en [docs/MIGRACION.md](docs/MIGRACION.md):
- [Fase 0 y Fase 1 — Base, RLS, Auth, TOTP, Licencias, Permisos y Shell](docs/FASE_1_SEGURIDAD_Y_BASE.md)
- [Fase 2 — API v1 de Borde (Tokens, Reloj Checador, Webhooks, PrintAgents)](docs/FASE_2_API_BORDE.md)
- [Fase 3 — Sucursales, Catálogos, Auditoría y Agenda](docs/FASE_3_OPERACION_Y_AGENDA.md)
- [Fase 4 — Expediente Clínico Inmutable, Laboratorio y Hospital](docs/FASE_4_CLINICO_Y_HOSPITAL.md)
- [Fase 5 — Farmacia (Libro Inmutable), POS y RRHH](docs/FASE_5_FARMACIA_POS_RRHH.md)
- [Fase 6 — Facturación SAT CFDI 4.0](docs/FASE_6_FACTURACION_CFDI.md)
- [Fase 7 — Auditoría de Seguridad y Corte](docs/FASE_7_AUDITORIA_Y_CORTE.md)
- [Fase 8 — Integración BD `omnia_medical`, NOM-024 (100%), Guías GIIS y Catálogos SAT/DGIS/SEPOMEX](docs/FASE_8_NOM024_DGIS_SAT.md)
- [Bloque 2 — Expediente, Agenda, Hospital, Urgencias y Laboratorio en `omnia_medical`](docs/BLOQUE_2_CLINICO_BD_REAL.md)
- [Bloque 3 — Farmacia, Inventario, POS, Compras y Almacén General en `omnia_medical`](docs/BLOQUE_3_FARMACIA_POS_COMPRAS_ALMACEN.md)
- [Bloque 4 — Honorarios Médicos, Cotizador y Nómina/RRHH en `omnia_medical`](docs/BLOQUE_4_HONORARIOS_COTIZADOR_NOMINA.md)
- [Bloque 5 — Facturación CFDI 4.0 HexaFact/PAC, Complementos SAT y PDFs Clínicos](docs/BLOQUE_5_FACTURACION_PAC_PDF.md)
- [Bloque 6 — Panel Super-Admin y Comandos Programados](docs/BLOQUE_6_SUPERADMIN_Y_COMANDOS.md)

## Inicio rápido
```powershell
laravel migrate --seed
npm.cmd run dev
```
Usuario demo inicial: `admin@omnia.clinical` / `Omnia2026!`.

## Verificación
```powershell
npm.cmd run types:check
npm.cmd run build
go vet ./...
go test -v -count=1 ./...
```
