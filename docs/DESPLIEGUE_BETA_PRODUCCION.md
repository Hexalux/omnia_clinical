# Guía de Despliegue Beta / Producción (GitHub Actions + systemd)

## 1. Secretos requeridos en GitHub Actions (`Settings → Secrets → Actions`)
| Secreto | Ejemplo | Uso |
|---|---|---|
| `DEPLOY_HOST` | `203.0.113.10` | IP o dominio del VPS Linux |
| `DEPLOY_USER` | `omnia` | Usuario SSH con permisos de `sudo systemctl restart omnia-clinical` |
| `DEPLOY_SSH_KEY` | `-----BEGIN OPENSSH PRIVATE KEY-----...` | Llave privada SSH de despliegue |
| `DEPLOY_PORT` | `22` | Puerto SSH (opcional, por defecto `22`) |
| `DEPLOY_APP_DIR` | `/opt/omnia-clinical` | Directorio destino en el servidor |

## 2. Preparación única en el servidor Linux
```bash
sudo useradd --system --create-home --home-dir /opt/omnia-clinical omnia
sudo mkdir -p /opt/omnia-clinical/storage /opt/omnia-clinical/public /opt/omnia-clinical/catalogos
sudo cp .env.production.example /opt/omnia-clinical/.env
# Editar /opt/omnia-clinical/.env con tus credenciales reales de PostgreSQL, Redis y HexaFact
sudo cp deploy/omnia-clinical.service /etc/systemd/system/
sudo cp deploy/omnia-clinical-scheduler.service /etc/systemd/system/
sudo cp deploy/omnia-clinical-scheduler.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now omnia-clinical omnia-clinical-scheduler.timer
```

## 3. Flujo de actualización incremental (cero tiempo muerto + rollback automático)
1. Cada `git tag v1.0.0-beta.1 && git push --tags` (o ejecución manual desde GitHub Actions → **Deploy Beta / Production**) compila en Ubuntu:
   - Frontend: `npm ci && npm run types:check && npm run build`
   - Backend Go estático: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o omnia-clinical .`
2. Copia `public/` y `omnia-clinical.new` al servidor (sin necesidad de Go ni Node en producción).
3. Hace respaldo `omnia-clinical.prev`, reemplazo atómico `mv omnia-clinical.new omnia-clinical`, reinicia `systemd` y valida `GET http://127.0.0.1:8000/api/readyz` (verificando conexión a PostgreSQL + rol `omnia_app`). Si falla, revierte automáticamente a `omnia-clinical.prev`.
