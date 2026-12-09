#!/usr/bin/env bash
###############################################################################
# Omnia Clinical (Go) — Production Deployment Script (prebuilt GHCR image)
#
# Flujo (idéntico a Mozzarella Cloud):
# 1. Valida .env y variables críticas de producción.
# 2. Descarga la imagen precompilada desde GHCR (sin compilar en el VPS).
# 3. Levanta PostgreSQL 17, Redis y Gotenberg.
# 4. Toma respaldo lógico previo a migraciones (pg_dump -Fc).
# 5. Ejecuta `./omnia-clinical migrate` (y `db:seed` si se pide `--run-seed`).
# 6. Recrea app, queue, scheduler y db_backup sin borrar el volumen DB.
# 7. Verifica healthcheck HTTP en `/api/healthz` y reporta `/api/readyz`.
###############################################################################

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

DOCKER_COMPOSE_FILE="docker-compose.prod.yml"
ENV_FILE=".env"
CLEAN_VOLUMES="false"
RUN_SEED="false"

log_info()    { echo -e "${BLUE}[INFO]${NC} $1"; }
log_success() { echo -e "${GREEN}[OK]${NC} $1"; }
log_warning() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error()   { echo -e "${RED}[ERROR]${NC} $1" >&2; }

for arg in "$@"; do
    case "$arg" in
        --clean-volumes) CLEAN_VOLUMES="true" ;;
        --run-seed)      RUN_SEED="true" ;;
        --skip-ssl|--skip-git-pull) ;;
        *)
            log_warning "Bandera ignorada: $arg"
            ;;
    esac
done

if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    COMPOSE="docker compose -f ${DOCKER_COMPOSE_FILE}"
elif command -v docker-compose >/dev/null 2>&1; then
    COMPOSE="docker-compose -f ${DOCKER_COMPOSE_FILE}"
else
    log_error "Docker Compose no está instalado en este servidor."
    exit 1
fi

if [ ! -f "$DOCKER_COMPOSE_FILE" ]; then
    log_error "No se encontró ${DOCKER_COMPOSE_FILE} en $(pwd)."
    exit 1
fi

if [ ! -f "$ENV_FILE" ]; then
    log_error "No se encontró ${ENV_FILE} en $(pwd). Créalo con chmod 600 antes de desplegar."
    exit 1
fi

set -a
# shellcheck disable=SC1090
source "$ENV_FILE"
set +a

if [ -z "${APP_KEY:-}" ]; then
    log_error "Variable obligatoria vacía o ausente en ${ENV_FILE}: APP_KEY"
    exit 1
fi

PG_DB="${POSTGRES_DB:-${DB_DATABASE:-omnia_medical}}"
PG_USER="${POSTGRES_USER:-${DB_MIGRATION_USERNAME:-omnia}}"
PG_PASS="${POSTGRES_PASSWORD:-${DB_MIGRATION_PASSWORD:-}}"

if [ -z "$PG_PASS" ]; then
    log_error "Define POSTGRES_PASSWORD o DB_MIGRATION_PASSWORD en ${ENV_FILE}."
    exit 1
fi

APP_HTTP_PORT="${APP_HTTP_PORT:-8400}"
mkdir -p backups

if [ "$CLEAN_VOLUMES" = "true" ]; then
    log_warning "CLEAN_VOLUMES=true: eliminando contenedores y volúmenes de Docker (BORRA la base de datos)..."
    $COMPOSE down -v --remove-orphans
fi

log_info "Descargando imagen precompilada (APP_IMAGE=${APP_IMAGE:-default})..."
$COMPOSE pull

log_info "Iniciando PostgreSQL, Redis y Gotenberg..."
$COMPOSE up -d postgres redis gotenberg

log_info "Esperando a que PostgreSQL esté listo..."
for i in $(seq 1 30); do
    if $COMPOSE exec -T postgres pg_isready -U "$PG_USER" -d "$PG_DB" >/dev/null 2>&1; then
        log_success "PostgreSQL listo."
        break
    fi
    if [ "$i" -eq 30 ]; then
        log_error "PostgreSQL no respondió a tiempo."
        exit 1
    fi
    sleep 2
done

# Respaldo previo a migraciones si ya existen tablas
TABLE_COUNT=$($COMPOSE exec -T postgres psql -U "$PG_USER" -d "$PG_DB" -tAc \
    "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public';" | tr -d '[:space:]')
if [ "${TABLE_COUNT:-0}" -gt 0 ]; then
    BACKUP_FILE="backups/pre-deploy-$(date +%Y%m%d-%H%M%S).dump"
    log_info "Generando respaldo previo a migraciones en ${BACKUP_FILE}..."
    $COMPOSE exec -T postgres pg_dump -U "$PG_USER" -d "$PG_DB" -Fc > "$BACKUP_FILE"
    log_success "Respaldo guardado (${BACKUP_FILE})."
fi

log_info "Ejecutando migraciones..."
$COMPOSE run --rm --no-deps app migrate --force

if [ "$RUN_SEED" = "true" ]; then
    log_info "Ejecutando seeders..."
    $COMPOSE run --rm --no-deps app db:seed --force
fi

log_info "Desplegando servicios app, queue, scheduler y db_backup..."
$COMPOSE up -d --remove-orphans app queue scheduler db_backup

log_info "Verificando healthcheck HTTP en http://127.0.0.1:${APP_HTTP_PORT}/api/healthz ..."
for i in $(seq 1 30); do
    if curl -fsS "http://127.0.0.1:${APP_HTTP_PORT}/api/healthz" >/dev/null 2>&1; then
        log_success "Omnia Clinical respondiendo HTTP 200 en /api/healthz."
        break
    fi
    if [ "$i" -eq 30 ]; then
        log_error "Healthcheck /api/healthz falló tras 60s. Revisando logs de app:"
        $COMPOSE logs --tail=80 app
        exit 1
    fi
    sleep 2
done

if curl -fsS "http://127.0.0.1:${APP_HTTP_PORT}/api/readyz" >/dev/null 2>&1; then
    log_success "Readiness /api/readyz OK."
else
    log_warning "/api/readyz devolvió estado no listo; revisa la configuración de BD/RLS en .env."
fi

log_info "Limpiando imágenes Docker huérfanas..."
docker image prune -f >/dev/null 2>&1 || true

$COMPOSE ps
log_success "Despliegue completado exitosamente."
