# Bloque 4 — Honorarios Médicos, Cotizador y Nómina/RRHH (BD real `omnia_medical`)

## Alcance implementado
Conexión nativa en Go contra las tablas reales de `omnia_medical` (`salud.*` y `public.*`), incluyendo motor determinista de cálculo de honorarios netos con redondeo exacto a centavos y política estricta de no exposición de PII laboral.

| Módulo | Tabla real en `omnia_medical` | Endpoint Go |
|---|---|---|
| Liquidaciones de honorarios | `salud.liquidaciones_honorarios` | `GET /api/v1/finanzas/honorarios/liquidaciones` |
| Comisiones bancarias | `salud.comisiones_bancarias` | `GET /api/v1/finanzas/honorarios/comisiones` |
| Motor cálculo honorarios netos | Motor puro Go (`CalcularHonorarioNeto`) | `POST /api/v1/finanzas/honorarios/calcular` |
| Cotizador clínico | `salud.cotizaciones` | `GET /api/v1/finanzas/cotizaciones` |
| Personal / Empleados RRHH | `public.rrhh_empleados` | `GET /api/v1/finanzas/rrhh/empleados` |
| Periodos de nómina | `public.nomina_periodos` | `GET /api/v1/finanzas/nomina/periodos` |
| Corridas de nómina | `public.nomina_corridas` | `GET /api/v1/finanzas/nomina/corridas` |

## Protección de PII laboral
`legacy.ListEmpleadosSafe` proyecta únicamente columnas operativas y **nunca** incluye `rfc`, `curp`, `nss` ni `pin_asistencia_hash` en las respuestas JSON. Esto queda verificado por prueba automatizada.

## Archivos clave
- `legacy/finance_hr.go`
- `handlers/api/financehr/financehr.go`
- `tests/feature/block4_finance_hr_legacy_test.go`
