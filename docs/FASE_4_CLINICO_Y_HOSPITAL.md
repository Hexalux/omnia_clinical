# Fase 4 — Expediente Clínico Inmutable, Laboratorio y Hospital

## Resumen
Implementa el núcleo clínico respetando cumplimiento NOM-004 / protección de PHI: cifrado de CURP en reposo (nunca expuesto en JSON/Inertia), firma SHA-256 e inmutabilidad estricta de notas clínicas firmadas con enmiendas versionadas, órdenes de laboratorio e ingresos hospitalarios.

## Componentes implementados
- **Migración**: `database/migrations/2026_12_04_000005_create_phase4_clinical_hospital_tables.go` (`patients`, `clinical_notes`, `lab_orders`, `hospital_admissions`).
- **Modelos**: `models/clinical.go` (`Patient` con `CURPEncrypted json:"-"`, `ClinicalNote`, `LabOrder`, `HospitalAdmission`).
- **Handlers**: `handlers/clinical/clinical.go` bajo `/expediente/*`, protegidos por `RequireTenant`, `RequireLicense{"expediente"}` y `RequirePermission{"expediente.read"}`:
  - `PATCH /expediente/notas/{note}` devuelve **`409 Conflict`** si la nota ya fue firmada.
  - `POST /expediente/notas/{note}/firmar` calcula `signature_hash` (SHA-256) y sella `signed_at`.
  - `POST /expediente/notas/{note}/enmienda` crea versión `v+1` con `amendment_of_id` preservando íntegro el original firmado.
- **Frontend**: `resources/js/pages/Clinical/Index.tsx`.

## Verificación
- `npm.cmd run types:check` & `npm.cmd run build`
- `go vet ./...` & `go test -v -count=1 ./...` (`TestPhase4ClinicalImmutabilityEncryptionLabAndHospital`)
