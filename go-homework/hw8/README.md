# ДЗ 8. Clean Architecture

Развитие приложения для учета личных финансов.

## Архитектура

- Gateway — HTTP API, DTO, обработчики запросов.
- Domain — модели, валидация и интерфейсы репозиториев.
- Service — бизнес-логика и проверка лимитов бюджета.
- Repository — работа с PostgreSQL.
- Cache — кэширование отчетов в Redis.

Gateway получает сервис Ledger через фабрику NewService.
Зависимости передаются через конструкторы.
Подключения к PostgreSQL и Redis закрываются через closeFn.

## Запуск

Необходимы Go, PostgreSQL, Redis и Goose.

    export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
    export REDIS_ADDR="localhost:6379"
    export REDIS_DB=0

    goose -dir ledger/migrations postgres "$DATABASE_URL" up
    go run ./gateway

Gateway запускается на порту 8080.

## API

| Метод | Endpoint | Описание |
|---|---|---|
| POST | /api/budgets | Создание и обновление бюджета |
| GET | /api/budgets | Список бюджетов |
| POST | /api/transactions | Добавление транзакции |
| GET | /api/transactions | Список транзакций |
| GET | /api/reports/summary | Отчет за период |

При превышении бюджета возвращается 409 Conflict.
При ошибке валидации возвращается 400 Bad Request.

Отчеты кэшируются в Redis на 30 секунд.

## Тестирование

    go test -v ./ledger/... ./gateway/...
    go test -race ./ledger/... ./gateway/...
    go test -cover ./ledger/... ./gateway/...

Добавлены тесты доменных моделей, сервисного слоя и HTTP API.
