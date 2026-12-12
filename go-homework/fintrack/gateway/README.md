# Gateway

HTTP API Gateway проекта FinTrack.

## Ответственность

- Прием REST-запросов.
- Проверка JWT.
- Валидация входных данных.
- Вызов Auth и Ledger через gRPC.
- Преобразование ошибок gRPC в HTTP-статусы.
- Логирование и таймауты запросов.
- Ограничение частоты запросов авторизации.
- Предоставление Swagger и OpenAPI.

## Структура

- `main.go` — запуск HTTP-сервера и регистрация маршрутов.
- `internal/api/` — обработчики и middleware.
- `internal/client/` — gRPC-клиенты.
- `auth/v1/`, `ledger/v1/` — сгенерированный gRPC-код.

## Конфигурация

- `GATEWAY_PORT`
- `LEDGER_ADDR`
- `AUTH_ADDR`
- `JWT_SECRET`
- `REQUEST_TIMEOUT`

## Запуск

Из корневой директории FinTrack:

```bash
make compose-up
```

HTTP API: http://localhost:8080

Swagger: http://localhost:8080/swagger

Полное описание API и примеры запросов находятся
в [основном README](../README.md).

## Тестирование

```bash
go test -race ./...
```
