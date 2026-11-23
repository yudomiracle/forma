# ---------- сборка ----------
# Если в go.mod указана более новая версия Go, чем в этом образе,
# Go сам скачает нужный компилятор. Версию можно зафиксировать, например golang:1.26-alpine.
FROM golang:1-alpine AS build

WORKDIR /src

# сначала зависимости: этот слой кэшируется, пока go.mod и go.sum не меняются
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/forma .

# ---------- запуск ----------
FROM alpine:3.20

# ca-certificates нужны для HTTPS-запросов к Telegram
RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 app \
    && mkdir -p /app/uploads \
    && chown app:app /app/uploads

WORKDIR /app
COPY --from=build /out/forma /app/forma

# не запускаем программу от root
USER app

ENV UPLOADS_DIR=/app/uploads
EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=5 \
    CMD wget -qO- "http://127.0.0.1:${PORT:-8080}/api/categories" >/dev/null || exit 1

CMD ["/app/forma"]
