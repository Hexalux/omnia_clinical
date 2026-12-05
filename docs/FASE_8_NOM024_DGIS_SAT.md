# Fase 8 — Integración Backend Directa con `omnia_medical` (NOM-024, Guías GIIS, DGIS y Catálogos SAT)

## Resumen
Conecta el backend en Go directamente a la base de datos PostgreSQL 17 existente de `omnia_medical` (sin duplicar las 184 tablas ni migrar datos) mediante la conexión nombrada `legacy_omnia` (`search_path = public, salud, catalogos, security`), y porta a Go nativo los motores de alto consumo de CPU/memoria de certificación **NOM-024-SSA3-2012**, **Guías GIIS**, **Exportación DGIS** y **Catálogos DGIS/SAT**.

## Conexión a PostgreSQL `omnia_medical`
Configurada en `bootstrap/app.go` mediante `LEGACY_OMNIA_DATABASE_URL`:
- `Init: []string{"set search_path to public, salud, catalogos, security"}`
- `MaxConnections: 20` (pool `pgx/v5`)

## Motores portados a Go (`certification/`)
- `certification/nom024.go`: Evalúa los **6 pilares NOM-024** (`catalogos_nacionales`, `establecimientos_clues`, `demografia_pacientes`, `evaluaciones_firmadas`, `seguridad_rls_auditoria` con consulta real a `pg_class.relrowsecurity`, `lotes_intercambio`) directamente sobre los esquemas `catalogos`, `public`, `salud` y `security`.
- `certification/giis.go`: Catálogo y validador de las **8 Guías GIIS oficiales** (`cex`, `urg`, `egr`, `bucal`, `detecciones`, `planif_fam`, `salud_mental`, `lesiones_nom046`) con validación CIE-10 oficial (`salud.cie10_catalog` + regex).
- `certification/exporter.go`: Exportador DGIS en memoria eficiente (`strings.Builder` + `encoding/json` + `encoding/xml` + `crypto/sha256`) en los 3 formatos oficiales: `txt_pipe`, `json` y `xml`.
- `certification/catalogs.go`: Buscador seguro (lista blanca) sobre las **12 tablas reales de `catalogos.*`** + `salud.cie10_catalog`, más buscador en memoria sub-microsegundo para catálogos base **SAT CFDI 4.0** (`regimenes_fiscales`, `usos_cfdi`, `formas_pago`, `metodos_pago`, `claves_unidad`).
- `certification/xlsx_reader.go` y `certification/importer.go`: Lector `.xlsx` en streaming puro en biblioteca estándar Go (`archive/zip` + `encoding/xml`, memoria O(1) por fila) e importador idempotente por lotes `ON CONFLICT DO UPDATE` hacia `omnia_medical`.
- `commands/import_dgis.go`: Comando `laravel dgis:importar-catalogos --path=... --only=... --chunk=500 --limit=0`.
- Auto-carga no bloqueante en el primer arranque (`services/services.go`): si `DGIS_AUTO_IMPORT=true` y `catalogos.entidades_federativas` está vacío, lanza la importación en una goroutine en segundo plano sin frenar el servidor HTTP.

## Endpoints API v1 (Backend Go)
- `GET /api/v1/certificacion/guias`
- `GET /api/v1/certificacion/nom024/evaluar`
- `POST /api/v1/certificacion/guias/{guia}/validar`
- `POST /api/v1/certificacion/dgis/exportar`
- `GET /api/v1/catalogos/dgis/{catalogo}?q=&limit=`
- `GET /api/v1/catalogos/sat/{catalogo}?q=`

## Verificación
- `go vet ./...`
- `go test -v -count=1 ./...` (`TestPhase8Nom024LegacySchemasGiisValidationDgisExportAndSatCatalogs`, ejecutado en vivo contra la conexión `legacy_omnia` de `omnia_medical`)
