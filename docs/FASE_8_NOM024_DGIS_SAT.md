# Fase 8 — Certificación NOM-024 / DGIS / GIIS al 100% y Catálogos SAT (Backend Go)

## Resumen
Paridad backend completa del módulo de certificación **NOM-024-SSA3-2012 / DGIS** en Go nativo conectado directamente a los esquemas reales de `omnia_medical` (`public, salud, catalogos, security`) sin duplicar tablas ni datos.

## Conexión a PostgreSQL `omnia_medical`
Configurada en `bootstrap/app.go` mediante `LEGACY_OMNIA_DATABASE_URL`:
- `Init: []string{"set search_path to public, salud, catalogos, security"}`
- `MaxConnections: 20` (pool `pgx/v5`)

## Servicios portados al 100% (`certification/`)
| Servicio PHP (`Omnia_Medical`) | Equivalente Go (`Omnia_Clinical`) | Capacidad |
|---|---|---|
| `Nom024ComplianceService` | `certification/nom024.go` | Evalúa los 6 pilares NOM-024 (incluye `pg_class.relrowsecurity`) y calcula puntaje 0–100 |
| `DgisSchemaValidator` | `certification/giis.go` | Valida las 8 Guías GIIS oficiales + CIE-10 (`salud.cie10_catalog`) + `catalogos.dgis_catalogos_generales` |
| `EspecialidadGuiaResolver` | `certification/specialty_guides.go` | Resuelve guías permitidas por especialidad (override por tenant > global) y sincroniza `salud.especialidad_guia_dgis` |
| `EvaluacionEspecializadaService` | `certification/evaluations.go` | Crea, valida, lista y firma (SHA-256 inmutable) evaluaciones en `salud.evaluaciones_especializadas` |
| `DgisExchangeExporter` | `certification/exporter.go` + `certification/batches.go` | Genera `txt_pipe`, `json` y `xml` con SHA-256, persiste lotes en `salud.dgis_lotes_exportacion` y marca descarga |
| `StreamingXlsxReader` + `ImportDgisCatalogsCommand` | `certification/xlsx_reader.go` + `certification/importer.go` + `commands/import_dgis.go` | Lector `.xlsx` streaming puro en biblioteca estándar Go (395,989 filas en `1m 03.9s`) + auto-carga no bloqueante al arranque |
| `DgisBaseCatalogsSeeder` | `certification/base_catalogs.go` | Siembra idempotente de `catalogos.dgis_catalogos_generales` (37 claves GIIS oficiales) |
| Catálogos DGIS y SAT | `certification/catalogs.go` | Búsqueda en las 12 tablas de `catalogos.*` + `salud.cie10_catalog` + catálogos SAT CFDI 4.0 en memoria |

> **Nota sobre `CODIGO_POSTAL_20261112.xls`:** ese archivo viene en formato binario legado Microsoft OLE2/BIFF8 (`.xls`, 45 MB). Para importarlo con el lector streaming, basta guardarlo/convertirlo una vez a `.xlsx` (ZIP XML).

## Endpoints API v1 de Certificación y Catálogos
- `GET  /api/v1/certificacion/guias`
- `GET  /api/v1/certificacion/guias/permitidas`
- `PUT  /api/v1/certificacion/especialidades/{especialidad}/guias`
- `GET  /api/v1/certificacion/nom024/evaluar`
- `POST /api/v1/certificacion/guias/{guia}/validar`
- `GET  /api/v1/certificacion/evaluaciones`
- `POST /api/v1/certificacion/evaluaciones`
- `POST /api/v1/certificacion/evaluaciones/{id}/firmar`
- `POST /api/v1/certificacion/dgis/exportar`
- `GET  /api/v1/certificacion/dgis/lotes`
- `GET  /api/v1/certificacion/dgis/lotes/{id}/descargar`
- `GET  /api/v1/catalogos/dgis/{catalogo}?q=&limit=`
- `GET  /api/v1/catalogos/sat/{catalogo}?q=`

## Comandos CLI
```powershell
laravel dgis:importar-catalogos                  # Todos los catálogos + generales
laravel dgis:importar-catalogos --only=generales # Solo catálogos generales GIIS
```
