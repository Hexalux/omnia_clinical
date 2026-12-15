# Omnia Clinical — Release & Operations Runbook (`v1.0.0-rc.1`)

## 1. Estrategia de Versionado (SemVer)
- **Beta**: `v1.0.0-beta.N` (iteraciones internas y remediación de auditoría).
- **Release Candidate**: `v1.0.0-rc.N` (congelamiento de funcionalidades, pruebas completas de regresión y validación en staging/producción controlada).
- **Producción estable**: `v1.0.0`.
- El binario Go inyecta `version.Version`, `version.Commit` y `version.BuildDate` vía `-ldflags` (visible en `GET /api/version`, `GET /api/healthz` y `./omnia-clinical omnia:version`).

## 2. Variables de Entorno Obligatorias en Producción
Verificar `.env` antes de arrancar:
- `APP_ENV=production`
- `APP_KEY` y `KEY_VERSION=v1` (rotación AES-256-GCM en `security/envelope.go`).
- `DATABASE_URL` (conexión principal) y `LEGACY_OMNIA_RLS_DATABASE_URL` usando el rol **`omnia_app`** (`NOSUPERUSER NOBYPASSRLS`).
- `PAC_MODE=hexafact` o `PAC_MODE=formas_digitales` (**obligatorio en producción**; `simulation` está bloqueado con `ErrSimulationNotAllowedInProd`).
- `MAIL_MAILER=resend` (o `ses`), `MAIL_FROM_ADDRESS`, `RESEND_API_KEY`.
- `WHATSAPP_PHONE_NUMBER_ID` y `WHATSAPP_ACCESS_TOKEN` (solo si mensajería WhatsApp está habilitada).
- `GOTENBERG_URL=http://gotenberg:3000`.

## 3. Verificación Pre-Release (CI / Local)
```bash
go fmt ./...
go vet ./...
go test -count=1 -timeout=360s ./tests/feature
npm run types:check
npm run build
```

## 4. Despliegue sin Tiempo Muerto (Zero-Downtime)
### Opción A: GitHub Actions + `systemd` (binario estático)
1. Crear y subir tag: `git tag -a v1.0.0-rc.1 -m "Release Candidate 1" && git push origin v1.0.0-rc.1`.
2. `.github/workflows/deploy.yml` compila assets Vite + binario Go estático con `-ldflags`, realiza swap atómico, ejecuta `./omnia-clinical migrate`, reinicia `omnia-clinical.service` y verifica `GET /api/readyz`.
3. Si `/api/readyz` no responde `200 OK` (incluyendo verificación del rol `omnia_app` RLS), el workflow ejecuta rollback automático al binario anterior.

### Opción B: Contenedores Docker (`Dockerfile` + `docker-compose.yml`)
```bash
APP_VERSION=1.0.0-rc.1 docker compose build
APP_VERSION=1.0.0-rc.1 docker compose up -d
docker compose exec app ./omnia-clinical migrate
curl -fsS http://127.0.0.1:8080/api/readyz
```

## 5. Respaldo y Restauración (PostgreSQL 17 + Archivos Clínicos)
### Backup manual verificado
```bash
pg_dump -Fc --no-owner --no-acl "$DATABASE_URL" -f "backup_$(date -u +%Y%m%dT%H%M%SZ).dump"
tar -czf "clinical_storage_$(date -u +%Y%m%dT%H%M%SZ).tar.gz" -C storage clinical
sha256sum backup_*.dump clinical_storage_*.tar.gz
```
El scheduler ejecuta `omnia:backup` diariamente y `omnia:backup-status` cada hora. En despliegues Docker, `storage/clinical` debe montarse en el volumen persistente `omnia_clinical_storage` y respaldarse de forma coordinada con PostgreSQL para preservar adjuntos clínicos y firmas autógrafas.

### Restauración
```bash
pg_restore --clean --if-exists --no-owner --no-acl -d "$DATABASE_URL" backup_YYYYMMDDTHHMMSSZ.dump
tar -xzf clinical_storage_YYYYMMDDTHHMMSSZ.tar.gz -C storage
```
Después de restaurar, confirmar que el rol `omnia_app` conserva `NOSUPERUSER NOBYPASSRLS`, que `storage/clinical` contiene los archivos referenciados en `public.clinical_attachments` y `salud.consentimientos`, y que `/api/readyz` reporta `status: ready`.

## 6. Rollback de Emergencia
1. Restaurar el binario anterior (`mv /srv/omnia-clinical/omnia-clinical.prev /srv/omnia-clinical/omnia-clinical`) o la imagen Docker del tag previo.
2. Reiniciar el servicio (`systemctl restart omnia-clinical`).
3. Verificar `GET /api/version` y `GET /api/readyz`.
