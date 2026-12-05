# Bloque 2 — Expediente, Agenda, Hospital, Urgencias y Laboratorio (BD real `omnia_medical`)

Conecta directamente el backend Go (`legacy/clinical.go` + `handlers/api/clinicalops/clinicalops.go`) a las tablas reales de `omnia_medical`:
- `salud.pacientes` (sin exponer CURP), `salud.notas_clinicas`, `salud.enmiendas_clinicas` (enmiendas SHA-256 solo sobre notas firmadas)
- `salud.agenda_citas`, `salud.consultorios`
- `public.hospital_camas`, `public.hospital_admisiones`, `public.urgencias_episodios`
- `salud.lab_ordenes`, `salud.lab_resultados`

## Rutas API v1 (`/api/v1/clinico/*`)
- `GET /api/v1/clinico/pacientes`
- `GET /api/v1/clinico/notas`, `POST /api/v1/clinico/notas/{note}/enmiendas`
- `GET /api/v1/clinico/agenda/citas`, `GET /api/v1/clinico/agenda/consultorios`
- `GET /api/v1/clinico/hospital/camas`, `GET /api/v1/clinico/hospital/admisiones`, `GET /api/v1/clinico/urgencias`
- `GET /api/v1/clinico/laboratorio/ordenes`, `GET /api/v1/clinico/laboratorio/ordenes/{orden}/resultados`
