# HW1 — HTTP Counter with Redis

Простое Go-приложение с HTTP API, которое инкрементирует счётчик в Redis. Упаковано в минимальный Docker-образ (~3.3 MB) с многоуровневой изоляцией.

## Архитектура

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Client    │────→│  app (HTTP) │────→│    Redis    │
│ 127.0.0.1   │     │  :8080      │     │  :6379      │
└─────────────┘     └─────────────┘     └─────────────┘
      ↑ frontend_net (bridge)
      ↓ backend_net  (internal, изолирована)
```

- **`/increment`** — инкрементирует ключ `counter` в Redis и возвращает новое значение
- **`/health`** — healthcheck endpoint

## Требования

- Go 1.26.2+ (для локальной разработки)
- Docker & Docker Compose
- Redis (поднимается автоматически через Compose)

---

## 🚀 Локальная разработка (без Docker)

```bash
# 1. Убедитесь, что Redis запущен локально (порт 6379 без пароля)
redis-server

# 2. Настройте переменные окружения
cd app
cp .env.example .env  # или заполните вручную

# 3. Запустите приложение
go run ./cmd

# 4. Проверьте API
curl http://localhost:8080/increment
curl http://localhost:8080/health
```

### Переменные окружения (`app/.env`)

| Переменная | Описание | Пример |
|---|---|---|
| `APP_NAME` | Имя приложения | `hw1` |
| `HTTP_PORT` | Порт HTTP-сервера | `8080` |
| `READ_TIMEOUT` | Таймаут чтения (сек) | `10` |
| `IDLE_TIMEOUT` | Таймаут простоя (сек) | `60` |
| `WRITE_TIMEOUT` | Таймаут записи (сек) | `10` |
| `REDIS_URL` | Хост Redis | `localhost` |
| `REDIS_PORT` | Порт Redis | `6379` |

---

## 🐳 Docker Compose (рекомендуется)

```bash
# Запуск
TOKEN=dummy-token docker compose up --build --detach

# Проверка статуса
docker compose ps

# Логи
docker logs -f hw1-app
docker logs -f hw1-redis

# Остановка
docker compose down
```

### Особенности сборки

| Характеристика | Значение |
|---|---|
| **Размер образа** | ~3.3 MB |
| **Базовый образ** | `scratch` (пустой, нет shell) |
| **Пользователь** | `65532:65532` (non-root) |
| **Multistage** | Да, build → runtime |
| **BuildKit Secret** | Токен передаётся безопасно на этап сборки |
| **Rootfs** | Только для чтения (`read_only: true`) |
| **Привилегии** | Все capability сброшены (`cap_drop: ALL`) |
| **Сети** | `backend_net` (internal) + `frontend_net` |
| **Ресурсы** | CPU ≤ 0.5, RAM ≤ 64 MB |
| **Healthcheck** | Встроенный, без curl/wget |

---

## 📡 HTTP API

### `GET /increment`

Инкрементирует счётчик в Redis и возвращает текущее значение.

```bash
curl -i http://127.0.0.1:8080/increment
```

**Ответ:**
```http
HTTP/1.1 200 OK

counter: 1
```

Повторные запросы увеличивают значение:
```bash
curl http://127.0.0.1:8080/increment  # counter: 2
curl http://127.0.0.1:8080/increment  # counter: 3
```

---

### `GET /health`

Проверка доступности сервиса.

```bash
curl -i http://127.0.0.1:8080/health
```

**Ответ:**
```http
HTTP/1.1 200 OK

ok
```

---

## 🔍 Полезные команды

```bash
# Проверить, что в контейнере нет shell
docker exec hw1-app sh
# → OCI runtime exec failed: executable file not found

# Ресурсы контейнеров в реальном времени
docker stats hw1-app hw1-redis

# Информация об образе
docker images | grep hw1-app

# Проверить изоляцию сети
docker inspect hw1-redis --format '{{json .NetworkSettings.Networks}}'
# Только backend_net (internal)
```

---

## 📁 Структура проекта

```
.
├── Dockerfile                 # Multistage сборка (scratch runtime)
├── docker-compose.yml         # Orchestration app + redis
├── .env                       # Переменные для Compose-интерполяции
├── README.md                  # Этот файл
├── .dockerignore
└── app/
    ├── .env                   # Env-переменные для приложения
    ├── go.mod / go.sum
    ├── cmd/main.go            # Точка входа + healthcheck-режим
    └── infra/
        ├── app/app.go         # HTTP сервер + graceful shutdown
        ├── cache/redis.go     # Redis клиент
        ├── config/config.go   # Загрузка конфигурации
        └── handlers/handlers.go # HTTP хендлеры
```
