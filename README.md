# Go High-Load Microservice

Микросервис на языке Go для управления пользователями (CRUD) с конкурентной обработкой событий, сбором метрик Prometheus, ограничением частоты запросов (Rate Limiting) и интеграцией с S3-совместимым хранилищем MinIO. Проект разработан в рамках домашнего задания №2 по дисциплине «Высоконагруженные системы».

## Структура проекта
```text
go-microservice/
├── main.go
├── handlers/
│   ├── user_handler.go
│   ├── user_handler_test.go
│   ├── integration_handler.go
│   └── integration_handler_test.go
├── services/
│   ├── user_service.go
│   ├── user_service_test.go
│   └── integration_service.go
├── models/
│   ├── user.go
│   └── user_test.go
├── utils/
│   ├── logger.go
│   ├── rate_limiter.go
│   ├── rate_limiter_test.go
│   ├── recovery.go
│   └── recovery_test.go
├── metrics/
│   ├── prometheus.go
│   └── prometheus_test.go
├── report/
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Функциональные возможности
- **RESTful CRUD API** (`gorilla/mux`):
  - `GET /api/users` (алиас `GET /users`) — получение списка всех пользователей
  - `GET /api/users/{id}` (алиас `GET /users/{id}`) — получение пользователя по ID
  - `POST /api/users` (алиас `POST /users`) — создание пользователя (валидация `name` и `email`, поддержка UTF-8 BOM, ограничение тела запроса 1 МБ)
  - `PUT /api/users/{id}` (алиас `PUT /users/{id}`) — обновление данных пользователя
  - `DELETE /api/users/{id}` (алиас `DELETE /users/{id}`) — удаление пользователя
- **Конкурентная обработка**: асинхронное аудит-логирование (`[AUDIT]`), отправка уведомлений (`[NOTIFY]`) и обработка ошибок (`[ERROR]`) через фоновые горутины-воркеры и неблокирующие буферизованные каналы; присвоение `ID` выполняется до отправки событий в лог (исключён `ID=0`).
- **Надёжность и Middleware**:
  - `RecoveryMiddleware` — перехват необработанных паник с асинхронным логированием и корректным JSON-ответом `500 Internal Server Error`.
  - `RateLimitMiddleware` (`golang.org/x/time/rate`) — шардированный Token Bucket ограничитель скорости запросов (по умолчанию `1000 req/s`, `burst = 5000`; настраивается через переменные окружения `RATE_LIMIT_RPS` и `RATE_LIMIT_BURST` для стресс-тестирования с одного узла).
  - `MetricsMiddleware` (`prometheus/client_golang`) — сбор метрик `http_requests_total`, `http_request_duration_seconds`, `http_errors_total` с нормализацией шаблонов маршрутов.
- **Интеграция с S3-совместимым хранилищем MinIO** (`minio-go/v7`):
  - `POST /api/integration/export` — экспорт JSON-снимка пользователей в бакет `users-backups` (совместимо с S3 API Yandex Object Storage, VK Cloud, Selectel, Cloud.ru)
  - `GET /api/integration/exports` — список сохранённых резервных копий в бакете
  - `GET /health` — проверка состояния микросервиса и доступности MinIO
- **Контейнеризация**: многоступенчатый (multi-stage) `Dockerfile` на базе Alpine и оркестрация `app` + `minio` через `docker-compose.yml`.

## Запуск через Docker Compose
```bash
docker compose up -d --build
```

## Запуск модульных тестов
```bash
go test -v ./...
```

## Нагрузочное тестирование (`wrk`)
```bash
docker run --rm --network host williamyeh/wrk -t12 -c500 -d60s http://localhost:8080/api/users
```

## Мониторинг метрик Prometheus
```bash
curl http://localhost:8080/metrics
```
