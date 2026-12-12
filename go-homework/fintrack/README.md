# FinTrack — система аналитики личных трат

**Автор:** Альбина Шустова

FinTrack — учебный микросервисный проект для учета личных
расходов, управления бюджетами и формирования финансовых отчетов.

Пользователь взаимодействует с системой через REST API
или интерфейс на базе Google Sheets.

## Возможности

- Регистрация и авторизация пользователей.
- Добавление и просмотр расходов.
- Установка бюджетов по категориям.
- Контроль превышения бюджета.
- Формирование отчетов за выбранный период.
- Расчет остатков бюджетов.
- Импорт и экспорт транзакций в CSV.
- Параллельная обработка транзакций и расчет отчетов.
- Кеширование отчетов и бюджетов в Redis.
- Работа с данными через Google Sheets.

## Технологии

| Технология | Назначение |
|---|---|
| Go | Реализация микросервисов |
| REST API | Внешний интерфейс системы |
| gRPC, Protocol Buffers | Взаимодействие микросервисов |
| PostgreSQL | Хранение данных |
| Redis | Кеширование |
| Goose | Миграции базы данных |
| JWT | Авторизация |
| bcrypt | Хеширование паролей |
| Docker Compose | Запуск системы |
| Swagger / OpenAPI | Документация API |
| Google Sheets, Apps Script | Пользовательский интерфейс |

## Архитектура

```text
Google Sheets / HTTP Client
            |
         REST API
            |
         Gateway
         /     \
      gRPC     gRPC
       /         \
     Auth       Ledger
       |        /    \
       |       /      \
    PostgreSQL       Redis
```

### Gateway

Принимает HTTP-запросы, проверяет JWT, валидирует входные
данные и передает запросы микросервисам через gRPC.
Преобразует ошибки gRPC в HTTP-статусы.

### Auth

Отвечает за регистрацию, аутентификацию пользователей
и выпуск JWT. Пароли хранятся в виде bcrypt-хешей.

### Ledger

Содержит бизнес-логику работы с транзакциями, бюджетами
и отчетами. Использует PostgreSQL для постоянного хранения
данных и Redis для кеширования.

## Структура проекта

```text
fintrack/
├── auth/              # Сервис авторизации
├── gateway/           # HTTP API Gateway
├── ledger/            # Финансовая бизнес-логика
│   ├── internal/
│   │   ├── domain/
│   │   ├── service/
│   │   ├── repository/
│   │   ├── cache/
│   │   └── grpcserver/
│   └── migrations/
├── google-sheets/     # Google Apps Script и инструкция
├── docker-compose.yml
├── .env.example
├── go.work
├── Makefile
└── README.md
```

В Ledger бизнес-логика отделена от инфраструктуры.
Сервисный слой работает с интерфейсами репозиториев
и кеша, что позволяет тестировать его независимо
от PostgreSQL и Redis.

## Запуск проекта

### Требования

- Go 1.24+
- Docker и Docker Compose
- Make
- Goose
- OpenSSL
- SSH и аккаунт Google для работы с Google Sheets

### Настройка окружения

```bash
cp .env.example .env
openssl rand -hex 32
```

Полученное значение необходимо указать в `.env`
в переменной `JWT_SECRET`.

Установка Goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

Запуск:

```bash
make compose-up
```

Команда запускает PostgreSQL, применяет миграции,
собирает образы микросервисов и запускает контейнеры.

Проверка:

```bash
docker compose ps
curl http://localhost:8080/ping
curl http://localhost:8080/ready
```

Ожидаемые ответы:

```text
pong
{"status":"ready"}
```

Swagger UI: http://localhost:8080/swagger

OpenAPI: http://localhost:8080/openapi.json

## Конфигурация

Основные параметры находятся в `.env.example`.

| Переменная | Назначение |
|---|---|
| POSTGRES_USER | Пользователь PostgreSQL |
| POSTGRES_PASSWORD | Пароль PostgreSQL |
| POSTGRES_DB | Имя базы данных |
| POSTGRES_PORT | Локальный порт PostgreSQL |
| DATABASE_URL | Подключение для миграций |
| LEDGER_DATABASE_URL | Подключение внутри Docker |
| REDIS_ADDR | Адрес Redis |
| REDIS_DB | Номер базы Redis |
| REDIS_PASSWORD | Необязательный пароль Redis |
| LEDGER_ADDR | Адрес Ledger |
| AUTH_ADDR | Адрес Auth |
| GATEWAY_PORT | HTTP-порт Gateway |
| REQUEST_TIMEOUT | Таймаут HTTP-запросов |
| JWT_SECRET | Секрет подписи JWT |

В стандартной конфигурации Docker Redis работает
во внутренней сети без пароля. REDIS_PASSWORD
используется клиентом при подключении к Redis,
на котором настроена аутентификация.

Файл `.env` не добавляется в Git.

## REST API

| Метод | URL | Назначение |
|---|---|---|
| GET | /ping | Проверка доступности |
| GET | /ready | Проверка готовности |
| POST | /api/auth/register | Регистрация |
| POST | /api/auth/login | Авторизация |
| POST | /api/budgets | Установка бюджета |
| GET | /api/budgets | Список бюджетов |
| POST | /api/transactions | Добавление транзакции |
| GET | /api/transactions | Список транзакций |
| POST | /api/transactions/bulk | Массовое добавление |
| POST | /api/transactions/import | Импорт CSV |
| GET | /api/transactions/export | Экспорт CSV |
| GET | /api/reports/summary | Отчет по категориям |
| GET | /api/reports/details | Детальный отчет |

Финансовые операции требуют заголовок:

```text
Authorization: Bearer <JWT>
```

Основные HTTP-статусы:

| Статус | Значение |
|---|---|
| 200 | Успешный запрос |
| 201 | Создание записи |
| 400 | Некорректные данные |
| 401 | Отсутствующий или неверный JWT |
| 409 | Конфликт, превышение бюджета |
| 429 | Превышение лимита запросов |
| 500 | Внутренняя ошибка |
| 504 | Превышение времени ожидания |

## Пример работы с API

### Регистрация

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"login":"demo_user","password":"DemoPassword123"}'
```

### Авторизация

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"login":"demo_user","password":"DemoPassword123"}'
```

Скопируйте токен из ответа:

```bash
export TOKEN="полученный_токен"
```

### Установка бюджета

```bash
curl -X POST http://localhost:8080/api/budgets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"category":"Food","limit":1000}'
```

### Добавление транзакции

```bash
curl -X POST http://localhost:8080/api/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":450,"category":"Food","description":"Lunch","date":"2026-12-12"}'
```

### Проверка превышения бюджета

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":700,"category":"Food","description":"Shopping","date":"2026-12-12"}'
```

При бюджете 1000 и расходах 450 операция на сумму 700
отклоняется с HTTP 409. Транзакция не сохраняется.

### Получение транзакций и бюджетов

```bash
curl http://localhost:8080/api/transactions \
  -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/api/budgets \
  -H "Authorization: Bearer $TOKEN"
```

### Формирование отчета

```bash
curl "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31" \
  -H "Authorization: Bearer $TOKEN"
```

Ожидаемый результат для нового пользователя:

```json
{"Food":450}
```

Детальный отчет:

```bash
curl "http://localhost:8080/api/reports/details?from=2026-12-01&to=2026-12-31" \
  -H "Authorization: Bearer $TOKEN"
```

Детальный отчет содержит расходы, бюджет, остаток
и процент использования бюджета по категориям.

## PostgreSQL

PostgreSQL является основным хранилищем данных.

Миграции находятся в `ledger/migrations/` и выполняются
с помощью Goose.

В базе хранятся пользователи, транзакции и бюджеты.
Данные финансовых операций связаны с ID пользователя.

При повторной установке бюджета для существующей
категории используется UPSERT.

Для сохранения данных между перезапусками контейнеров
используется Docker volume `postgres_data`.

Проверка таблиц:

```bash
docker compose exec db psql -U postgres -d cashapp -c '\dt'
```

## Redis

Redis используется для уменьшения количества повторных
запросов к PostgreSQL.

Подключение реализовано через официальный Go-клиент
`github.com/redis/go-redis/v9`.

### Кешируемые данные

| Данные | Формат ключа | TTL |
|---|---|---|
| Отчет | user:ID:report:v2:summary:FROM:TO | 30 секунд |
| Бюджеты | user:ID:budgets:all | 30 секунд |

Данные хранятся в формате JSON.

ID пользователя включен в ключ для изоляции данных
разных пользователей.

### Алгоритм кеширования

1. Ledger проверяет наличие данных в Redis.
2. При cache hit возвращает сохраненный результат.
3. При cache miss получает данные из PostgreSQL.
4. Сохраняет результат в Redis с TTL 30 секунд.

После изменения бюджета удаляется кеш бюджетов.
После успешного добавления транзакции удаляются
кешированные отчеты текущего пользователя.

Для поиска ключей отчетов используется команда SCAN.

### Демонстрация Redis

Проверка подключения:

```bash
docker compose exec redis redis-cli ping
```

Два последовательных запроса отчета:

```bash
REPORT="http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"

curl "$REPORT" -H "Authorization: Bearer $TOKEN"
curl "$REPORT" -H "Authorization: Bearer $TOKEN"
```

Просмотр логов:

```bash
docker compose logs ledger | grep -E 'cache hit|cache miss'
```

Просмотр ключей:

```bash
docker compose exec redis redis-cli --scan
```

Проверка TTL для существующего ключа:

```bash
docker compose exec redis redis-cli TTL \
  user:1:report:v2:summary:2026-12-01:2026-12-31
```

Замените ID пользователя на фактический ID.

Положительное значение TTL показывает оставшееся
время жизни ключа. Значение -2 означает, что ключ
отсутствует или уже истек.

После истечения TTL следующий запрос отчета
снова обращается к PostgreSQL.

Аналогично можно проверить кеш бюджетов двумя
последовательными запросами GET /api/budgets.

## Параллельная обработка

В проекте используются goroutines, channels,
sync.WaitGroup, sync.Mutex и context.Context.

### Формирование отчетов

Расходы по категориям рассчитываются параллельно.
Для ожидания завершения расчетов используется WaitGroup.

### Массовый импорт

Транзакции распределяются между воркерами через канал.
Результаты обработки собираются в отдельной горутине.

Возвращается количество принятых и отклоненных записей,
а также ошибки отдельных транзакций.

Количество воркеров ограничено диапазоном от 1 до 32.

### Синхронизация

Mutex защищает операции проверки бюджета и записи
транзакций от конкурентного изменения данных
в пределах одного экземпляра Ledger.

Также синхронизируются расчет кешируемого отчета
и добавление транзакций.

Context используется для передачи отмены и таймаутов
между HTTP, gRPC и операциями хранения данных.

## Импорт и экспорт CSV

Экспорт:

```bash
curl http://localhost:8080/api/transactions/export \
  -H "Authorization: Bearer $TOKEN" \
  -o transactions.csv
```

Пример файла для импорта:

```csv
amount,category,description,date
100,Transport,Bus,2026-12-12
150,Transport,Taxi,2026-12-12
```

Импорт:

```bash
curl -X POST http://localhost:8080/api/transactions/import \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: text/csv" \
  --data-binary @transactions.csv
```

Массовое добавление через JSON:

```bash
curl -X POST "http://localhost:8080/api/transactions/bulk?workers=4" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '[{"amount":100,"category":"Transport","description":"Bus","date":"2026-12-12"}]'
```

При импорте применяются те же правила валидации
и проверки бюджета, что и при обычном добавлении.

## Google Sheets

[Демонстрационная таблица FinTrack](https://docs.google.com/spreadsheets/d/1y7lQl0n-TSS8nZ64PqdOf0KEntYHV9cOA7T2InUm4Mk/edit)

Google Sheets используется как пользовательский
интерфейс системы.

Реализованы четыре листа:

- Настройки.
- Транзакции.
- Бюджеты.
- Отчет.

Интеграция выполнена через Google Apps Script.
Исходный код находится в `google-sheets/Code.gs`.

### Подключение

1. Запустить backend командой `make compose-up`.
2. В отдельном терминале выполнить `make tunnel-ssh`.
3. Скопировать HTTPS-адрес, предоставленный Pinggy.
4. Создать Google-таблицу.
5. Открыть Расширения — Apps Script.
6. Вставить содержимое `google-sheets/Code.gs`.
7. Сохранить скрипт и обновить страницу таблицы.
8. Использовать появившееся меню FinTrack.
9. Подготовить листы и указать адрес API.
10. Зарегистрироваться или войти в систему.

Подробная инструкция: [Google Sheets](google-sheets/README.md).

### Демонстрационный сценарий

Для нового пользователя:

1. Установить бюджет Food — 1000.
2. Установить бюджет Transport — 500.
3. Добавить расход Food — 450.
4. Добавить расход Transport — 150.
5. Попытаться добавить расход Food — 700.
6. Убедиться, что операция отклонена.
7. Сформировать отчет за декабрь 2026 года.

Ожидаемый результат:

| Категория | Расходы | Бюджет | Остаток | Использовано |
|---|---:|---:|---:|---:|
| Food | 450 | 1000 | 550 | 45% |
| Transport | 150 | 500 | 350 | 30% |

Общая сумма расходов: 600.

В Google Sheets также формируется диаграмма
распределения расходов по категориям.

## Безопасность

- Пароли хешируются с помощью bcrypt.
- JWT подписывается алгоритмом HS256.
- Финансовые операции требуют авторизации.
- Данные пользователей изолированы по ID.
- Секреты передаются через переменные окружения.
- Redis, Auth и Ledger не публикуются наружу.
- Для авторизации действует ограничение частоты запросов.
- HTTP-запросы имеют ограничение времени выполнения.

## Тестирование

Запуск unit-тестов и Race Detector:

```bash
make test
```

Проверяются валидация моделей, бизнес-логика,
контроль бюджета, кеширование бюджетов,
параллельное формирование отчетов, авторизация
и HTTP-обработчики.

Покрытие тестами:

```bash
make coverage
```

Команда формирует файл `cover.out` и выводит
результаты покрытия.

Сборка:

```bash
make build
```

## Команды Makefile

| Команда | Назначение |
|---|---|
| make build | Сборка микросервисов |
| make test | Тесты с Race Detector |
| make coverage | Отчет о покрытии |
| make migrate-up | Применение миграций |
| make migrate-down | Откат миграции |
| make compose-up | Запуск системы |
| make compose-down | Остановка системы |
| make logs | Просмотр логов |
| make tunnel-ssh | Публичный HTTPS-туннель |

## Ограничения

Проект предназначен для учебного использования.

Бюджет ограничивает накопленные расходы по категории.
Отчет отображает расходы за выбранный период,
поэтому остаток в отчете рассчитывается относительно
расходов именно за этот период.

Синхронизация операций рассчитана на один экземпляр
Ledger. Для горизонтального масштабирования необходима
дополнительная синхронизация на уровне базы данных.

Для денежных сумм используется float64.
В промышленной системе предпочтительнее хранить суммы
в минимальных денежных единицах или использовать
десятичный тип.

Внутренние gRPC-соединения работают без TLS
в закрытой Docker-сети.

Pinggy используется для временного доступа из Google
Sheets. При завершении туннеля необходимо получить
новый адрес API и обновить настройки таблицы.

## Остановка проекта

```bash
make compose-down
```

Данные PostgreSQL сохраняются в Docker volume.
