#!/usr/bin/env bash
# Omnia Clinical — Instalación inicial única en el VPS (Infraestructura Híbrida)
# Uso: sudo bash /var/www/html/omnia_clinical/deploy/setup-vps.sh

set -euo pipefail

APP_DIR="/var/www/html/omnia_clinical"
DEPLOY_USER="${DEPLOY_USER:-omnia_deploy}"

if [ "$(id -u)" -ne 0 ]; then
    echo "[ERROR] Ejecuta este script como root (sudo)." >&2
    exit 1
fi

echo "[INFO] 1/6 Verificando usuario '${DEPLOY_USER}', grupo docker y directorios..."
if ! id -u "$DEPLOY_USER" >/dev/null 2>&1; then
    useradd --create-home --shell /bin/bash "$DEPLOY_USER"
fi

if getent group docker >/dev/null 2>&1; then
    usermod -aG docker "$DEPLOY_USER" || true
fi

mkdir -p "$APP_DIR/storage" "$APP_DIR/backups" "$APP_DIR/public" "$APP_DIR/resources/views"

if [ ! -f "$APP_DIR/.env" ]; then
    echo "[ERROR] Crea primero $APP_DIR/.env antes de ejecutar setup-vps.sh." >&2
    exit 1
fi
chown "$DEPLOY_USER:$DEPLOY_USER" "$APP_DIR/.env"
chmod 600 "$APP_DIR/.env"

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

echo "[INFO] 3b/6 Instalando Node.js 22 LTS para el servidor SSR de Inertia (páginas públicas)..."
NODE_MAJOR=22
if ! command -v node >/dev/null 2>&1 || [ "$(node -p 'process.versions.node.split(".")[0]' 2>/dev/null || echo 0)" != "$NODE_MAJOR" ]; then
    if ! command -v apt-get >/dev/null 2>&1; then
        echo "[ERROR] Este script instala Node.js con apt (Debian/Ubuntu). Instala Node.js ${NODE_MAJOR} LTS manualmente en /usr/bin/node." >&2
        exit 1
    fi
    apt-get update -y
    apt-get install -y ca-certificates curl gnupg
    install -d -m 0755 /etc/apt/keyrings
    curl -fsSL https://deb.nodesource.com/gpgkey/nodesource-repo.gpg.key | gpg --dearmor --yes -o /etc/apt/keyrings/nodesource.gpg
    echo "deb [signed-by=/etc/apt/keyrings/nodesource.gpg] https://deb.nodesource.com/node_${NODE_MAJOR}.x nodistro main" > /etc/apt/sources.list.d/nodesource.list
    apt-get update -y
    apt-get install -y nodejs
fi
echo "[OK] Node.js $(node -v) en $(command -v node)"

echo "[INFO] 4/6 Instalando servicios systemd de Omnia Clinical (User=${DEPLOY_USER})..."
cp "$APP_DIR/deploy/omnia-clinical.service" /etc/systemd/system/omnia-clinical.service
cp "$APP_DIR/deploy/omnia-clinical-queue.service" /etc/systemd/system/omnia-clinical-queue.service
cp "$APP_DIR/deploy/omnia-clinical-scheduler.service" /etc/systemd/system/omnia-clinical-scheduler.service
cp "$APP_DIR/deploy/omnia-clinical-ssr.service" /etc/systemd/system/omnia-clinical-ssr.service
systemctl daemon-reload
systemctl enable omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service omnia-clinical-ssr.service

echo "[INFO] 5/6 Configurando permisos de despliegue y sudoers mínimo para CI/CD..."
chown -R "$DEPLOY_USER:$DEPLOY_USER" "$APP_DIR"
chmod 600 "$APP_DIR/.env"

if [ "$DEPLOY_USER" != "root" ]; then
    cat > /etc/sudoers.d/omnia-clinical-deploy <<EOF
${DEPLOY_USER} ALL=(root) NOPASSWD: /usr/bin/systemctl restart omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service, /bin/systemctl restart omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service, /usr/bin/journalctl -u omnia-clinical.service *, /bin/journalctl -u omnia-clinical.service *
${DEPLOY_USER} ALL=(root) NOPASSWD: /usr/bin/systemctl restart omnia-clinical-ssr.service, /bin/systemctl restart omnia-clinical-ssr.service, /usr/bin/journalctl -u omnia-clinical-ssr.service *, /bin/journalctl -u omnia-clinical-ssr.service *
EOF
    chmod 440 /etc/sudoers.d/omnia-clinical-deploy
    visudo -cf /etc/sudoers.d/omnia-clinical-deploy
fi

echo "[INFO] 6/6 Ejecutando migraciones e iniciando servicios..."
if [ -x "$APP_DIR/omnia-clinical" ]; then
    chmod 750 "$APP_DIR/omnia-clinical"
    sudo -u "$DEPLOY_USER" "$APP_DIR/omnia-clinical" migrate --force
    if [ -f "$APP_DIR/bootstrap/ssr/app.js" ]; then
        systemctl restart omnia-clinical-ssr.service
    else
        echo "[WARN] Falta $APP_DIR/bootstrap/ssr/app.js: el SSR arrancará en el próximo deploy; mientras tanto las páginas se renderizan en el navegador."
    fi
    systemctl restart omnia-clinical.service omnia-clinical-queue.service omnia-clinical-scheduler.service
    sleep 2
    echo "[INFO] Verificando healthcheck..."
    APP_HOST="$(grep -E '^APP_URL=' "$APP_DIR/.env" | head -n1 | cut -d= -f2- | tr -d '"' | tr -d "'" | tr -d '\r' | sed -E 's|^https?://||; s|/.*$||; s|:.*$||')"
    CURL_HOST_HEADER=()
    if [ -n "$APP_HOST" ]; then
        CURL_HOST_HEADER=(-H "Host: ${APP_HOST}")
    fi
    curl -fsS "${CURL_HOST_HEADER[@]}" http://127.0.0.1:8400/api/healthz
    echo ""
    curl -fsS "${CURL_HOST_HEADER[@]}" http://127.0.0.1:8400/api/readyz || echo "[WARN] /api/readyz reportó advertencia; revisa .env y RLS."
    echo ""
    echo "[OK] Omnia Clinical instalado y corriendo en http://127.0.0.1:8400"
else
    echo "[OK] Infraestructura y systemd listos. Lanza el workflow 'Deploy Hybrid Production' en GitHub Actions para subir el binario."
fi
