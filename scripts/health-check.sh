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

pass() { echo -e "  ${GREEN}✓${NC} $*"; }
fail() { echo -e "  ${RED}✗${NC} $*"; }
warn() { echo -e "  ${YELLOW}!${NC} $*"; }

ERRORS=0

echo ""
echo -e "${BLUE}╔══════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║        XinChao — Health Check                   ║${NC}"
echo -e "${BLUE}╚══════════════════════════════════════════════════╝${NC}"
echo ""

# ── Docker containers ────────────────────────────────────────
echo "Docker Containers:"
for svc in nginx web server-go ai-service postgres redis; do
    status=$(docker compose ps --format '{{.Status}}' "$svc" 2>/dev/null || echo "not found")
    if echo "$status" | grep -qi "up"; then
        pass "$svc: $status"
    else
        fail "$svc: $status"
        ERRORS=$((ERRORS + 1))
    fi
done
echo ""

# ── Port checks ──────────────────────────────────────────────
echo "Port Connectivity:"
for port_desc in "80:Nginx" "8080:Go API" "8000:AI Service" "5432:PostgreSQL" "6379:Redis"; do
    port="${port_desc%%:*}"
    desc="${port_desc##*:}"
    if nc -z localhost "$port" 2>/dev/null; then
        pass "localhost:$port ($desc)"
    else
        fail "localhost:$port ($desc) - not reachable"
        ERRORS=$((ERRORS + 1))
    fi
done
echo ""

# ── HTTP health checks ───────────────────────────────────────
echo "HTTP Health Checks:"
if curl -sf http://localhost:8000/health | grep -q "ok" 2>/dev/null; then
    pass "AI Service /health"
else
    fail "AI Service /health"
    ERRORS=$((ERRORS + 1))
fi

HTTP_CODE=$(curl -so /dev/null -w '%{http_code}' http://localhost:80 2>/dev/null || echo "000")
if [ "$HTTP_CODE" = "200" ]; then
    pass "Frontend (HTTP $HTTP_CODE)"
else
    fail "Frontend (HTTP $HTTP_CODE)"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# ── Database check ───────────────────────────────────────────
echo "Database:"
if docker compose exec -T postgres pg_isready -U "${DATABASE_USER:-xinchao}" &>/dev/null; then
    pass "PostgreSQL accepting connections"
else
    fail "PostgreSQL not ready"
    ERRORS=$((ERRORS + 1))
fi

# Count tables
TABLE_COUNT=$(docker compose exec -T postgres psql -U "${DATABASE_USER:-xinchao}" -d "${DATABASE_DBNAME:-xinchao}" -t -c "SELECT count(*) FROM information_schema.tables WHERE table_schema='public'" 2>/dev/null | tr -d ' ' || echo "0")
if [ "$TABLE_COUNT" -gt 0 ] 2>/dev/null; then
    pass "Database has $TABLE_COUNT tables"
else
    warn "Database has 0 tables (may need migration)"
fi
echo ""

# ── Disk usage ───────────────────────────────────────────────
echo "Docker Volumes:"
for vol in postgres-data redis-data; do
    SIZE=$(docker system df -v 2>/dev/null | grep "xinchao.*${vol}" | awk '{print $4}' || echo "unknown")
    if [ -n "$SIZE" ] && [ "$SIZE" != "unknown" ]; then
        pass "$vol: $SIZE"
    else
        pass "$vol: (in use)"
    fi
done
echo ""

# ── Summary ──────────────────────────────────────────────────
if [ $ERRORS -eq 0 ]; then
    echo -e "${GREEN}All checks passed!${NC}"
else
    echo -e "${RED}$ERRORS check(s) failed.${NC}"
    echo ""
    echo "Troubleshooting:"
    echo "  docker compose logs          # View all logs"
    echo "  docker compose ps            # Check container status"
    echo "  docker compose restart       # Restart all services"
fi
echo ""
