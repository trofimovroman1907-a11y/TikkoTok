#!/usr/bin/env bash
# Start the TikkoTok backend (port 8080) and the Vite client (port 5173) together.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"

if [ ! -x "$here/backend/bin/tikkotok-server" ]; then
  echo "backend binary missing — build it first:"
  echo "  cd backend && CGO_ENABLED=1 go build -tags sqlite_fts5 -o bin/tikkotok-server ./cmd/server"
  exit 1
fi

( cd "$here/backend" && DB_PATH=data/app.db PORT=8080 ./bin/tikkotok-server ) &
backend_pid=$!
trap 'kill $backend_pid 2>/dev/null || true' EXIT

cd "$here/frontend"
npm run dev
