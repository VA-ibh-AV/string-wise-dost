#!/usr/bin/env bash
# Adds (or updates) a cron entry that runs deploy/backup.sh every day at
# 03:30 server time. Output goes to data/backups/backup.log. Safe to run
# again: it replaces its own entry and leaves other cron entries alone.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$ROOT/data/backups"
line="30 3 * * * $ROOT/deploy/backup.sh >> $ROOT/data/backups/backup.log 2>&1 # dost-backup"

{ crontab -l 2>/dev/null | grep -v '# dost-backup$' || true; echo "$line"; } | crontab -
echo "Installed:"
crontab -l | grep '# dost-backup$'
