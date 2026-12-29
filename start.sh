#!/bin/sh
set -eu
cd "$(dirname "$0")"
umask 077
if [ ! -f .env ]; then
  port=${PORT:-8080}
  (set -C; printf 'DB_PASSWORD=%s\nSETUP_KEY=%s\nPORT=%s\nBASE_URL=%s\nMAIL_PORT=%s\n' \
    "$(openssl rand -hex 24)" "$(openssl rand -hex 18)" "$port" "${BASE_URL:-http://localhost:$port}" "${MAIL_PORT:-8026}" >.env)
fi
docker compose up -d --build --wait
echo "Open the URL below. Use the setup key only on first launch."
grep -E '^(BASE_URL|SETUP_KEY)=' .env || true
