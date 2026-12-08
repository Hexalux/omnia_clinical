# Omnia Clinical — Plan y Bitácora de Migración (Laravel PHP → Laravel Go)

Migración incremental (*Strangler Fig*) de `Omnia_Medical` (Laravel 12 PHP + Blade) hacia `Omnia_Clinical` (**Laravel Go `go.laravel.com v0.2.0` + React 19 + TypeScript + Inertia v3 + Tailwind CSS v4 + PostgreSQL 17 RLS**).

## Reglas arquitectónicas innegociables
- **Aislamiento multi-tenant RLS**: Toda petición autenticada de clínica corre dentro de una transacción PostgreSQL con `SET LOCAL app.current_tenant_id` y `SET LOCAL app.current_user_id`. Nunca usar fallbacks silenciosos (`tenant_id ?? 1`).
- **Seguridad en backend**: Licencias por módulo (`security.RequireLicense`) y permisos granulares (`security.RequirePermission`) se validan siempre en backend (web, API, jobs y comandos).
- **Inmutabilidad clínica y farmacéutica**: Notas clínicas firmadas y movimientos de farmacia son de solo anexado / versionados (nunca mutación destructiva).
- **Compatibilidad API `/api/v1`**: Se mantiene el contrato `/api/v1/*` para clientes ya desplegados en clínicas (Reloj Checador U.are.U / Android, PrintAgents, Webhooks).

## Estado de Fases

| Fase | Alcance | Estado | Documentación |
|---|---|---|---|
| **Fase 0** | Toolchain Go 1.27 + Laravel CLI + Spike PostgreSQL 17 RLS | ✅ Completada | [FASE_1_SEGURIDAD_Y_BASE.md](FASE_1_SEGURIDAD_Y_BASE.md) |
| **Fase 1** | Auth, TOTP (2FA), Middleware RLS, Licencias, Permisos y Shell React/Inertia | ✅ Completada | [FASE_1_SEGURIDAD_Y_BASE.md](FASE_1_SEGURIDAD_Y_BASE.md) |
| **Fase 2** | API v1 (Tokens Bearer, Reloj Checador, Webhooks MercadoPago/WhatsApp, PrintAgents) | ✅ Completada | [FASE_2_API_BORDE.md](FASE_2_API_BORDE.md) |
| **Fase 3** | Catálogos, Auditoría inmutable y Agenda/Citas | ✅ Completada | [FASE_3_OPERACION_Y_AGENDA.md](FASE_3_OPERACION_Y_AGENDA.md) |
| **Fase 4** | Expediente Clínico inmutable, Laboratorio y Hospital | ✅ Completada | [FASE_4_CLINICO_Y_HOSPITAL.md](FASE_4_CLINICO_Y_HOSPITAL.md) |
| **Fase 5** | Farmacia (libro inmutable), Inventario, POS y RRHH | ✅ Completada | [FASE_5_FARMACIA_POS_RRHH.md](FASE_5_FARMACIA_POS_RRHH.md) |
| **Fase 6** | Facturación SAT CFDI 4.0 (XML, cadena original, CSD, puente PAC) | ✅ Completada | [FASE_6_FACTURACION_CFDI.md](FASE_6_FACTURACION_CFDI.md) |
| **Fase 7** | Auditoría integral de seguridad, RLS, documentación final y corte | ✅ Completada | [FASE_7_AUDITORIA_Y_CORTE.md](FASE_7_AUDITORIA_Y_CORTE.md) |
| **Fase 8** | Integración directa con BD `omnia_medical` (esquemas reales), NOM-024 (100%), Guías GIIS, DGIS (554,495 filas incl. SEPOMEX `.xls`) y Catálogos SAT | ✅ Completada | [FASE_8_NOM024_DGIS_SAT.md](FASE_8_NOM024_DGIS_SAT.md) |
| **Bloque 2** | Expediente, Notas Clínicas/Enmiendas, Agenda, Hospital, Urgencias y Laboratorio (BD real `omnia_medical`) | ✅ Completado | [BLOQUE_2_CLINICO_BD_REAL.md](BLOQUE_2_CLINICO_BD_REAL.md) |
| **Bloque 3** | Farmacia/Inventario, POS (Turnos y Ventas), Compras y Almacén General (BD real `omnia_medical`) | ✅ Completado | [BLOQUE_3_FARMACIA_POS_COMPRAS_ALMACEN.md](BLOQUE_3_FARMACIA_POS_COMPRAS_ALMACEN.md) |
| **Bloque 4** | Honorarios Médicos, Comisiones Bancarias, Cotizador y Nómina/RRHH (sin exposición PII) | ✅ Completado | [BLOQUE_4_HONORARIOS_COTIZADOR_NOMINA.md](BLOQUE_4_HONORARIOS_COTIZADOR_NOMINA.md) |
| **Bloque 5** | Facturación CFDI 4.0 con adaptador HexaFact/PAC, Complementos SAT (Pagos/Carta Porte/Retenciones/Global) y PDFs clínicos (Gotenberg + HTML) | ✅ Completado | [BLOQUE_5_FACTURACION_PAC_PDF.md](BLOQUE_5_FACTURACION_PAC_PDF.md) |
| **Bloque 6** | Panel Super-Admin (`Admin/` con RBAC estricto) y Comandos Programados (`Console/` + Scheduler) | ✅ Completado | [BLOQUE_6_SUPERADMIN_Y_COMANDOS.md](BLOQUE_6_SUPERADMIN_Y_COMANDOS.md) |
| **Endurecimiento** | RLS estricto `omnia_app` (`WithTenantTx`), caché LRU catálogos, observabilidad (`/healthz`, `/readyz`, `/metrics`) y paridad 100% de Jobs + 11 comandos CLI | ✅ Completado | [ENDURECIMIENTO_Y_PLATAFORMA.md](ENDURECIMIENTO_Y_PLATAFORMA.md) |
| **Escrituras CRUD** | Flujos transaccionales reales (`POST`/`PATCH`) en Clínico, Agenda, Urgencias, Lab, Farmacia, POS (apertura/venta/corte), Cotizaciones, Honorarios y Super-Admin bajo RLS `omnia_app` | ✅ Completado | [ESCRITURAS_TRANSACCIONALES_BD_REAL.md](ESCRITURAS_TRANSACCIONALES_BD_REAL.md) |
| **Seguridad + OpenAPI** | Rotación de llaves `KEY_VERSION` (AES-256-GCM), redacción automática PII en logs, esquema `security.*` (`data_access_log`, `break_glass_accesses`, `registered_devices`), contrato OpenAPI 3.1 (`/api/openapi.yaml`) y tipos TypeScript (`resources/js/types/api.ts`) | ✅ Completado | [openapi.yaml](openapi.yaml) |
| **Frontend Inertia/React** | 12 páginas `Index.tsx` operativas + Landing SEO (`/`, `/sitemap.xml`) en React 19 + TypeScript + Inertia v3 + Tailwind v4 (cobertura base ~35% de flujos totales de PHP; ver `AUDITORIA_360.md`) | 🔶 Base operativa | [FRONTEND_INERTIA_REACT.md](FRONTEND_INERTIA_REACT.md) |
| **Bloque Beta (Release)** | Headers HTTP de seguridad (CSP/HSTS/NoStoreClinical), Rate Limiting (`429`) en Auth, RBAC lectura/escritura en Web y scopes+licencias en API v1 (C2/C3), bloqueo de mensajería falsa (C4), unificación BD sobre `omnia_medical` con paginación (C1), SemVer `version/`, CI/CD GitHub Actions y `systemd` | ✅ 4/4 Críticos (C1–C4) resueltos | [AUDITORIA_360.md](AUDITORIA_360.md) |
