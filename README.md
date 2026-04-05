# rates

gRPC-сервис для получения курса USDT/RUB с биржи [Grinex](https://grinex.io). При каждом запросе вычисляет цены ask и bid из стакана заявок и сохраняет результат в PostgreSQL.

## Быстрый старт

```bash
git clone https://github.com/warenikov/rates
cd rates
make build
docker compose up -d
```

Postgres и сервис поднимаются вместе. Сервис дожидается готовности базы через `healthcheck` и запускается автоматически.

### Отличия от эталонных команд из задания

В задании указаны команды:

```bash
docker-compose run --rm app ./app
```

В этом проекте сервис называется `rates`, а бинарь внутри контейнера расположен по пути `/app/rates`. Эквивалентная команда:

```bash
docker compose run --rm rates /app/rates
```

## gRPC API

### GetRates

Получить текущий курс.

**Поля запроса:**

| Поле     | Тип                 | Описание                                          |
|----------|---------------------|---------------------------------------------------|
| `method` | `CalculationMethod` | Алгоритм расчёта: `TOP_N` или `AVG_N_M`          |
| `n`      | `int32`             | Индекс позиции (0-based) или начало диапазона     |
| `m`      | `int32`             | Конец диапазона включительно, только для `AVG_N_M`|

**Алгоритмы расчёта:**

- `CALCULATION_METHOD_TOP_N` — цена на позиции `n` в массиве asks/bids
- `CALCULATION_METHOD_AVG_N_M` — среднее цен от позиции `n` до `m` включительно

**Поля ответа:**

| Поле        | Тип      | Описание                                     |
|-------------|----------|----------------------------------------------|
| `ask`       | `string` | Рассчитанная цена ask, 2 знака после запятой |
| `bid`       | `string` | Рассчитанная цена bid, 2 знака после запятой |
| `timestamp` | `int64`  | Unix-время из ответа биржи                   |

### Healthcheck

Возвращает `ok: true` если сервис готов принимать запросы.

### Примеры вызовов через grpcurl

```bash
# Top-1 цена (индекс 0)
grpcurl -plaintext \
  -d '{"method": "CALCULATION_METHOD_TOP_N", "n": 0}' \
  localhost:50051 rates.v1.RatesService/GetRates

# Среднее по позициям 0–2
grpcurl -plaintext \
  -d '{"method": "CALCULATION_METHOD_AVG_N_M", "n": 0, "m": 2}' \
  localhost:50051 rates.v1.RatesService/GetRates

# Healthcheck
grpcurl -plaintext localhost:50051 rates.v1.RatesService/Healthcheck
```

## Конфигурация

Приоритет разрешения: **дефолты → переменные окружения → флаги командной строки**.  
Флаги имеют наивысший приоритет и всегда перекрывают env-переменные.

| Переменная окружения | Флаг               | По умолчанию                                                  | Описание                                          |
|----------------------|--------------------|---------------------------------------------------------------|---------------------------------------------------|
| `GRPC_HOST`          | `--grpc-host`        | `0.0.0.0`                                                     | Адрес для прослушивания gRPC-сервера                      |
| `GRPC_PORT`          | `--grpc-port`        | `50051`                                                       | Порт gRPC-сервера                                         |
| `METRICS_HOST`       | `--metrics-host`     | `0.0.0.0`                                                     | Адрес HTTP-сервера метрик                                 |
| `METRICS_PORT`       | `--metrics-port`     | `9090`                                                        | Порт HTTP-сервера метрик                                  |
| `DB_DSN`             | `--db-dsn`           | `postgres://rates:rates@localhost:5432/rates?sslmode=disable` | Строка подключения к PostgreSQL                           |
| `LOG_LEVEL`          | `--log-level`        | `info`                                                        | Уровень логирования: `debug`, `info`, `warn`, `error`     |
| `LOG_FORMAT`         | `--log-format`       | `json`                                                        | Формат логов: `json` (production) или `text` (development)|
| `FETCH_TIMEOUT`      | `--fetch-timeout`    | `5s`                                                          | Таймаут HTTP-запроса к Grinex (например `5s`, `500ms`)   |
| `TRACING_ENABLED`    | `--tracing-enabled`  | `false`                                                       | Включить OpenTelemetry трейсинг                           |
| `TRACING_ENDPOINT`   | `--tracing-endpoint` | `http://localhost:4318`                                       | OTLP HTTP endpoint коллектора                             |

## Метрики (Prometheus)

Сервис экспортирует метрики на `GET :9090/metrics` (порт задаётся через `METRICS_PORT`).

| Метрика | Тип | Labels | Описание |
|---|---|---|---|
| `rates_grpc_requests_total` | counter | `method`, `code` | Число gRPC-запросов по методу и gRPC-статусу |
| `rates_grpc_request_duration_seconds` | histogram | `method` | Время выполнения gRPC-запроса |
| `rates_grinex_requests_total` | counter | `status` (`ok`/`error`) | Число HTTP-запросов к Grinex API |
| `rates_grinex_request_duration_seconds` | histogram | — | Время HTTP-запроса к Grinex |
| `rates_db_saves_total` | counter | `status` (`ok`/`error`) | Число операций сохранения в БД |

## Трейсинг (OpenTelemetry)

По умолчанию трейсинг отключён. Для включения установите `TRACING_ENABLED=true` и укажите адрес OTLP-коллектора через `TRACING_ENDPOINT` (Jaeger, Grafana Tempo и др.).

Трейсы создаются на трёх уровнях:
- **gRPC** — span на каждый входящий запрос через `otelgrpc.NewServerHandler()`
- **Grinex client** — дочерний span `FetchOrderBook` на каждый HTTP-запрос к бирже
- **PostgreSQL** — дочерние span-ы на каждый запрос к БД через плагин `otelgorm` (автоматически, без изменений в коде репозитория)

Пример цепочки спанов для одного вызова `GetRates`:
```
rates.v1.RatesService/GetRates
  └─ FetchOrderBook
  └─ gorm.Create
```

Для локальной проверки можно поднять Jaeger:
```bash
docker run --rm -d -p 4318:4318 -p 16686:16686 jaegertracing/all-in-one:latest
```

## Make-цели

| Цель               | Описание                                      |
|--------------------|-----------------------------------------------|
| `make build`       | Собрать бинарь в `bin/rates`                  |
| `make test`        | Запустить все тесты                           |
| `make lint`        | Запустить golangci-lint                       |
| `make run`         | `docker compose up --build`                   |
| `make docker-build`| Собрать Docker-образ с тегом `rates`          |
| `make proto-gen`   | Перегенерировать Go-код из proto              |
| `make clean`       | Удалить директорию `bin/`                     |

## Архитектура

Проект разделён на четыре слоя. Каждый слой зависит только от абстракций (интерфейсов) соседнего слоя, но не от его конкретных реализаций.

```
controller/grpc  →  service/rates  →  repository/postgres
                                   →  client/grinex
```

### Слои и зоны ответственности

**`controller/grpc`** — транспортный слой. Принимает gRPC-запросы, преобразует proto-типы в типы сервисного слоя, вызывает сервис, формирует ответ. Здесь объявлен интерфейс `RateService` — контроллер зависит только от него, а не от конкретного `*rates.Service`. Единственный слой, который логирует ошибки (правило: логируй один раз, там где обрабатываешь).

**`service/rates`** — бизнес-логика. Оркестрирует запрос: получает стакан, применяет алгоритм расчёта, сохраняет результат. Здесь объявлены интерфейсы `GrinexClient` и `RateRepository` — сервис зависит от абстракций, не от пакетов `grinex` или `postgres`. Здесь же живёт калькулятор (`topN`, `avgNM`): парсинг строк в `float64` — это бизнес-логика, не транспорт.

Для HTTP-запроса к бирже используются **два разных контекста**:
- `ctx` — контекст входящего gRPC-запроса, он же передаётся в `repo.Save`. Его время жизни контролирует клиент.
- `fetchCtx` — дочерний контекст с `fetchTimeout`, создаётся через `context.WithTimeout(ctx, s.fetchTimeout)` только для вызова Grinex. Это позволяет ограничить время ожидания от внешнего API независимо от того, сколько ждёт gRPC-клиент.

**`repository/postgres`** — слой хранения. GORM + AutoMigrate. Преобразует доменную модель `rates.Rate` в GORM-модель и сохраняет запись. Схема применяется автоматически при старте через `MigrateScheme(db)`.

**`client/grinex`** — HTTP-клиент к внешнему API.

**`cmd/rates/main.go`** — единственная точка входа и DI-контейнер. Создаёт все зависимости, связывает слои, запускает сервер, обрабатывает `SIGINT`/`SIGTERM` для graceful shutdown.

### Логирование

Каждый слой получает отдельный `*zap.Logger` с полем `layer=<name>`, вшитым при инициализации через `logger.New(layer, level, format)`. В production-режиме (`LOG_FORMAT=json`) используется `zap.NewProductionConfig`, в development (`LOG_FORMAT=text`) — `zap.NewDevelopmentConfig` с цветным выводом.

```
{"level":"info","layer":"main","msg":"database ready"}
{"level":"info","layer":"service","msg":"rates calculated and saved","method":"topN","ask":80.91,"bid":80.90}
{"level":"error","layer":"controller","msg":"GetRates failed","error":"..."}
```

### Обработка ошибок

Каждый слой определяет собственные sentinel-ошибки в `errors.go`. Ошибки оборачиваются через `fmt.Errorf` с контекстными параметрами и проверяются через `errors.Is`. Ошибки нижних слоёв оборачиваются в ошибки текущего слоя — так стек трассируется, но наружу не утекают детали реализации.

Пример цепочки при недоступности биржи:
```
grinex.ErrRequest
  → service.ErrFetchFailed  (оборачивает)
    → gRPC codes.Unavailable  (маппит controller/grpc/errors.go)
```

## Структура проекта

```
rates/
├── api/proto/rates/v1/rates.proto     # gRPC-контракт
├── cmd/rates/main.go                  # точка входа, DI, graceful shutdown
├── internal/
│   ├── app/                           # App struct: DI, запуск серверов, graceful shutdown
│   ├── config/                        # загрузка конфигурации (defaults→env→flags)
│   ├── logger/                        # обёртка над zap: layer= поле, json/text форматы
│   ├── metrics/                       # Prometheus-метрики (регистрация через promauto)
│   ├── tracing/                       # OTel TracerProvider, OTLP HTTP экспортер
│   ├── controller/grpc/               # gRPC-сервер, маппинг proto↔service, интерфейс RateService
│   ├── service/rates/                 # бизнес-логика, калькулятор, интерфейсы GrinexClient+RateRepository
│   ├── repository/postgres/           # GORM, AutoMigrate, сохранение ставок
│   └── client/grinex/                 # HTTP-клиент Grinex API (resty)
├── pkg/pb/rates/v1/                   # сгенерированный Go-код из proto
├── .github/workflows/ci.yml           # CI: lint → test
├── Makefile
├── Dockerfile                         # multi-stage: golang:1.25.1-alpine → alpine:3.21
└── docker-compose.yml                 # postgres + rates, healthcheck
```
