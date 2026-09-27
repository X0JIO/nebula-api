#!/usr/bin/env sh
set -eu

: "${POSTGRES_DB:?POSTGRES_DB is required}"
: "${POSTGRES_USER:?POSTGRES_USER is required}"
: "${BACKUP_DIR:=/var/backups/nebula}"
: "${BACKUP_RETENTION_DAYS:=14}"

umask 077
mkdir -p "$BACKUP_DIR"
timestamp="$(date -u +%Y%m%dT%H%M%SZ)"
target="$BACKUP_DIR/nebula-$timestamp.dump"

pg_dump --format=custom --no-owner --file="$target" "$POSTGRES_DB"
find "$BACKUP_DIR" -type f -name 'nebula-*.dump' -mtime "+$BACKUP_RETENTION_DAYS" -delete
printf '%s\n' "$target"
