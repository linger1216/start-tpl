#!/usr/bin/env sh
# 一键起后端(8090)+ 前端(3000)。Ctrl+C 同时退出两者。
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

go run ./server &
SERVER_PID=$!
cleanup() {
	kill "$SERVER_PID" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

pnpm exec dotenv -e .env.local -- vite dev --port 3000 --host
