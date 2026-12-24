# 多阶段构建：Vite 前端产物嵌入 Go 二进制，运行镜像只有单个 Go 进程。
#   docker build -t start-tpl:local .
#   docker run --rm -p 3000:3000 --env-file .env.local start-tpl:local

FROM node:22-bookworm-slim AS web
ENV PNPM_HOME=/pnpm XDG_DATA_HOME=/pnpm/.data PATH=$PNPM_HOME:$PATH COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml vite.config.ts tsconfig.json tsr.config.json ./
COPY web ./web
RUN pnpm install --frozen-lockfile && rm -rf /pnpm/store
RUN pnpm file-viewer:assets && pnpm exec vite build

FROM golang:1.26-bookworm AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY server ./server
COPY --from=web /app/web/dist ./server/internal/webui/assets
RUN CGO_ENABLED=0 go build -o /out/server ./server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=server /out/server /app/server
RUN chown -R app:app /app
USER app
ENV SERVER_PORT=3000
EXPOSE 3000
HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=5 \
	CMD wget -q -O /dev/null http://127.0.0.1:3000/healthz || exit 1
CMD ["/app/server"]
