#!/bin/sh
set -eu
umask 077
out=${1:-crm-$(date -u +%Y%m%dT%H%M%SZ).dump}
test ! -e "$out" || { echo "Output already exists" >&2; exit 1; }
tmp=$(mktemp "$out.XXXXXX")
trap 'rm -f "$tmp"' EXIT
docker compose exec -T db pg_dump --no-owner -Fc -U crm crm > "$tmp"
docker compose exec -T db pg_restore -l < "$tmp" >/dev/null
mv "$tmp" "$out"
echo "Wrote $out"
