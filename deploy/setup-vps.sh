#!/usr/bin/env bash
# Omnia Clinical — Instalación inicial única en el VPS (Infraestructura Híbrida)
# Uso: sudo bash /var/www/html/omnia_clinical/deploy/setup-vps.sh

set -euo pipefail

APP_DIR="/var/www/html/omnia_clinical"
if [ -z "${DEPLOY_USER:-}" ]; then
    if id -u omnia_deploy >/dev/null 2>&1; then
        DEPLOY_USER="omnia_deploy"
    else
        DEPLOY_USER="${SUDO_USER:-root}"
    fi
fi

if [ "$(id -u)" -ne 0 ]; then
    echo "[ERROR] Ejecuta este script como root (sudo)." >&2
    exit 1
fi

echo "[INFO] 1/6 Creando usuario de sistema 'omnia', grupos y directorios..."
if ! id -u omnia >/dev/null 2>&1; then
    useradd --system --home-dir "$APP_DIR" --shell /usr/sbin/nologin omnia
fi

if [ "$DEPLOY_USER" != "root" ] && id -u "$DEPLOY_USER" >/dev/null 2>&1; then
    usermod -aG omnia "$DEPLOY_USER" || true
    if getent group docker >/dev/null 2>&1; then
        usermod -aG docker "$DEPLOY_USER" || true
    fi
fi

mkdir -p "$APP_DIR/storage" "$APP_DIR/backups" "$APP_DIR/public" "$APP_DIR/resources/views"

if [ ! -f "$APP_DIR/.env" ]; then
    echo "[ERROR] Crea primero $APP_DIR/.env antes de ejecutar setup-vps.sh." >&2
    exit 1
fi
chown "$DEPLOY_USER:omnia" "$APP_DIR/.env"
chmod 640 "$APP_DIR/.env"

echo "[INFO] 2/6 Normalizando scripts SQL/initdb..."
chmod +x "$APP_DIR"/deploy/initdb/*.sh 2>/dev/null || true
sed -i 's/\r$//' "$APP_DIR"/deploy/initdb/*.sh 2>/dev/null || true

echo "[INFO] 3/6 Levantando infraestructura Docker (PostgreSQL 17, Redis 7, Gotenberg 8)..."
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

echo "[INFO] 4/6 Instalando servicios systemd de Omnia Clinical..."
cp "$APP_DIR/deploy/omnia-clinical.service" /etc/systemd/system/omnia-clinical.service
cp "$APP_DIR/deploy/omnia-clinical-queue.service" /etc/systemd/system/omnia-clinical-queue.service
cp "$APP_DIR/deploy/omnia-clinical-scheduler.service" /etc/systemd/system/omnia-clinical-scheduler.service
systemctl daemon-reload
systemctl enable omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service

echo "[INFO] 5/6 Configurando permisos de despliegue y sudoers mínimo para CI/CD..."
chown "$DEPLOY_USER:omnia" "$APP_DIR"
chmod 2775 "$APP_DIR"
chown -R "$DEPLOY_USER:omnia" "$APP_DIR/public" "$APP_DIR/resources" "$APP_DIR/deploy" "$APP_DIR/docker-compose.infra.yml"
chown -R omnia:omnia "$APP_DIR/storage" "$APP_DIR/backups"
chmod -R 775 "$APP_DIR/storage" "$APP_DIR/backups"

if [ "$DEPLOY_USER" != "root" ]; then
    cat > /etc/sudoers.d/omnia-clinical-deploy <<EOF
${DEPLOY_USER} ALL=(root) NOPASSWD: /usr/bin/systemctl restart omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service, /bin/systemctl restart omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service, /usr/bin/journalctl -u omnia-clinical.service *, /bin/journalctl -u omnia-clinical.service *
EOF
    chmod 440 /etc/sudoers.d/omnia-clinical-deploy
    visudo -cf /etc/sudoers.d/omnia-clinical-deploy
fi

echo "[INFO] 6/6 Ejecutando migraciones e iniciando servicios..."
if [ -x "$APP_DIR/omnia-clinical" ]; then
    chown "$DEPLOY_USER:omnia" "$APP_DIR/omnia-clinical"
    chmod 750 "$APP_DIR/omnia-clinical"
    sudo -u omnia "$APP_DIR/omnia-clinical" migrate --force
    systemctl restart omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service
    sleep 2
    echo "[INFO] Verificando healthcheck..."
    curl -fsS http://127.0.0.1:8400/api/healthz
    echo ""
    curl -fsS http://127.0.0.1:8400/api/readyz || echo "[WARN] /api/readyz reportó advertencia; revisa .env y RLS."
    echo ""
    echo "[OK] Omnia Clinical instalado y corriendo en http://127.0.0.1:8400"
else
    echo "[OK] Infraestructura y systemd listos. Lanza el workflow 'Deploy Hybrid Production' en GitHub Actions para subir el binario."
fi
