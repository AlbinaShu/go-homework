# FinTrack — ДЗ № 12

Система аналитики личных трат.

## Что реализовано

- Разделение Gateway и Ledger на независимые микросервисы.
- Взаимодействие микросервисов через gRPC.
- Protobuf-контракт и генерация Go-кода.
- Преобразование ошибок gRPC в HTTP-статусы.
- Хранение транзакций и бюджетов в PostgreSQL.
- Миграции базы данных через Goose.
- Кеширование отчётов в Redis.
- Массовый импорт транзакций с использованием worker pool.
- Настройка приложения через переменные окружения.
- Graceful Shutdown для обоих микросервисов.
- Эндпоинты /ping и /ready.
- Docker Compose и Makefile.
- Unit-тесты и проверка с race detector.

## Архитектура

```text
HTTP Client
     |
     | HTTP :8080
     v
  Gateway
     |
     | gRPC :50051
     v
   Ledger
    /   \
   /     \
PostgreSQL Redis
```

Gateway принимает HTTP-запросы и передаёт их в Ledger
через gRPC.

Ledger содержит бизнес-логику, работает с PostgreSQL
и кеширует отчёты в Redis.

Gateway не зависит от Go-модуля Ledger.

## Структура проекта

```text
hw12/
├── gateway/
│   ├── internal/
│   │   ├── api/
│   │   └── client/
│   ├── ledger/v1/
│   ├── main.go
│   └── Dockerfile
├── ledger/
│   ├── cmd/ledger/
│   ├── internal/
│   │   ├── cache/
│   │   ├── domain/
│   │   ├── grpcserver/
│   │   ├── repository/
│   │   └── service/
│   ├── ledger/v1/
│   ├── migrations/
│   └── Dockerfile
├── proto/ledger/v1/ledger.proto
├── docker-compose.yml
├── Makefile
├── .env.example
├── go.work
└── README.md
```

## Требования

- Go 1.23+
- Docker и Docker Compose
- Make
- Goose
- Protoc и Go-плагины для повторной генерации gRPC-кода

Установка Goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.29.0
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Запуск

Из директории hw12:

```bash
cp .env.example .env
make compose-up
```

Команда запускает PostgreSQL, применяет миграции,
собирает образы и запускает все сервисы.

Проверка:

```bash
docker compose ps
curl -i http://localhost:8080/ping
curl -i http://localhost:8080/ready
```

Ожидаемые ответы:

- /ping — 200 OK, pong.
- /ready — 200 OK, {"status":"ready"}.

## Переменные окружения

| Переменная | Назначение |
|---|---|
| POSTGRES_USER | Пользователь PostgreSQL |
| POSTGRES_PASSWORD | Пароль PostgreSQL |
| POSTGRES_DB | Имя базы данных |
| POSTGRES_PORT | Внешний порт PostgreSQL |
| DATABASE_URL | Подключение для миграций |
| LEDGER_DATABASE_URL | Подключение Ledger к PostgreSQL |
| REDIS_ADDR | Адрес Redis |
| REDIS_DB | Номер базы Redis |
| LEDGER_PORT | Порт gRPC-сервера |
| LEDGER_ADDR | Адрес Ledger для Gateway |
| GATEWAY_PORT | HTTP-порт Gateway |
| REQUEST_TIMEOUT | Таймаут HTTP-запроса |

Файл .env создаётся локально и не добавляется в Git.

## Makefile

| Команда | Назначение |
|---|---|
| make build | Сборка приложений |
| make test | Запуск тестов с race detector |
| make migrate-up | Применение миграций |
| make migrate-down | Откат последней миграции |
| make compose-up | Миграции, сборка и запуск |
| make compose-down | Остановка контейнеров |
| make logs | Просмотр логов |
| make proto | Генерация gRPC-кода |

При обычной остановке контейнеров данные PostgreSQL
сохраняются в Docker volume.

Откат миграции может привести к удалению таблиц и данных.

## HTTP API

| Метод | Эндпоинт | Назначение |
|---|---|---|
| GET | /ping | Проверка Gateway |
| GET | /ready | Проверка доступности Ledger |
| POST | /api/budgets | Создание или обновление бюджета |
| GET | /api/budgets | Получение бюджетов |
| POST | /api/transactions | Добавление транзакции |
| GET | /api/transactions | Получение транзакций |
| POST | /api/transactions/bulk | Массовый импорт |
| GET | /api/reports/summary | Отчёт за период |

## gRPC API

Сервис ledger.v1.LedgerService предоставляет методы:

- AddTransaction
- ListTransactions
- SetBudget
- ListBudgets
- GetReportSummary
- BulkImport

Также зарегистрированы gRPC Health Service и Reflection.

## Обработка ошибок

| gRPC | HTTP |
|---|---|
| InvalidArgument | 400 Bad Request |
| FailedPrecondition | 409 Conflict |
| Aborted | 409 Conflict |
| DeadlineExceeded | 504 Gateway Timeout |
| Canceled | 504 Gateway Timeout |
| Internal | 500 Internal Server Error |
| Unavailable | 500 Internal Server Error |

Если запрос завершился по таймауту, Gateway возвращает 504.

## Примеры запросов

Примеры рассчитаны на пустую базу данных.

### Создание бюджета

```bash
curl -i -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"Food","limit":5000}'
```

### Получение бюджетов

```bash
curl -i http://localhost:8080/api/budgets
```

### Добавление транзакции

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":1000,"category":"Food","description":"Groceries","date":"2026-12-12"}'
```

### Превышение бюджета

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":6000,"category":"Food","description":"Restaurant","date":"2026-12-12"}'
```

Ответ: 409 Conflict.

```json
{"error":"budget exceeded"}
```

### Невалидная транзакция

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":-100,"category":"Food","date":"2026-12-12"}'
```

Ответ: 400 Bad Request.

### Массовый импорт

```bash
curl -i -X POST \
  'http://localhost:8080/api/transactions/bulk?workers=4' \
  -H "Content-Type: application/json" \
  -d '[
    {"amount":500,"category":"Food","description":"Lunch","date":"2026-12-12"},
    {"amount":1000,"category":"Food","description":"Dinner","date":"2026-12-12"},
    {"amount":6000,"category":"Food","description":"Expensive","date":"2026-12-12"},
    {"amount":-100,"category":"Food","description":"Invalid","date":"2026-12-12"}
  ]'
```

Результат: две транзакции приняты, две отклонены.

### Получение транзакций

```bash
curl -i http://localhost:8080/api/transactions
```

### Формирование отчёта

```bash
curl -i 'http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31'
```

После выполнения предыдущих примеров:

```json
{"Food":2500}
```

## Кеширование Redis

Отчёты кешируются на 30 секунд.
Повторный запрос с таким же периодом получает данные из кеша.

```bash
curl 'http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31'
curl 'http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31'

docker compose logs ledger | grep 'report cache'
```

После истечения TTL первый запрос вызывает cache miss,
а следующий — cache hit.

## Проверка готовности

```bash
docker compose stop ledger

curl -i http://localhost:8080/ping
curl -i http://localhost:8080/ready
curl -i http://localhost:8080/api/transactions
```

При остановленном Ledger:

- /ping возвращает 200.
- /ready возвращает 503.
- Запрос транзакций может вернуть 500 или 504
  в зависимости от ошибки соединения и таймаута.

Восстановление:

```bash
docker compose up -d --wait
curl -i http://localhost:8080/ready
```

## Проверка таймаута

```bash
REQUEST_TIMEOUT=1ns docker compose up -d --force-recreate --no-deps gateway

curl -i http://localhost:8080/api/transactions
```

Ожидаемый ответ: 504 Gateway Timeout.

Восстановление обычной конфигурации:

```bash
docker compose up -d --force-recreate --no-deps --wait gateway
```

## Graceful Shutdown

Gateway и Ledger обрабатывают сигналы SIGINT и SIGTERM.

При завершении работы сервисы прекращают принимать новые
запросы и дают активным запросам до пяти секунд на завершение.

Ledger также закрывает соединения с PostgreSQL и Redis.

Проверка:

```bash
docker compose stop gateway ledger

docker compose logs --tail=100 gateway ledger | grep -Ei 'signal|shutdown|stopped'
```

Повторный запуск:

```bash
make compose-up
```

## Генерация gRPC-кода

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

export PATH="$PATH:$(go env GOPATH)/bin"

make proto
```

## Тестирование

```bash
make test
```

Проверены:

- Валидация транзакций и бюджетов.
- Контроль превышения бюджета.
- HTTP-обработчики.
- Преобразование ошибок gRPC.
- Параллельное формирование отчётов.
- Массовый импорт транзакций.
- Обработка таймаутов.
- Отсутствие обнаруженных гонок данных при запуске тестов.

## Результаты интеграционного тестирования

| Проверка | Результат |
|---|---|
| Сборка приложений | Успешно |
| Запуск Docker Compose | Успешно |
| Миграции Goose | Версия 1 |
| Unit-тесты | Пройдены |
| Race detector | Гонки не обнаружены |
| Создание бюджета | 201 |
| Создание транзакции | 201 |
| Превышение бюджета | 409 |
| Невалидная транзакция | 400 |
| Массовый импорт | 2 приняты, 2 отклонены |
| Отчёт | Food: 2500 |
| Redis | Cache miss и cache hit |
| Недоступность Ledger | /ready: 503 |
| Таймаут | 504 |
| Восстановление Ledger | Успешно |
| Graceful Shutdown | Подтверждён логами |
| Сохранение транзакций после перезапуска сервисов | Успешно |

## Ограничения

Проект предназначен для локальной разработки.
gRPC используется без TLS внутри Docker-сети.
Проверка /ready определяет готовность Ledger через gRPC Health Service,
но не выполняет отдельную проверку PostgreSQL и Redis при каждом запросе.

## Остановка

```bash
make compose-down
```
