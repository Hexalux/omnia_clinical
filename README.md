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
- [Fase 8 — Integración BD `omnia_medical`, NOM-024, Guías GIIS y Catálogos SAT/DGIS](docs/FASE_8_NOM024_DGIS_SAT.md)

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
