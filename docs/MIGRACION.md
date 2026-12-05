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
| **Fase 8** | Integración directa con BD `omnia_medical` (esquemas reales), NOM-024, Guías GIIS, DGIS y Catálogos SAT | ✅ Completada | [FASE_8_NOM024_DGIS_SAT.md](FASE_8_NOM024_DGIS_SAT.md) |
