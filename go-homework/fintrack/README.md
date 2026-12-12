# FinTrack — система управления личными финансами

Итоговый проект по разработке микросервисных приложений на Go.

FinTrack позволяет управлять личными расходами, устанавливать
бюджеты по категориям, импортировать транзакции и формировать
аналитические отчёты через REST API и Google Sheets.

## Функциональность

- Регистрация и авторизация пользователей.
- JWT-аутентификация.
- Изоляция финансовых данных пользователей.
- Добавление и просмотр транзакций.
- Установка бюджетов по категориям.
- Контроль превышения бюджета.
- Формирование отчётов за выбранный период.
- Расчёт остатков и процента использования бюджета.
- Импорт и экспорт транзакций в CSV.
- Параллельный массовый импорт через Worker Pool.
- Кеширование отчётов в Redis.
- Интеграция с Google Sheets.
- Автоматическая отправка данных из таблицы.
- Визуализация расходов по категориям.
- Документация Swagger.

## Технологический стек

| Технология | Назначение |
|---|---|
| Go | Разработка микросервисов |
| REST API | Внешний интерфейс |
| gRPC | Межсервисное взаимодействие |
| Protocol Buffers | Контракты микросервисов |
| PostgreSQL | Хранение данных |
| Goose | Миграции базы данных |
| Redis | Кеширование отчётов |
| JWT | Аутентификация |
| bcrypt | Хеширование паролей |
| Docker Compose | Запуск инфраструктуры |
| Swagger / OpenAPI | Документация API |
| Google Apps Script | Интеграция с Google Sheets |
| Pinggy | Публичный HTTPS-доступ |

## Архитектура

    Google Sheets
         |
    Google Apps Script
         |
    HTTPS / Pinggy
         |
       Gateway
       /     \
    gRPC     gRPC
     /         \
    Auth      Ledger
     |        /    \
     |       /      \
    PostgreSQL      Redis

Gateway принимает HTTP-запросы, проверяет JWT,
валидирует входные данные и обращается к микросервисам.

Auth отвечает за регистрацию, авторизацию,
хеширование паролей и выпуск JWT.

Ledger реализует бизнес-логику управления транзакциями,
бюджетами, отчётами и массовым импортом.

PostgreSQL обеспечивает постоянное хранение данных.

Redis используется для кеширования отчётов.

Google Sheets выступает пользовательским интерфейсом.

## Структура проекта

    fintrack/
    ├── auth/
    ├── gateway/
    ├── ledger/
    │   └── migrations/
    ├── proto/
    ├── google-sheets/
    │   ├── Code.gs
    │   └── README.md
    ├── docker-compose.yml
    ├── go.work
    ├── Makefile
    ├── .env.example
    └── README.md

Внутри микросервисов выделены слои предметной области,
бизнес-логики, репозиториев и транспортных интерфейсов.

## Требования

- Go
- Docker и Docker Compose
- Make
- Goose
- SSH-клиент для публичного туннеля
- Google-аккаунт для работы с Google Sheets

## Запуск проекта

Создать файл конфигурации:

    cp .env.example .env

Сгенерировать секрет JWT:

    openssl rand -hex 32

Указать полученное значение в переменной JWT_SECRET
в файле .env.

Установить Goose, если он отсутствует:

    go install github.com/pressly/goose/v3/cmd/goose@latest

Добавить Go binaries в PATH:

    export PATH="$PATH:$(go env GOPATH)/bin"

Запустить проект:

    make compose-up

Проверить контейнеры:

    docker compose ps

Проверить доступность Gateway:

    curl http://localhost:8080/ping
    curl http://localhost:8080/ready

Ожидаемые ответы:

    pong
    {"status":"ready"}

## Swagger

Документация доступна после запуска Gateway:

- http://localhost:8080/swagger
- http://localhost:8080/openapi.json

## REST API

| Метод | Endpoint | Назначение |
|---|---|---|
| GET | /ping | Проверка доступности Gateway |
| GET | /ready | Проверка готовности |
| POST | /api/auth/register | Регистрация |
| POST | /api/auth/login | Авторизация |
| POST | /api/budgets | Установка бюджета |
| GET | /api/budgets | Получение бюджетов |
| POST | /api/transactions | Добавление транзакции |
| GET | /api/transactions | Получение транзакций |
| POST | /api/transactions/bulk | Массовый импорт |
| POST | /api/transactions/import | Импорт CSV |
| GET | /api/transactions/export | Экспорт CSV |
| GET | /api/reports/summary | Сводный отчёт |
| GET | /api/reports/details | Детализированный отчёт |

Финансовые операции требуют заголовок:

    Authorization: Bearer TOKEN

## Примеры запросов

Регистрация нового пользователя:

    curl -X POST http://localhost:8080/api/auth/register \
      -H "Content-Type: application/json" \
      -d '{"login":"demo_user","password":"DemoPassword123!"}'

Если пользователь уже существует, выполнить авторизацию:

    curl -X POST http://localhost:8080/api/auth/login \
      -H "Content-Type: application/json" \
      -d '{"login":"demo_user","password":"DemoPassword123!"}'

Скопировать полученный JWT:

    export TOKEN="YOUR_JWT_TOKEN"

Установка бюджета:

    curl -i -X POST http://localhost:8080/api/budgets \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{"category":"Food","limit":1000}'

Добавление транзакции:

    curl -i -X POST http://localhost:8080/api/transactions \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{"amount":450,"category":"Food","description":"Lunch","date":"2026-12-12"}'

Проверка превышения бюджета:

    curl -i -X POST http://localhost:8080/api/transactions \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{"amount":700,"category":"Food","description":"Shopping","date":"2026-12-12"}'

Для пользователя без других расходов по категории Food
ожидается HTTP 409 Conflict.

Получение отчёта:

    curl -H "Authorization: Bearer $TOKEN" \
      'http://localhost:8080/api/reports/details?from=2026-12-01&to=2026-12-31'

Экспорт транзакций:

    curl -H "Authorization: Bearer $TOKEN" \
      http://localhost:8080/api/transactions/export \
      -o transactions.csv

## Google Sheets

Google Sheets используется как интерфейс системы
без необходимости разработки отдельного frontend-приложения.

Для подключения необходимо предоставить Gateway
публичный HTTPS-адрес.

В отдельном терминале выполнить:

    make tunnel-ssh

Pinggy создаст публичный HTTPS-адрес.

Далее:

1. Создать Google Таблицу.
2. Открыть Расширения — Apps Script.
3. Вставить содержимое google-sheets/Code.gs.
4. Сохранить скрипт и обновить таблицу.
5. Выбрать FinTrack — Подготовить листы.
6. Настроить подключение к публичному API.
7. Зарегистрироваться или авторизоваться.
8. Включить автоотправку.

Подробная инструкция: [Google Sheets](google-sheets/README.md).

### Демонстрационный сценарий

Установить бюджеты:

| Категория | Бюджет |
|---|---:|
| Food | 1000 |
| Transport | 500 |

Добавить транзакции:

| Категория | Сумма | Описание |
|---|---:|---|
| Food | 450 | Обед |
| Transport | 150 | Такси |
| Food | 700 | Продукты |

Последняя транзакция должна быть отклонена
из-за превышения бюджета.

Результат отчёта для первых двух транзакций:

| Категория | Расходы | Бюджет | Остаток | Использовано |
|---|---:|---:|---:|---:|
| Food | 450 | 1000 | 550 | 45% |
| Transport | 150 | 500 | 350 | 30% |

Общие расходы: 600 рублей.

Google Sheets формирует таблицу отчёта и диаграмму расходов.

## Конкурентность

Массовый импорт транзакций реализован через Worker Pool.

Используются goroutines и механизмы синхронизации Go.

Результат импорта содержит количество принятых
и отклонённых транзакций, а также ошибки обработки.

## Кеширование

Отчёты кешируются в Redis на 30 секунд.

Ключи кеша учитывают пользователя и период отчёта.

Повторные запросы позволяют получать данные из кеша.

## Безопасность

- Пароли хешируются с помощью bcrypt.
- Финансовые операции требуют JWT.
- Данные пользователей изолированы.
- JWT_SECRET хранится в .env.
- Файл .env исключён из Git.
- PostgreSQL и Gateway доступны локально через loopback.
- Межсервисное взаимодействие выполняется внутри Docker-сети.
- Публичный доступ для Google Sheets предоставляется через HTTPS.

## Тестирование

Запуск тестов с Race Detector:

    make test

Проверка покрытия:

    make coverage

Сборка приложений:

    make build

Тестами покрыты:

- Валидация транзакций и бюджетов.
- Контроль превышения бюджета.
- Регистрация и авторизация.
- Проверка JWT.
- HTTP-обработчики.
- Обработка ошибок.
- Массовый импорт.
- CSV.
- Формирование отчётов.
- Кеширование.

## Результаты проверки

| Проверка | Результат |
|---|---|
| Unit-тесты | Пройдены |
| Race Detector | Гонки не обнаружены |
| Общее покрытие | 21,1% |
| Сборка Auth | Успешно |
| Сборка Ledger | Успешно |
| Сборка Gateway | Успешно |
| Docker Compose | Все 5 сервисов запущены |
| GET /ping | 200 OK |
| GET /ready | 200 OK |
| Публичный HTTPS | Проверен |
| Google Sheets | Интеграция работает |
| Формирование отчёта | Проверено |
| Диаграмма расходов | Проверена |

Общее покрытие включает автоматически сгенерированный
код Protocol Buffers и gRPC.

## Ограничения

Проект предназначен для учебной демонстрации.

Бесплатный туннель Pinggy работает до 60 минут.
После его перезапуска необходимо обновить адрес API
в Google Sheets и при необходимости авторизоваться повторно.

Для постоянного публичного доступа требуется
развёртывание на сервере с постоянным HTTPS-адресом.

Внутреннее gRPC-взаимодействие используется без TLS.

## Остановка проекта

    make compose-down

Для остановки Pinggy нажать Ctrl+C в терминале,
в котором запущен туннель.
