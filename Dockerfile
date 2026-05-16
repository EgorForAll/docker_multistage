# syntax=docker/dockerfile:1
FROM golang:1.26.2-alpine AS builder

# Создаём непривилегированного пользователя для runtime (no root)
RUN echo "appuser:x:65532:65532::/:/sbin/nologin" > /tmp/passwd

WORKDIR /build

# === Оптимизация слоёв кэша: сначала зависимости ===
COPY app/go.mod app/go.sum ./
RUN go mod download

# === Копируем исходники ===
COPY app/ .

# === BuildKit Secret: имитация токена доступа ===
RUN --mount=type=secret,id=token \
    TOKEN=$(cat /run/secrets/token) && \
    [ -n "$TOKEN" ] || { echo "ERROR: token secret is required"; exit 1; } && \
    echo "Build token: $TOKEN" && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/server ./cmd

# ===========================
# Runtime stage: scratch, no shell, no package manager
# ===========================
FROM scratch

# Пользователь и CA-сертификаты
COPY --from=builder --chown=65532:65532 /tmp/passwd /etc/passwd
COPY --from=builder --chown=65532:65532 /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Бинарник
COPY --from=builder --chown=65532:65532 /bin/server /server

# Ни один файл не принадлежит root
USER 65532:65532

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/server", "healthcheck"]

ENTRYPOINT ["/server"]
