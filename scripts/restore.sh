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

BACKUP_FILE="${1:-}"

if [ -z "$BACKUP_FILE" ]; then
    echo "Usage: bash scripts/restore.sh <backup_file.sql>"
    echo ""
    echo "Available backups:"
    ls -lh backups/xinchao_*.sql 2>/dev/null || echo "  No backups found"
    exit 1
fi

if [ ! -f "$BACKUP_FILE" ]; then
    err "Backup file not found: $BACKUP_FILE"
    exit 1
fi

source .env 2>/dev/null || true

DB_USER="${DATABASE_USER:-xinchao}"
DB_NAME="${DATABASE_DBNAME:-xinchao}"

echo ""
warn "This will REPLACE the current database with the backup."
warn "Backup file: $BACKUP_FILE"
echo ""
read -rp "Are you sure? (yes/no): " confirm
if [ "$confirm" != "yes" ]; then
    info "Restore cancelled."
    exit 0
fi

info "Restoring database..."

if cat "$BACKUP_FILE" | docker compose exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" -q 2>/dev/null; then
    ok "Database restored successfully from: $BACKUP_FILE"
else
    err "Restore failed. Check the backup file format."
    exit 1
fi
