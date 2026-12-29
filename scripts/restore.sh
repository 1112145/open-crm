#!/bin/sh
# Restore into an unused Compose project. Never overwrite a populated database.
set -eu
test -s "$1"
docker compose up -d --wait db
test -z "$(docker compose ps --status running -q app)" || { echo "Use a fresh project with no running application." >&2; exit 1; }
count=$(docker compose exec -T db psql -XAtU crm -d crm -c "select count(*) from pg_tables where schemaname='public'")
test "$count" = 0 || { echo "Restore requires an empty database." >&2; exit 1; }
docker compose exec -T db pg_restore --single-transaction --exit-on-error --no-owner -U crm -d crm < "$1"
docker compose exec -T db psql -XU crm -d crm -v ON_ERROR_STOP=1 -c 'delete from tokens; select kind,count(*) from records group by kind;'
docker compose up -d --no-build --wait
