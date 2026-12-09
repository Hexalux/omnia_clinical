#!/usr/bin/env bash
# Omnia Clinical — Instalación inicial única en el VPS (Infraestructura Híbrida)
# Uso: sudo bash /var/www/html/omnia_clinical/deploy/setup-vps.sh

set -euo pipefail

APP_DIR="/var/www/html/omnia_clinical"

if [ "$(id -u)" -ne 0 ]; then
    echo "[ERROR] Ejecuta este script como root (sudo)." >&2
    exit 1
fi

echo "[INFO] 1/5 Creando usuario de sistema 'omnia' y directorios..."
if ! id -u omnia >/dev/null 2>&1; then
    useradd --system --home-dir "$APP_DIR" --shell /usr/sbin/nologin omnia
fi
mkdir -p "$APP_DIR/storage" "$APP_DIR/backups" "$APP_DIR/public" "$APP_DIR/resources/views"

if [ ! -f "$APP_DIR/.env" ]; then
    echo "[ERROR] Crea primero $APP_DIR/.env (con chmod 600) antes de ejecutar setup-vps.sh." >&2
    exit 1
fi
chmod 600 "$APP_DIR/.env"
chown omnia:omnia "$APP_DIR/.env"

echo "[INFO] 2/5 Normalizando scripts SQL/initdb..."
chmod +x "$APP_DIR"/deploy/initdb/*.sh 2>/dev/null || true
sed -i 's/\r$//' "$APP_DIR"/deploy/initdb/*.sh 2>/dev/null || true

echo "[INFO] 3/5 Levantando infraestructura Docker (PostgreSQL 17, Redis 7, Gotenberg 8)..."
cd "$APP_DIR"
docker compose -f docker-compose.infra.yml --env-file .env up -d

echo "[INFO] Esperando a que PostgreSQL 17 esté listo..."
for i in $(seq 1 30); do
    if [ "$(docker inspect --format='{{.State.Health.Status}}' omnia_clinical_postgres 2>/dev/null || echo starting)" = "healthy" ]; then
        echo "[OK] PostgreSQL 17 listo (healthy)."
        break
    fi
    sleep 2
done

echo "[INFO] 4/5 Instalando servicios systemd de Omnia Clinical..."
cp "$APP_DIR/deploy/omnia-clinical.service" /etc/systemd/system/omnia-clinical.service
cp "$APP_DIR/deploy/omnia-clinical-queue.service" /etc/systemd/system/omnia-clinical-queue.service
cp "$APP_DIR/deploy/omnia-clinical-scheduler.service" /etc/systemd/system/omnia-clinical-scheduler.service
systemctl daemon-reload
systemctl enable omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service

echo "[INFO] 5/5 Ajustando permisos de $APP_DIR..."
chown -R omnia:omnia "$APP_DIR/storage" "$APP_DIR/backups"

if [ -x "$APP_DIR/omnia-clinical" ]; then
    chown omnia:omnia "$APP_DIR/omnia-clinical"
    sudo -u omnia "$APP_DIR/omnia-clinical" migrate --force
    systemctl restart omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service
    echo "[OK] Servicios iniciados. Verifica: curl -fsS http://127.0.0.1:8400/api/healthz"
else
    echo "[OK] Infraestructura y systemd listos. Lanza el workflow 'Deploy Hybrid Production' en GitHub Actions para subir el binario."
fi
