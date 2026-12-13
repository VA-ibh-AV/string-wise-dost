#!/usr/bin/env bash
# Daily backup of the Dost database and drawings.
#
# Copies data/dost.db with SQLite's online backup API, so it is safe while
# the app is running and writing. The copy is checked with an integrity
# check, then compressed together with the drawings folder.
#
# Keeps the last 14 daily backups and the last 8 Sunday backups in
# data/backups/. Run it by hand, or from cron (see deploy/install-backup-cron.sh).
#
# Restore: stop the app (docker compose stop dost), unpack a backup with
#   tar -xzf data/backups/daily/dost-YYYY-MM-DD.tar.gz -C /tmp/restore
# copy /tmp/restore/dost.db to data/dost.db (and remove data/dost.db-wal and
# data/dost.db-shm), copy the drawings back, then docker compose start dost.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DATA="$ROOT/data"
OUT="$DATA/backups"
KEEP_DAILY=14
KEEP_WEEKLY=8

day="$(date +%F)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$OUT/daily" "$OUT/weekly"

python3 - "$DATA/dost.db" "$work/dost.db" <<'EOF'
import sqlite3, sys
src = sqlite3.connect(f"file:{sys.argv[1]}?mode=ro", uri=True)
dst = sqlite3.connect(sys.argv[2])
src.backup(dst)
ok = dst.execute("PRAGMA integrity_check").fetchone()[0]
dst.close()
src.close()
if ok != "ok":
    sys.exit(f"integrity check failed: {ok}")
EOF

mkdir -p "$work/drawings"
if [ -d "$DATA/drawings" ]; then
  cp -a "$DATA/drawings/." "$work/drawings/"
fi

file="$OUT/daily/dost-$day.tar.gz"
tar -czf "$file.tmp" -C "$work" dost.db drawings
mv "$file.tmp" "$file"

# Sundays also go to the weekly folder.
if [ "$(date +%u)" = 7 ]; then
  cp "$file" "$OUT/weekly/dost-$day.tar.gz"
fi

# Remove the oldest backups beyond the limits.
ls -1t "$OUT/daily"/dost-*.tar.gz 2>/dev/null | tail -n +$((KEEP_DAILY + 1)) | xargs -r rm --
ls -1t "$OUT/weekly"/dost-*.tar.gz 2>/dev/null | tail -n +$((KEEP_WEEKLY + 1)) | xargs -r rm --

echo "$(date '+%F %T') backup ok: $file ($(du -h "$file" | cut -f1))"
