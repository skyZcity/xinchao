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

info()  { echo -e "${BLUE}[INFO]${NC} $*"; }
ok()    { echo -e "${GREEN}[OK]${NC} $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
err()   { echo -e "${RED}[ERROR]${NC} $*"; }

BACKUP_DIR="${PROJECT_DIR}/backups"
KEEP_DAYS="${1:-7}"
TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
BACKUP_FILE="${BACKUP_DIR}/xinchao_${TIMESTAMP}.sql"

source .env 2>/dev/null || true

DB_USER="${DATABASE_USER:-xinchao}"
DB_NAME="${DATABASE_DBNAME:-xinchao}"

mkdir -p "$BACKUP_DIR"

info "Backing up PostgreSQL database..."

if docker compose exec -T postgres pg_dump -U "$DB_USER" -d "$DB_NAME" --no-owner --no-acl > "$BACKUP_FILE" 2>/dev/null; then
    SIZE=$(du -h "$BACKUP_FILE" | cut -f1)
    ok "Backup saved: $BACKUP_FILE ($SIZE)"
else
    err "Backup failed. Is the database running?"
    exit 1
fi

# Cleanup old backups
if [ "$KEEP_DAYS" -gt 0 ] 2>/dev/null; then
    DELETED=$(find "$BACKUP_DIR" -name "xinchao_*.sql" -mtime +"$KEEP_DAYS" -delete -print | wc -l)
    if [ "$DELETED" -gt 0 ]; then
        info "Cleaned up $DELETED backup(s) older than $KEEP_DAYS days"
    fi
fi

echo ""
info "Backup list:"
ls -lh "$BACKUP_DIR"/xinchao_*.sql 2>/dev/null | tail -5
echo ""
info "To restore: bash scripts/restore.sh $BACKUP_FILE"
