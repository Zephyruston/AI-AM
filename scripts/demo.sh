#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT_DIR"

DB_PATH=${AIAM_DEMO_DB_PATH:-"$ROOT_DIR/data/demo-aiam.db"}
ADDR=${AIAM_DEMO_ADDR:-127.0.0.1:8081}
CREDENTIALS_FILE=${AIAM_DEMO_CREDENTIALS:-"$ROOT_DIR/data/demo-credentials.txt"}

mkdir -p "$(dirname "$DB_PATH")" "$(dirname "$CREDENTIALS_FILE")"

if [[ ! -d web/node_modules ]]; then
  (cd web && npm ci)
fi

make build

if [[ ! -f "$CREDENTIALS_FILE" ]]; then
  if [[ -z "${AIAM_DEMO_PASSWORD:-}" ]]; then
    umask 077
    password=$(openssl rand -base64 24)
    cat >"$CREDENTIALS_FILE" <<EOF
AI-AM demo credentials
URL: http://$ADDR
Administrator: admin
Employees: demo_chen, demo_lin, demo_wang, demo_zhou
Password: $password
EOF
    chmod 600 "$CREDENTIALS_FILE"
  fi
fi

seed_password=${AIAM_DEMO_PASSWORD:-}
if [[ -f "$CREDENTIALS_FILE" ]]; then
  seed_password=$(sed -n 's/^Password: //p' "$CREDENTIALS_FILE")
fi

AIAM_DB_PATH="$DB_PATH" AIAM_DEMO_PASSWORD="$seed_password" ./bin/aiam seed-demo --reset
AIAM_DB_PATH="$DB_PATH" ./bin/aiam verify-audit

echo
echo "AI-AM demo is ready."
echo "URL: http://$ADDR"
echo "Database: $DB_PATH"
if [[ -f "$CREDENTIALS_FILE" ]]; then
  echo "Credentials: $CREDENTIALS_FILE (mode 600; password is not printed)"
else
  echo "Using AIAM_DEMO_PASSWORD."
fi
echo "Press Ctrl-C to stop."
echo

exec env AIAM_DB_PATH="$DB_PATH" AIAM_ADDR="$ADDR" AIAM_SECURE_COOKIE=false ./bin/aiam serve
