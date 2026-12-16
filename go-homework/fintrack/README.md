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
| REDIS_ADDR | Адрес Redis. Если значение пустое, кеш отключен |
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

В базе хранятся пользователи, транзакции, бюджеты и версии кеша.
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

Ledger кеширует бюджеты и сводные отчеты на 30 секунд.
Перед чтением из Redis сервис получает текущую версию
из таблицы `cache_versions` в PostgreSQL.

| Данные | Ключ в Redis | Когда меняется версия |
|---|---|---|
| Бюджеты | `user:ID:budgets:v3:VERSION:all` | При установке или изменении бюджета |
| Отчет | `user:ID:report:v3:VERSION:summary:FROM:TO` | При добавлении расхода |

У каждого пользователя две версии кеша — `budget_version`
и `report_version`. Ledger сохраняет данные и увеличивает
соответствующую версию в одной транзакции.

Например, если версия отчетов равна 5, после добавления
расхода Ledger будет искать отчеты по ключам с версией 6.
Ключи с версией 5 удалятся по истечении TTL.

### Проверка кеша

Используйте токен из раздела [Авторизация](#авторизация).
Запросите один и тот же отчет дважды и сравните счетчики.

```bash
REPORT="http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"

curl http://localhost:9090/metrics
curl "$REPORT" -H "Authorization: Bearer $TOKEN"
curl "$REPORT" -H "Authorization: Bearer $TOKEN"
curl http://localhost:9090/metrics
```

Если ключа еще нет, первый запрос увеличит `report_miss`.
Повторный запрос в течение 30 секунд увеличит `report_hit`,
если за это время пользователь не добавил новый расход.

| Событие | Отчеты | Бюджеты |
|---|---|---|
| Попадание в кеш | `report_hit` | `budget_hit` |
| Ключ отсутствует | `report_miss` | `budget_miss` |
| Ошибка чтения или разбора JSON | `report_read_error` | `budget_read_error` |
| Ошибка записи | `report_write_error` | `budget_write_error` |

Каждый экземпляр Ledger хранит счетчики в памяти.
При перезапуске они обнуляются.

### Если Redis недоступен

Ledger запускается и без Redis. При ошибке чтения кеша
сервис возвращает данные из PostgreSQL. Если запись в кеш
завершилась ошибкой, клиент все равно получает результат.

На чтение и запись отводится по 100 мс. Повторные попытки
отключены. После восстановления Redis кеширование
возобновляется автоматически.

Для проверки приостановите обработку команд Redis на 3 секунды
и сразу запросите отчет в том же терминале.

```bash
docker compose exec -T redis redis-cli CLIENT PAUSE 3000 ALL
curl -w '\nHTTP %{http_code}, время ответа %{time_total} с\n' \
  "$REPORT" -H "Authorization: Bearer $TOKEN"
curl http://localhost:9090/metrics
```

При локальной проверке отчет вернулся за 219 мс с HTTP 200.
Увеличились счетчики `report_read_error` и `report_write_error`.
Значение `report_miss` осталось прежним.

## Параллельная обработка

### Формирование отчетов

Расходы по категориям рассчитываются параллельно.
Для ожидания завершения расчетов используется WaitGroup.

### Массовый импорт

Транзакции распределяются между воркерами через канал.
Результаты обработки собираются в отдельной горутине.

Возвращается количество принятых и отклоненных записей,
а также ошибки отдельных транзакций.

Количество воркеров ограничено диапазоном от 1 до 32.

### Проверка бюджета

При добавлении расхода Ledger открывает транзакцию PostgreSQL
и вызывает `pg_advisory_xact_lock`. Ключ блокировки формируется
из ID пользователя и категории. При установке бюджета
используется тот же ключ.

Если два запроса одновременно добавляют расходы в одну
категорию пользователя, второй ждет завершения первой
транзакции. Затем Ledger заново считает сумму расходов
и проверяет лимит. При превышении лимита Gateway возвращает
HTTP 409. Версия отчета при этом сохраняется.

Блокировка действует для всех экземпляров Ledger, работающих
с одной базой. Воркеры могут параллельно проверять расходы
разных пользователей и категорий. Расчет отчетов и обращения
к Redis выполняются вне транзакции записи.

Для передачи отмены и таймаутов между HTTP, gRPC и запросами
к базе данных используется `context.Context`.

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
- Redis и gRPC-порты Auth и Ledger доступны внутри Docker-сети.
- Порт метрик Ledger опубликован на `127.0.0.1:9090`.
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

### Проверка одновременного добавления расходов

Тест `TestConcurrentBudgetPostgres` запускает два экземпляра
Ledger с отдельными пулами подключений к одной базе PostgreSQL.

Укажите в `TEST_DATABASE_URL` строку подключения к отдельной
тестовой базе и выполните команды из корня FinTrack.

```bash
goose -dir ledger/migrations postgres "${TEST_DATABASE_URL:?Укажите адрес тестовой базы}" up
go test -race -v -count=1 -run '^TestConcurrentBudgetPostgres$' ./ledger/internal/service
```

При пустом `TEST_DATABASE_URL` команда `make test` пропускает
этот тест.

В локальном запуске при бюджете 5000 рублей из 100 расходов
по 1000 рублей Ledger принял 5 и отклонил 95. Сумма расходов
составила 5000 рублей. Версия отчетов увеличилась до 5,
а версия бюджетов осталась равной 1.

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
