#!/usr/bin/env sh
# 一键起后端 + 前端。Ctrl+C 同时退出两者。
#
# 端口约定:
#   - 后端固定 8090(可用 SERVER_PORT 覆盖);
#   - 前端默认 3000;若外部注入了 PORT(portless 会注入),前端就用它,
#     这样 portless 的 https://<name>.localhost 才能正确转发到 Vite。
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

BACKEND_PORT=${SERVER_PORT:-8090}
FRONTEND_PORT=${PORT:-3000}
SERVER_PID=""

if command -v lsof >/dev/null 2>&1 && lsof -nP -iTCP:"$BACKEND_PORT" -sTCP:LISTEN >/dev/null 2>&1; then
	echo "后端已在 $BACKEND_PORT 监听,跳过启动"
else
	# 显式覆盖 PORT:portless 注入的 PORT 是给前端的,不能让 Go 抢走。
	PORT="$BACKEND_PORT" go run ./server &
	SERVER_PID=$!
fi

cleanup() {
	if [ -n "$SERVER_PID" ]; then
		kill "$SERVER_PID" 2>/dev/null || true
	fi
}
trap cleanup EXIT INT TERM

SERVER_PORT="$BACKEND_PORT" pnpm exec dotenv -e .env.local -- vite dev --port "$FRONTEND_PORT" --host
