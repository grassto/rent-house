# ========== 前端构建 ==========
FROM node:22-alpine AS web-builder

WORKDIR /app/web

COPY web/package.json web/package-lock.json ./
RUN npm ci --include=dev

COPY web/ ./
RUN npm run build

# ========== 后端构建（go-sqlite3 需要 CGO） ==========
FROM golang:1.22-bookworm AS server-builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc libc6-dev libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app/server

COPY server/go.mod server/go.sum ./
RUN go mod download

COPY server/ ./
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /app/rent-house .

# ========== 运行镜像 ==========
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates libsqlite3-0 wget \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=server-builder /app/rent-house .
COPY --from=web-builder /app/web/dist ./web/dist

ENV GIN_MODE=release \
    SERVER_ADDR=:8080 \
    DB_PATH=/data/rent-house.db

EXPOSE 8080

VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health || exit 1

CMD ["./rent-house"]
