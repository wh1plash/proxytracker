# ProxyTracker

HTTP прокси-сервер с мониторингом и логированием, написанный на Go с использованием Fiber, PostgreSQL, Prometheus и Grafana.

## Возможности

- ✅ HTTP прокси для POST запросов
- ✅ Логирование в PostgreSQL и файлы
- ✅ Метрики Prometheus
- ✅ Дашборды Grafana
- ✅ Containerized с Docker Compose
- ✅ Graceful shutdown
- ✅ Структурированное логирование

## Архитектура

Проект построен на принципах Clean Architecture:

```
cmd/server/           # Точка входа
internal/
├── config/          # Конфигурация
├── domain/          # Доменные модели и интерфейсы
├── usecase/         # Бизнес-логика
├── interface/       # HTTP handlers и репозитории
└── infrastructure/  # Внешние зависимости
```

## Быстрый старт

### Предварительные требования

- Docker и Docker Compose
- Go 1.21+ (для разработки)

### Запуск

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd ProxyTracker
```

2. Скопируйте пример конфигурации:
```bash
cp env_example .env
```

3. Отредактируйте `.env` файл, установив корректные значения для `REQUEST_URL`, `REQUEST_PORT`, `REQUEST_CONTEXT`.

4. Запустите все сервисы:
```bash
docker-compose up -d
```

5. Проверьте что сервисы запущены:
```bash
docker-compose ps
```

## Использование

### Отправка запроса

```bash
curl -X POST http://localhost:8083/api/v1/proxy \
  -H "Content-Type: application/json" \
  -d '{
    "terminalId": "81525849",
    "amount": 100,
    "dateTime": "2022-11-20T16:13:33+03:00",
    "async": true,
    "keyName": "KEY_1",
    "message": "example_message"
  }'
```

### Проверка здоровья

```bash
curl http://localhost:8083/api/v1/health
```

### Метрики

```bash
curl http://localhost:8083/metrics
```

## Мониторинг

- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090
- **ProxyTracker API**: http://localhost:8083

### Основные метрики

- `proxy_request_duration_seconds` - время выполнения запросов
- `proxy_requests_total` - общее количество запросов
- `proxy_errors_total` - количество ошибок

## Конфигурация

Все настройки задаются через переменные окружения:

| Переменная | Описание | По умолчанию |
|------------|----------|-------------|
| `SERVER_PORT` | Порт HTTP сервера | 8083 |
| `REQUEST_URL` | URL целевого API | - |
| `REQUEST_PORT` | Порт целевого API | 443 |
| `REQUEST_CONTEXT` | Путь целевого API | / |
| `DB_HOST` | Хост PostgreSQL | postgres |
| `DB_PORT` | Порт PostgreSQL | 5432 |
| `DB_NAME` | Имя базы данных | proxytracker |
| `DB_USER` | Пользователь PostgreSQL | postgres |
| `DB_PASSWORD` | Пароль PostgreSQL | password |
| `LOG_LEVEL` | Уровень логирования | info |
| `LOG_FILE_PATH` | Путь к лог файлу | /var/log/proxytracker.log |
| `PROMETHEUS_PORT` | Порт Prometheus | 9090 |
| `GRAFANA_PORT` | Порт Grafana | 3000 |
| `GRAFANA_ADMIN_USER` | Админ пользователь Grafana | admin |
| `GRAFANA_ADMIN_PASSWORD` | Пароль админа Grafana | admin |

## Разработка

### Структура проекта

```
ProxyTracker/
├── cmd/server/           # Точка входа приложения
├── internal/             # Внутренние пакеты
│   ├── config/          # Конфигурация
│   ├── domain/          # Доменные модели
│   ├── usecase/         # Бизнес-логика
│   ├── interface/       # HTTP и репозитории
│   └── infrastructure/  # Внешние зависимости
├── configs/             # Конфигурации сервисов
├── docs/               # Документация
├── docker-compose.yml
└── Dockerfile
```

### Запуск для разработки

1. Установите зависимости:
```bash
go mod download
```

2. Запустите только БД и мониторинг:
```bash
docker-compose up -d postgres prometheus grafana
```

3. Запустите приложение:
```bash
go run cmd/server/main.go
```

### Тестирование

```bash
go test ./...
```

## Логирование

Приложение записывает логи в два места:

1. **PostgreSQL** - полная информация о каждой сессии в таблице `sessions`
2. **Файл** - структурированные JSON логи в `/var/log/proxytracker.log`

### Структура сессии

```sql
CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    msg TEXT NOT NULL,                    -- Тело исходного запроса
    request_time TIMESTAMP NOT NULL,      -- Время получения запроса
    response TEXT,                        -- Ответ от целевого endpoint
    response_time TIMESTAMP,              -- Время получения ответа
    status INTEGER,                       -- HTTP статус ответа
    error TEXT,                           -- Ошибка если возникла
    duration_ms INTEGER,                  -- Время выполнения в миллисекундах
    target_url TEXT NOT NULL,             -- URL целевого endpoint
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

## API Endpoints

| Method | Path | Описание |
|--------|------|----------|
| POST | `/api/v1/proxy` | Проксирование запроса |
| GET | `/api/v1/health` | Проверка здоровья |
| GET | `/api/v1/stats` | Статистика (TODO) |
| GET | `/metrics` | Prometheus метрики |

## Troubleshooting

### Проблемы с подключением к базе данных

```bash
# Проверьте статус PostgreSQL
docker-compose logs postgres

# Проверьте подключение
docker-compose exec postgres psql -U postgres -d proxytracker -c "SELECT version();"
```

### Проблемы с метриками

```bash
# Проверьте Prometheus targets
curl http://localhost:9090/api/v1/targets

# Проверьте метрики приложения
curl http://localhost:8083/metrics
```

### Проблемы с логами

```bash
# Просмотр логов приложения
docker-compose logs proxytracker

# Просмотр файловых логов
docker-compose exec proxytracker cat /var/log/proxytracker.log
```

## Безопасность

- Приложение запускается под непривилегированным пользователем
- Нет аутентификации (согласно требованиям)
- HTTP only (согласно требованиям)
- Input validation для JSON запросов

## Производительность

- Connection pooling для PostgreSQL
- Graceful shutdown с завершением активных запросов
- Структурированное логирование для быстрого поиска
- Индексы в PostgreSQL для оптимизации запросов

## Лицензия

MIT License