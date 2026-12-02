#!/usr/bin/env sh
# 一键起后端(默认 8090)+ 前端(3000)。Ctrl+C 同时退出两者。
# 8090 已在监听时只起前端,避免端口冲突。
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

PORT=${PORT:-8090}
SERVER_PID=""

if command -v lsof >/dev/null 2>&1 && lsof -nP -iTCP:"$PORT" -sTCP:LISTEN >/dev/null 2>&1; then
	echo "后端已在 $PORT 监听,跳过启动"
else
	go run ./server &
	SERVER_PID=$!
fi

cleanup() {
	if [ -n "$SERVER_PID" ]; then
		kill "$SERVER_PID" 2>/dev/null || true
	fi
}
trap cleanup EXIT INT TERM

pnpm exec dotenv -e .env.local -- vite dev --port 3000 --host
