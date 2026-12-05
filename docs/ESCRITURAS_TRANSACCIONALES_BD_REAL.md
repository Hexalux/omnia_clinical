# Escrituras Transaccionales (CRUD Real sobre `omnia_medical` con RLS `omnia_app`)

Todas las mutaciones clínicas, de farmacia/POS y financieras corren dentro de `legacy.WithTenantTx` usando el rol restringido `omnia_app` (`NOSUPERUSER NOBYPASSRLS`) y `SET LOCAL app.current_tenant_id`.

## Endpoints de escritura implementados

| Dominio | Endpoint | Tabla real `omnia_medical` | Garantía clave |
|---|---|---|---|
| **Clínico** | `POST /api/v1/clinico/pacientes` | `salud.pacientes` | Cifrado `crypt.EncryptString` de CURP, nunca devuelto en claro |
| **Clínico** | `POST /api/v1/clinico/notas` | `salud.encuentros_clinicos` + `salud.notas_clinicas` | Auto-crea encuentro si se omite `encuentro_id` |
| **Clínico** | `POST /api/v1/clinico/notas/{note}/firmar` | `salud.notas_clinicas` | `FOR UPDATE`, sello SHA-256, `409 Conflict` si ya estaba firmada |
| **Clínico** | `POST /api/v1/clinico/notas/{note}/enmiendas` | `salud.enmiendas_clinicas` | Solo permite enmendar notas firmadas con hash SHA-256 |
| **Agenda** | `POST /api/v1/clinico/agenda/citas` | `salud.agenda_citas` | Validación RFC3339 y rango `termina_en > inicia_en` |
| **Urgencias** | `POST /api/v1/clinico/urgencias` | `public.urgencias_episodios` | Registro inmediato en estado `triage` |
| **Laboratorio** | `POST /api/v1/clinico/laboratorio/ordenes` | `salud.lab_ordenes` | Folio automático `LAB-YYYYMMDD-XXXX` |
| **Farmacia** | `POST /api/v1/abasto/medicamentos` | `salud.medicamentos` | Redondeo exacto a centavos |
| **POS** | `POST /api/v1/abasto/pos/turnos` | `salud.pos_turnos` | Apertura de turno con fondo inicial |
| **POS** | `POST /api/v1/abasto/pos/ventas` | `salud.pos_ventas` | UUID `idempotency_key` + `huella` SHA-256 |
| **POS** | `POST /api/v1/abasto/pos/turnos/{turno}/cerrar` | `salud.pos_turnos` | `FOR UPDATE`, cálculo automático de `efectivo_esperado` y `diferencia`, `409 Conflict` en doble cierre |
| **Finanzas** | `POST /api/v1/finanzas/cotizaciones` | `salud.cotizaciones` | Folio `COT-*` + `huella` SHA-256 |
| **Finanzas** | `POST /api/v1/finanzas/honorarios/liquidaciones` | `salud.liquidaciones_honorarios` | Cálculo exacto con comisión bancaria + IVA |
| **Super-Admin** | `POST /api/v1/admin/tenants` | `public.tenants` | Restringido estrictamente a `role=superadmin` |
| **Super-Admin** | `PATCH /api/v1/admin/tenants/{id}/estado` | `public.tenants` | Activación/suspensión con motivo auditado |

## Verificación
- Prueba E2E completa contra PostgreSQL 17 real (`omnia_medical`) con limpieza automática (`t.Cleanup`): [transactional_writes_legacy_test.go](file:///c:/Users/Choripapa/Documents/Proyectos/Omnia_Clinical/tests/feature/transactional_writes_legacy_test.go).
