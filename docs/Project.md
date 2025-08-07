# ProxyTracker - HTTP Proxy Server с мониторингом

## Описание проекта

ProxyTracker - это высокопроизводительный HTTP-сервер-прокси, разработанный на языке Go с использованием принципов SOLID и Clean Code. Основная задача системы - принимать HTTP POST запросы, проксировать их на целевые endpoint'ы, логировать все взаимодействия в базу данных и файлы, а также обеспечивать мониторинг производительности через Prometheus и Grafana.

## Цели проекта

### Основные цели
- Создание надежного HTTP прокси-сервера с высокой производительностью
- Обеспечение полного логирования всех операций
- Мониторинг производительности в реальном времени
- Масштабируемая архитектура с возможностью горизонтального расширения

### Бизнес-цели
- Отслеживание производительности внешних API
- Централизованное логирование HTTP-взаимодействий
- Анализ времени ответа внешних сервисов
- Обеспечение надежности интеграций

## Архитектура системы

### Общая схема архитектуры

```mermaid
graph TB
    Client[HTTP Client] --> Proxy[ProxyTracker Server]
    Proxy --> Target[Target Endpoint]
    Proxy --> DB[(PostgreSQL)]
    Proxy --> LogFile[Log Files]
    Proxy --> Prometheus[Prometheus]
    Prometheus --> Grafana[Grafana Dashboard]
    
    subgraph "ProxyTracker Components"
        Handler[HTTP Handler]
        Service[Proxy Service]
        Repository[Database Repository]
        Logger[Logger Service]
        Metrics[Metrics Service]
    end
    
    Handler --> Service
    Service --> Repository
    Service --> Logger
    Service --> Metrics
```

### Принципы архитектуры

#### SOLID принципы
1. **Single Responsibility** - каждый компонент отвечает за одну функцию
2. **Open/Closed** - расширение без модификации существующего кода
3. **Liskov Substitution** - интерфейсы для замещения реализаций
4. **Interface Segregation** - минимальные специфичные интерфейсы
5. **Dependency Inversion** - зависимость от абстракций, не от конкретных реализаций

#### Clean Architecture
```
┌─────────────────────────────────────┐
│            Web Layer                │
│        (HTTP Handlers)              │
├─────────────────────────────────────┤
│          Use Cases Layer            │
│       (Business Logic)              │
├─────────────────────────────────────┤
│         Interface Layer             │
│      (Repository Interfaces)       │
├─────────────────────────────────────┤
│        Infrastructure Layer        │
│  (Database, Logging, External API) │
└─────────────────────────────────────┘
```

## Технологический стек

### Основные технологии
- **Language**: Go 1.21+
- **Web Framework**: Fiber v2 (высокопроизводительный HTTP framework)
- **Database**: PostgreSQL 15+ (надежность и производительность)
- **Monitoring**: Prometheus + Grafana
- **Containerization**: Docker + Docker Compose

### Библиотеки и зависимости
```go
// Core dependencies
github.com/gofiber/fiber/v2
github.com/lib/pq
github.com/prometheus/client_golang

// Logging
github.com/sirupsen/logrus

// Configuration
github.com/spf13/viper

// Testing
github.com/stretchr/testify
```

## Структура проекта

```
ProxyTracker/
├── cmd/
│   └── server/
│       └── main.go                 # Точка входа приложения
├── internal/
│   ├── config/
│   │   └── config.go              # Конфигурация приложения
│   ├── domain/
│   │   ├── entity/
│   │   │   └── session.go         # Доменная модель сессии
│   │   └── repository/
│   │       └── session.go         # Интерфейс репозитория
│   ├── usecase/
│   │   └── proxy/
│   │       └── service.go         # Бизнес-логика прокси
│   ├── interface/
│   │   ├── http/
│   │   │   └── handler.go         # HTTP обработчики
│   │   └── repository/
│   │       └── postgres/
│   │           └── session.go     # Реализация БД репозитория
│   └── infrastructure/
│       ├── database/
│       │   └── postgres.go        # Подключение к БД
│       ├── logger/
│       │   └── logger.go          # Система логирования
│       └── metrics/
│           └── prometheus.go      # Метрики Prometheus
├── migrations/
│   └── 001_create_sessions.sql    # Миграции БД
├── configs/
│   └── config.yaml                # Файл конфигурации
├── docker-compose.yml             # Оркестрация контейнеров
├── Dockerfile                     # Образ приложения
├── docs/                          # Документация проекта
└── README.md                      # Базовое описание
```

## Компоненты системы

### 1. HTTP Handler Layer
**Ответственность**: Обработка входящих HTTP запросов
```go
type ProxyHandler interface {
    HandleProxyRequest(c *fiber.Ctx) error
    HealthCheck(c *fiber.Ctx) error
}
```

### 2. Use Case Layer (Business Logic)
**Ответственность**: Основная бизнес-логика проксирования
```go
type ProxyService interface {
    ProcessRequest(ctx context.Context, request ProxyRequest) (*ProxyResponse, error)
}
```

### 3. Repository Layer
**Ответственность**: Работа с хранилищем данных
```go
type SessionRepository interface {
    Create(ctx context.Context, session *Session) error
    Update(ctx context.Context, session *Session) error
    GetByID(ctx context.Context, id string) (*Session, error)
}
```

### 4. Infrastructure Layer
**Компоненты**:
- Database connection и миграции
- Файловое логирование
- Метрики Prometheus
- HTTP клиент для внешних запросов

## Модель данных

### Таблица sessions
```sql
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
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

CREATE INDEX idx_sessions_request_time ON sessions(request_time);
CREATE INDEX idx_sessions_status ON sessions(status);
CREATE INDEX idx_sessions_duration ON sessions(duration_ms);
```

## Логирование

### 1. Database Logging
- Полное сохранение каждой сессии в таблице `sessions`
- Структурированные данные для аналитики
- Индексы для быстрого поиска

### 2. File Logging
```json
{
  "timestamp": "2024-01-15T10:30:45Z",
  "session_id": "uuid-here",
  "request_body": "...",
  "response_body": "...", 
  "duration_ms": 150,
  "status": 200,
  "target_url": "https://api.example.com/endpoint"
}
```

### 3. Prometheus Metrics
```go
// Основные метрики
proxy_request_duration_seconds    // Гистограмма времени выполнения
proxy_requests_total             // Счетчик общего количества запросов  
proxy_requests_errors_total      // Счетчик ошибок
proxy_target_response_time       // Время ответа целевого сервиса
```

## Мониторинг и алертинг

### Grafana Dashboard
1. **Request Performance Panel**
   - Среднее время ответа
   - P95/P99 перцентили
   - Throughput (запросов в секунду)

2. **Error Monitoring Panel**
   - Процент ошибок
   - Типы ошибок по статус кодам
   - Таймауты и сбои соединения

3. **Target Endpoints Panel**
   - Производительность по endpoint'ам
   - Availability каждого сервиса

## Конфигурация

### Переменные окружения
```yaml
server:
  port: 8083
  host: "0.0.0.0"
  timeout: 30s

database:
  host: "postgres"
  port: 5432
  name: "proxytracker"
  user: "postgres"
  password: "password"
  ssl_mode: "disable"

logging:
  level: "info"
  file_path: "/var/log/proxytracker.log"
  max_size: 100  # MB
  max_backups: 3

metrics:
  prometheus_port: 9090
  metrics_path: "/metrics"

proxy:
  timeout: 30s
  max_retries: 3
  retry_delay: 1s
```

## Этапы разработки

### Фаза 1: Базовая инфраструктура (1-2 недели)
1. Настройка проекта и структуры
2. Подключение к PostgreSQL
3. Базовый HTTP сервер на Fiber
4. Docker-compose конфигурация

### Фаза 2: Основная функциональность (2-3 недели)
1. Реализация прокси логики
2. Логирование в БД и файлы
3. Обработка ошибок и таймаутов
4. Unit тесты

### Фаза 3: Мониторинг (1-2 недели)
1. Интеграция с Prometheus
2. Настройка Grafana dashboard'ов
3. Алертинг и уведомления

### Фаза 4: Оптимизация и деплой (1 неделя)
1. Performance тестирование
2. Оптимизация производительности
3. Production готовность
4. CI/CD pipeline

## Стандарты разработки

### Code Style
- Использование `gofmt` и `golint`
- Naming conventions согласно Go standards
- Обязательная документация для публичных функций
- 80% покрытие тестами

### Git Flow
- Feature branches для новых функций
- Pull requests с обязательным review
- Conventional commits для понятной истории
- Semantic versioning для релизов

### Testing Strategy
- Unit тесты для всех слоев
- Integration тесты для database layer
- End-to-end тесты для API
- Performance тесты для проверки нагрузки

## Безопасность

### Меры безопасности
1. **Input Validation**: Валидация всех входящих данных
2. **Rate Limiting**: Ограничение количества запросов
3. **HTTPS**: Шифрование трафика
4. **Authentication**: Базовая аутентификация для метрик
5. **Logging**: Аудит всех операций без логирования чувствительных данных

### Compliance
- Соответствие GDPR (минимизация данных)
- Ротация логов для управления объемом данных
- Шифрование чувствительных данных в БД

## Масштабирование

### Горизонтальное масштабирование
- Stateless архитектура для легкого масштабирования
- Load balancer перед несколькими инстансами
- Connection pooling для БД

### Вертикальное масштабирование
- Конфигурируемые пулы соединений
- Batch processing для логирования
- Кэширование для часто используемых данных

## Поддержка и эксплуатация

### Мониторинг в продакшене
- Health checks для всех компонентов
- Автоматические алерты при превышении SLA
- Централизованное логирование

### Backup и Recovery
- Ежедневный backup PostgreSQL
- Ротация архивов логов
- Disaster recovery план

---

**Дата создания**: 2024-01-15  
**Версия**: 1.0  
**Ответственный архитектор**: AI Assistant  
**Статус**: В разработке