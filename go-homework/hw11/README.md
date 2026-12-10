# ДЗ 9. Горутины, синхронизация и Context

## Описание

Продолжение разработки системы аналитики личных трат FinTrack.

Реализован параллельный расчет отчета по категориям расходов,
добавлены таймауты HTTP-запросов и отмена операций через Context.

## Реализовано

- Параллельный расчет расходов по категориям.
- Отдельная горутина для каждой категории.
- Синхронизация через sync.WaitGroup.
- Безопасная запись результатов в отдельные элементы массива.
- Middleware с context.WithTimeout.
- Передача Context в PostgreSQL и Redis.
- Heartbeat через time.Ticker каждые 400 мс.
- Завершение горутин при отмене запроса.
- Кэширование отчетов в Redis на 30 секунд.
- Автоматические тесты параллельного расчета и таймаутов.

## Архитектура

Gateway принимает HTTP-запросы и передает их в Ledger.

Ledger содержит доменные модели, интерфейсы репозиториев,
сервисный слой, PostgreSQL-репозитории и Redis-кэш.

При формировании отчета сервис получает список категорий,
запускает горутину для каждой категории и ожидает завершения
расчетов через WaitGroup.

## Запуск

Необходимо запустить PostgreSQL и Redis.

    export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
    export REDIS_ADDR="localhost:6379"
    export REDIS_DB=0
    export REQUEST_TIMEOUT=2s

Применение миграций:

    goose -dir ledger/migrations postgres "$DATABASE_URL" up

Запуск Gateway:

    go run ./gateway

## API

| Метод | Endpoint | Описание |
|---|---|---|
| POST | /api/budgets | Создание и обновление бюджета |
| GET | /api/budgets | Список бюджетов |
| POST | /api/transactions | Добавление транзакции |
| GET | /api/transactions | Список транзакций |
| GET | /api/reports/summary | Отчет за период |

## Проверка отчета

    curl -i "http://localhost:8080/api/reports/summary?from=2026-01-01&to=2026-12-31"

Пример ответа:

    {"Food":1000,"hw8_food":1000}

Повторный запрос использует Redis-кэш.

## Проверка некорректного периода

    curl -i "http://localhost:8080/api/reports/summary?from=2026-12-31&to=2026-01-01"

Ответ: 400 Bad Request.

## Проверка таймаута

Остановить Gateway и запустить с минимальным таймаутом:

    export REQUEST_TIMEOUT=1ms
    go run ./gateway

В другом терминале:

    curl -i "http://localhost:8080/api/reports/summary?from=2024-01-01&to=2026-12-31"

При превышении таймаута возвращается 504 Gateway Timeout:

    {"error":"request timeout"}

После проверки вернуть REQUEST_TIMEOUT=2s.

## Тестирование

    go test -v ./ledger/... ./gateway/...
    go test -race -count=1 ./ledger/... ./gateway/...
    go test -cover ./ledger/... ./gateway/...

Проверяются:

- Валидация доменных моделей.
- Контроль лимитов бюджета.
- Параллельный расчет отчета.
- Отмена расчета по таймауту.
- Завершение рабочих горутин.
- Валидация периода отчета.
- Возврат HTTP 504.

Все тесты успешно пройдены.
Race detector не обнаружил гонок в выполненных тестах.

## Результаты тестирования

| Компонент | Покрытие |
|---|---|
| Domain | 100% |
| Service | 91.5% |
| HTTP API | 58.1% |

В ходе ручной проверки подтверждена работа Redis:

- Cache miss: 34.73 мс.
- Cache hit: 0.48 мс.

Результаты получены на двух последовательных запросах.

## Ограничения

Таймаут реализован через кооперативную отмену Context.
Отчеты могут оставаться в кэше до истечения TTL.
Параллельные SQL-запросы не используют единый снимок данных.

---

# ДЗ 10. Синхронизация и каналы

## Пакетный импорт транзакций

Добавлен эндпоинт:

    POST /api/transactions/bulk?workers=4

Тело запроса — JSON-массив транзакций.

Параметр workers определяет количество воркеров.
По умолчанию используется 4 воркера.
Допустимые значения: от 1 до 32.

## Реализация

- Канал jobs для передачи заданий.
- Канал results для передачи результатов.
- Worker Pool для конкурентной обработки транзакций.
- sync.WaitGroup для ожидания завершения воркеров.
- Отдельная горутина-коллектор для формирования результата.
- Потокобезопасное накопление счетчиков.
- Сохранение индексов и причин ошибок.
- Поддержка отмены через context.Context.
- Проверка бюджета перед сохранением транзакции.

## Пример запроса

    curl -X POST "http://localhost:8080/api/transactions/bulk?workers=4" \
      -H "Content-Type: application/json" \
      -d '[
        {
          "amount": 1000,
          "category": "Food",
          "description": "Products",
          "date": "2026-12-10"
        },
        {
          "amount": -100,
          "category": "Food",
          "description": "Invalid",
          "date": "2026-12-10"
        }
      ]'

Пример ответа при достаточном остатке бюджета:

    {
      "accepted": 1,
      "rejected": 1,
      "errors": [
        {
          "index": 1,
          "error": "amount must be greater than zero"
        }
      ]
    }

## HTTP-коды

- 200 OK — импорт завершен, включая частичное отклонение.
- 400 Bad Request — некорректный JSON или workers.
- 504 Gateway Timeout — превышение таймаута.

Индексы ошибок начинаются с нуля.

## Отмена импорта

Импорт поддерживает REQUEST_TIMEOUT из ДЗ 9.

При отмене Ledger возвращает частичный результат и ошибку.
Gateway возвращает HTTP 504.

Уже сохраненные транзакции не откатываются.

## Тестирование

    go test -v -count=1 ./ledger/... ./gateway/...
    go test -race -count=1 -timeout=30s ./ledger/... ./gateway/...
    go test -cover ./ledger/... ./gateway/...

Проверены конкурентный импорт, контроль бюджета,
валидация, частичные результаты и отмена операций.

Race detector не обнаружил гонок в выполненных тестах.

## Покрытие тестами

| Компонент | Покрытие |
|---|---|
| Domain | 100% |
| Service | 95.5% |
| HTTP API | 64.9% |

## Результаты ручного тестирования

Импортировано 5 транзакций:
- принято 3;
- отклонено 2;
- сохранено расходов на сумму 3500.

## Ограничения

Защита проверки бюджета обеспечивается мьютексом
в пределах одного экземпляра Ledger.

Операции проверки бюджета и сохранения сериализуются.
Порядок обработки транзакций воркерами не гарантируется.

Импорт не является единой атомарной транзакцией.

---

# ДЗ 11. Инфраструктура. Docker и CI/CD

## Цель работы

Контейнеризация приложения FinTrack с использованием
multi-stage Docker build и Docker Compose.

## Реализовано

- Multi-stage Dockerfile для Gateway и Ledger.
- Сборка приложения на golang:1.24-alpine.
- Минимальные runtime-образы на Alpine.
- Компиляция с CGO_ENABLED=0 и ldflags="-s -w".
- Docker Compose для Gateway, PostgreSQL и Redis.
- Healthchecks всех контейнеров.
- Запуск Gateway после готовности PostgreSQL и Redis.
- Хранение данных PostgreSQL в Docker Volume.
- Настройка приложения через переменные окружения.
- Эндпоинт GET /ping.
- Сохранение функциональности предыдущих ДЗ.

## Архитектура

Gateway принимает HTTP-запросы и использует Ledger
для выполнения бизнес-логики.

Ledger работает с PostgreSQL и Redis.

На данном этапе Ledger подключается к Gateway как
локальный Go-модуль. Отдельный исполняемый файл Ledger
подготовлен для последующего перехода на gRPC.

## Требования

- Docker.
- Docker Compose.
- Goose для применения миграций.
- Go для локального запуска тестов.

## Сборка Docker-образов

```bash
docker build -f gateway/Dockerfile \
  -t fintrack-hw11-gateway .

docker build -f ledger/Dockerfile \
  -t fintrack-hw11-ledger .
```

Контекстом сборки является корневая папка hw11,
поскольку Gateway зависит от локального модуля Ledger.

## Запуск приложения

Запуск PostgreSQL и Redis:

```bash
docker compose up -d --wait db redis
```

Применение миграций:

```bash
goose -dir ledger/migrations postgres \
  "postgres://postgres:postgres@localhost:5434/cashapp?sslmode=disable" up
```

Запуск Gateway:

```bash
docker compose up -d --wait gateway
```

Проверка контейнеров:

```bash
docker compose ps
docker compose logs gateway
```

## Переменные окружения

| Переменная | Значение внутри Docker |
|---|---|
| DATABASE_URL | postgres://postgres:postgres@db:5432/cashapp?sslmode=disable |
| REDIS_ADDR | redis:6379 |
| REDIS_DB | 0 |
| REQUEST_TIMEOUT | 2s |

PostgreSQL доступен с хоста через порт 5434.
Gateway доступен через порт 8080.
Redis доступен только внутри Docker-сети.

Указанные учетные данные предназначены для локального
учебного окружения.

## Проверка HTTP API

Проверка доступности:

```bash
curl -i http://localhost:8080/ping
```

Ожидаемый результат: HTTP 200 и pong.

Создание бюджета:

```bash
curl -i -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"Food","limit":5000}'
```

Создание транзакции:

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":1000,"category":"Food","date":"2026-12-10"}'
```

Получение бюджетов и транзакций:

```bash
curl -i http://localhost:8080/api/budgets
curl -i http://localhost:8080/api/transactions
```

Получение отчета:

```bash
curl -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
```

## Отдельный запуск Gateway

При запущенных PostgreSQL и Redis:

```bash
docker compose stop gateway

docker run -d --rm \
  --name fintrack-hw11-gateway-check \
  --network fintrack-hw11_default \
  -p 127.0.0.1:8080:8080 \
  -e DATABASE_URL="postgres://postgres:postgres@db:5432/cashapp?sslmode=disable" \
  -e REDIS_ADDR="redis:6379" \
  -e REDIS_DB=0 \
  -e REQUEST_TIMEOUT=2s \
  fintrack-hw11-gateway
```

Проверка:

```bash
curl -i http://localhost:8080/ping
curl -i http://localhost:8080/api/transactions
```

Возврат к Docker Compose:

```bash
docker stop fintrack-hw11-gateway-check
docker compose up -d --wait gateway
```

## Остановка приложения

```bash
docker compose down
```

Данные PostgreSQL сохраняются в Docker Volume.

## Тестирование

```bash
go test ./ledger/... ./gateway/...
go test -race -count=1 ./ledger/... ./gateway/...
```

## Результаты ручного тестирования

| Проверка | Результат |
|---|---|
| Сборка Gateway | Успешно |
| Сборка Ledger | Успешно |
| Размер образа Gateway | 29 МБ |
| Размер образа Ledger | 24,7 МБ |
| Healthchecks | Все контейнеры healthy |
| Миграции | Version 1 |
| GET /ping | 200 OK, pong |
| Создание бюджета | 201 Created |
| Создание транзакции | 201 Created |
| Превышение бюджета | 409 Conflict |
| Некорректная сумма | 400 Bad Request |
| Пакетный импорт | 2 принято, 2 отклонено |
| Отчет по расходам | 2500 |
| Redis | Cache miss и cache hit |
| Перезапуск контейнеров | Данные сохранены |
| Отдельный docker run | Успешно |

## Ограничения

Ledger пока используется как библиотека внутри Gateway.
Отдельный образ Ledger не предоставляет сетевой API.

Миграции базы данных запускаются вручную.

Защита конкурентной записи действует в пределах
одного экземпляра Ledger.

