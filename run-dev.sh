#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_PID=""

cleanup() {
  if [[ -n "${BACKEND_PID}" ]]; then
    kill "${BACKEND_PID}" 2>/dev/null || true
  fi
}

trap cleanup EXIT INT TERM

echo "Starting backend on http://localhost:8080 ..."
pushd "${ROOT_DIR}/backend" >/dev/null
go run ./cmd/server &
BACKEND_PID=$!
popd >/dev/null

sleep 1

echo "Starting frontend on http://localhost:5173 ..."
pushd "${ROOT_DIR}/frontend" >/dev/null
npm run dev
popd >/dev/null
