#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

info()  { printf "${BLUE}[INFO]${NC} %s\n" "$*"; }
ok()    { printf "${GREEN}[OK]${NC} %s\n" "$*"; }
warn()  { printf "${YELLOW}[WARN]${NC} %s\n" "$*"; }
err()   { printf "${RED}[ERROR]${NC} %s\n" "$*"; }

# Parse args
FORCE_CACHE=false
SKIP_BUILD=false
for arg in "$@"; do
    case "$arg" in
        --no-cache)   FORCE_CACHE=true ;;
        --skip-build) SKIP_BUILD=true ;;
        --help|-h)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --no-cache    Build without Docker cache (fresh compile)"
            echo "  --skip-build  Skip build, only restart services"
            echo "  --help        Show this help"
            exit 0
            ;;
    esac
done

# ── Environment checks ──────────────────────────────────────
check_env() {
    info "Checking environment..."

    if ! command -v docker &>/dev/null; then
        err "Docker is not installed. Install: https://docs.docker.com/get-docker/"
        exit 1
    fi
    ok "Docker $(docker --version | awk '{print $3}' | tr -d ',')"

    if docker compose version &>/dev/null; then
        COMPOSE_CMD="docker compose"
    elif command -v docker-compose &>/dev/null; then
        COMPOSE_CMD="docker-compose"
    else
        err "Docker Compose is not installed."
        exit 1
    fi
    ok "Compose: $($COMPOSE_CMD version 2>/dev/null | head -1)"

    echo ""
}

# ── .env setup ───────────────────────────────────────────────
setup_env() {
    if [ ! -f .env ]; then
        info ".env not found, creating from .env.example..."
        cp .env.example .env
        warn "Please edit .env and fill in required values:"
        echo ""
        echo "  Required:"
        echo "    - JWT_SECRET          (random secret for auth tokens)"
        echo "    - OPENAI_API_KEY      (your LLM API key)"
        echo ""
        echo "  Optional:"
        echo "    - SMTP_*              (for email verification codes)"
        echo "    - STRIPE_*            (for payment integration)"
        echo "    - GOOGLE_CLIENT_ID    (for Google login)"
        echo ""
        echo "  Edit now: vim .env"
        echo ""
        read -rp "Press Enter to continue after editing .env (or Ctrl+C to abort)..."
    else
        ok ".env exists"
    fi

    # Check required vars
    source .env 2>/dev/null || true
    if [ "${JWT_SECRET:-}" = "change-this-to-a-random-secret" ] || [ -z "${JWT_SECRET:-}" ]; then
        warn "JWT_SECRET is using default value. Consider changing it for security."
    fi
    if [ -z "${OPENAI_API_KEY:-}" ] || [ "${OPENAI_API_KEY:-}" = "sk-xxx" ]; then
        warn "OPENAI_API_KEY is not set. AI features will not work without a valid key."
    fi
    echo ""
}

# ── Build ────────────────────────────────────────────────────
build_images() {
    if [ "$SKIP_BUILD" = true ]; then
        warn "Skipping build (--skip-build)"
        return
    fi

    local build_args=""
    if [ "$FORCE_CACHE" = true ]; then
        info "Building Docker images (no cache)..."
        build_args="--no-cache"
    else
        info "Building Docker images..."
    fi

    # Build each service separately for better error visibility
    for svc in server-go ai-service web; do
        printf "  Building %s... " "$svc"
        build_out=$($COMPOSE_CMD build $build_args "$svc" 2>&1) && ok "done" || {
            err "failed to build $svc"
            echo "$build_out" | tail -20
            exit 1
        }
    done

    ok "All images built"
    echo ""
}

# ── Start services ───────────────────────────────────────────
start_services() {
    info "Starting services..."
    # --force-recreate ensures containers are recreated with new images
    # --remove-orphans cleans up containers from removed services
    $COMPOSE_CMD up -d --force-recreate --remove-orphans
    ok "Services started"
    echo ""
}

# ── Health check ─────────────────────────────────────────────
wait_for_services() {
    info "Waiting for services to be ready..."

    local max_wait=120
    local elapsed=0

    # Wait for PostgreSQL
    printf "  PostgreSQL: "
    while [ $elapsed -lt $max_wait ]; do
        if $COMPOSE_CMD exec -T postgres pg_isready -U "${DATABASE_USER:-xinchao}" &>/dev/null; then
            ok "ready"
            break
        fi
        sleep 2
        elapsed=$((elapsed + 2))
        printf "."
    done
    if [ $elapsed -ge $max_wait ]; then
        err "PostgreSQL not ready after ${max_wait}s"
    fi

    # Wait for Redis
    elapsed=0
    printf "  Redis:      "
    while [ $elapsed -lt $max_wait ]; do
        if $COMPOSE_CMD exec -T redis redis-cli ping &>/dev/null; then
            ok "ready"
            break
        fi
        sleep 2
        elapsed=$((elapsed + 2))
        printf "."
    done
    if [ $elapsed -ge $max_wait ]; then
        err "Redis not ready after ${max_wait}s"
    fi

    # Wait for Go backend
    elapsed=0
    printf "  Go API:     "
    while [ $elapsed -lt $max_wait ]; do
        if curl -sf http://localhost:8080/ &>/dev/null; then
            ok "ready"
            break
        fi
        sleep 2
        elapsed=$((elapsed + 2))
        printf "."
    done
    if [ $elapsed -ge $max_wait ]; then
        warn "Go API not responding (may still be starting)"
    fi

    # Wait for AI service
    elapsed=0
    printf "  AI Service: "
    while [ $elapsed -lt $max_wait ]; do
        if curl -sf http://localhost:8000/health &>/dev/null; then
            ok "ready"
            break
        fi
        sleep 2
        elapsed=$((elapsed + 2))
        printf "."
    done
    if [ $elapsed -ge $max_wait ]; then
        warn "AI Service not responding (may still be starting)"
    fi

    # Wait for Frontend
    elapsed=0
    printf "  Frontend:   "
    while [ $elapsed -lt 60 ]; do
        if curl -sf http://localhost:80 &>/dev/null; then
            ok "ready"
            break
        fi
        sleep 2
        elapsed=$((elapsed + 2))
        printf "."
    done
    if [ $elapsed -ge 60 ]; then
        warn "Frontend not responding"
    fi

    echo ""
}

# ── Print summary ────────────────────────────────────────────
print_summary() {
    echo ""
    printf "${GREEN}══════════════════════════════════════════════════${NC}
"
    printf "${GREEN}  XinChao deployed successfully!${NC}
"
    printf "${GREEN}══════════════════════════════════════════════════${NC}
"
    echo ""
    echo "  Frontend:    http://localhost"
    echo "  Go API:      http://localhost:8080"
    echo "  AI Service:  http://localhost:8000"
    echo "  PostgreSQL:  localhost:5432"
    echo "  Redis:       localhost:6379"
    echo ""
    echo "  Useful commands:"
    echo "    $COMPOSE_CMD logs -f          # Follow all logs"
    echo "    $COMPOSE_CMD logs -f server-go # Follow Go API logs"
    echo "    $COMPOSE_CMD ps               # Show running services"
    echo "    $COMPOSE_CMD down             # Stop all services"
    echo "    bash scripts/health-check.sh  # Check service health"
    echo "    bash scripts/backup.sh        # Backup database"
    echo ""
}

# ── Main ─────────────────────────────────────────────────────
main() {
    echo ""
    printf "${BLUE}╔══════════════════════════════════════════════════╗${NC}
"
    printf "${BLUE}║        XinChao — Deployment Script              ║${NC}
"
    printf "${BLUE}╚══════════════════════════════════════════════════╝${NC}
"
    echo ""

    check_env
    setup_env
    build_images
    start_services
    wait_for_services
    print_summary
}

main "$@"
