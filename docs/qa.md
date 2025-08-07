# Questions & Answers - ProxyTracker Architecture

## Критические вопросы требующие уточнения

### 1. Конфигурация целевых endpoint'ов
**Вопрос**: Как будут определяться целевые URL для проксирования?
- Статическая конфигурация в файле?
- Передача в заголовке или теле запроса?
- База данных с настройками маршрутизации?
- Динамическое определение по правилам?

**Влияние на архитектуру**: Влияет на дизайн ProxyService и конфигурационную систему

**Ответ**: URL для проксирования задается в .env файле. формат записи: REQUEST_URL, REQUEST_PORT, REQUEST_CONTEXT. Для разработки используй env_example как пример.

### 2. Аутентификация и авторизация
**Вопрос**: Нужна ли аутентификация для использования прокси-сервера?
- Публичный доступ?
- API ключи?
- JWT токены?
- Basic Auth?
- Integration с внешними системами аутентификации?

**Влияние на архитектуру**: Требует добавления middleware и системы управления доступом

**Ответ**: Нет

### 3. Обработка различных Content-Type
**Вопрос**: Какие типы данных должен поддерживать прокси?
- Только JSON?
- XML, form-data, файлы?
- Бинарные данные?
- Streaming данные?

**Влияние на архитектуру**: Влияет на парсинг запросов и логирование

**Ответ**: JSON
тело запроса должно иметь вид как в примере:

{
    "terminalId":"81525849",
    "amount":100,
    "dateTime":"2022-11-20T16:13:33+03:00",
    "async": true,
    "keyName": "KEY_1",
    "message": "WuYU6xTCo22GU6fw3kbHtM6H4do8zJDLPIgXJYB5v/LjAHwVDlSMYvgc4540q9sWwhhJPrF+xr9mACImNko1euFsFkvfCrvOhW5nl6HLVJ/4E5rHcCVA0O7hLROKxMbh8927pCm4RX862qN1nYuK+NehVDlYC4/OYp5RsWCwHoeSSt6lDCqK74m7wK1T3XNSHnwgbnbzhdnYU+Ac2h2H3Zf0/LxJICu1XgzzJYjwr8gdqr7Et9gCfwrmX4dOMJVsHl9CIwCyg5xnosY4r/tNPCCCgtpW6Ib7z3VbH8E21K08i+9GQ9Kb2VhtboqypIHt0tjn3Y/kfK9lZ4+oePZjKi1O7Cei4i8lGlaSo7oRUrZ1d5hA6tAE2yg+3CeE2TQDeBom3v25o6Hi6FNjtJJvDnx27v9QCZwiCkrZV/mkZeQ7hUlwS/xmvIzPCcvUJLhFk5IR9uUeb0wC1L3/KDM2ARjHwnVvCk3lvz1pSNPMdVNBFhcussxa8qeqQAjc5ewhKwbXTrx9pBEIa2/un5yC77OWDzoOR97AoGU+lkudaPVmq476rv0bTExG+D/Q+Ig/yv4+dQINiPa7DZ5PcjvWg45gLX2vOONkNCNQw+h/nKf4wavM2AZ++RVqI6oL8bGhZE/lF+MJq2RxpqeLiAZew3DrvZ9M9gb3OBRWgsrSLyM="
}

формат ответа

{
    "errCode": 0,
    "msg": null,
    "data": {
        "success": true,
        "code": "000",
        "description": "Tieto_Approved",
        "rrn": "914009544126",
        "pan": "480112***9371",
        "dublicated": false,
        "authTime": "2022-12-01T16:50:01+0300"
    }
}

### 4. Размер и лимиты запросов
**Вопрос**: Какие лимиты установить на размер запросов?
- Максимальный размер тела запроса?
- Timeout для внешних API?
- Rate limiting (запросов в секунду/минуту)?
- Memory limits для обработки?

**Влияние на архитектуру**: Критично для производительности и стабильности

**Ответ**: 
- Не ограниченый размер
- Timeout 30 сек

### 5. Retry логика и fault tolerance
**Вопрос**: Как обрабатывать сбои внешних API?
- Количество повторных попыток?
- Стратегия backoff (linear, exponential)?
- Circuit breaker для недоступных сервисов?
- Fallback механизмы?

**Влияние на архитектуру**: Требует сложной логики в ProxyService

**Ответ**: 
- Без повторов. Если произошел сбой - пишем в поле err ошибку

### 6. Логирование чувствительных данных
**Вопрос**: Как обрабатывать потенциально чувствительные данные?
- Маскирование паролей/токенов в логах?
- Полное логирование или только метаданные?
- GDPR compliance требования?
- Retention policy для логов?

**Влияние на архитектуру**: Требует системы фильтрации и очистки данных

**Ответ**: Без маскирования. Весь запрос

### 7. Monitoring и alerting
**Вопрос**: Какие алерты и уведомления нужны?
- Threshold для response time?
- Error rate когда срабатывают алерты?
- Каналы уведомлений (email, Slack, etc)?
- Dashboard'ы для разных типов пользователей?

**Влияние на архитектуру**: Влияет на конфигурацию Grafana и Alertmanager

**Ответ**: Пока что никаких

### 8. Масштабирование и deployment
**Вопрос**: Как планируется развертывание в продакшене?
- Single instance или cluster?
- Load balancing стратегия?
- Database scaling (read replicas, sharding)?
- Container orchestration (Kubernetes, Docker Swarm)?

**Влияние на архитектуру**: Критично для production готовности

**Ответ**: Single instance в docker-compose

### 9. Backup и disaster recovery
**Вопрос**: Требования к резервному копированию и восстановлению?
- Частота backup'ов БД?
- Log files backup стратегия?
- RTO/RPO требования?
- Cross-region replication?

**Влияние на архитектуру**: Влияет на инфраструктурные компоненты

**Ответ**: Без бекапов

### 10. Security requirements
**Вопрос**: Какие требования безопасности должны быть реализованы?
- HTTPS only или HTTP тоже допустим?
- Input validation и sanitization уровень?
- Audit logging требования?
- Penetration testing планируется?
- Compliance стандарты (SOC2, ISO27001)?

**Влияние на архитектуру**: Может потребовать дополнительных middleware и компонентов

**Ответ**: HTTP

---

## Технические вопросы для оптимизации

### 11. Database optimization
**Вопрос**: Оптимизация базы данных для высоких нагрузок?
- Партиционирование таблицы sessions по времени?
- Индексы для частых запросов?
- Archival стратегия для старых данных?
- Connection pooling настройки?

**Ответ**: Без оптимизации

### 12. Caching strategy
**Вопрос**: Нужно ли кэширование и какого типа?
- Response caching для повторяющихся запросов?
- Configuration caching?
- Redis или in-memory cache?
- Cache invalidation стратегия?

**Ответ**: Нет

### 13. Logging performance
**Вопрос**: Как оптимизировать производительность логирования?
- Асинхронное логирование через каналы?
- Batch inserts в БД?
- Буферизация логов?
- Separate logging service?

**Ответ**: Синхронное логирование для простоты
- Простое последовательное логирование в БД и файл
- Без асинхронных механизмов для минимизации сложности
- Batch inserts не используем

### 14. Metrics granularity
**Вопрос**: Какой уровень детализации нужен для метрик?
- Per-endpoint метрики?
- По статус кодам?
- Geographic metrics?
- User-agent analysis?

**Ответ**: Базовые метрики
- Общее время выполнения запросов
- Счетчик успешных/неуспешных запросов  
- HTTP статус коды (200, 4xx, 5xx)
- Без geographic и user-agent анализа

---

## Интеграционные вопросы

### 15. External API compatibility
**Вопрос**: Совместимость с различными внешними API?
- Поддержка различных схем аутентификации внешних API?
- Headers forwarding/modification?
- Response transformation нужен?
- Version handling для API?

**Ответ**: Простая передача без трансформации
- Прямая передача всех headers от клиента к целевому API
- Без аутентификации на стороне прокси (целевой API сам обрабатывает auth)
- Без трансформации запросов/ответов
- Один фиксированный endpoint из конфигурации

### 16. Monitoring integration
**Вопрос**: Интеграция с существующими системами мониторинга?
- Push vs Pull метрики?
- Custom metric formats?
- Integration с Datadog, New Relic, etc?
- OpenTelemetry support?

**Ответ**: Стандартный Prometheus/Grafana стек
- Pull модель метрик через Prometheus
- Стандартный формат Prometheus метрик
- Без интеграции с внешними системами мониторинга
- Без OpenTelemetry, только базовые метрики

### 17. DevOps и CI/CD
**Вопрос**: Требования к development workflow?
- Automated testing в CI?
- Blue-green или rolling deployments?
- Feature flags нужны?
- Environment управление (dev/staging/prod)?

**Ответ**: Простой подход без CI/CD
- Ручной запуск тестов разработчиком
- Простой docker-compose up для деплоя
- Без feature flags
- Одно окружение для разработки и тестирования

---

## Предлагаемые подходы к решению

### Конфигурация endpoints
**Рекомендация**: Hybrid подход
- Базовая конфигурация в YAML файле
- Возможность override через environment variables
- Runtime конфигурация через Admin API

### Аутентификация
**Рекомендация**: Многоуровневая система
- API ключи для базового доступа
- Rate limiting по ключам
- Optional JWT для более сложных сценариев

### Content-Type support
**Рекомендация**: Начать с JSON, расширять по необходимости
- Первичная поддержка application/json
- Архитектура готова к расширению для других типов

### Размеры и лимиты
**Рекомендация**: Консервативные начальные значения
- 10MB максимальный размер запроса
- 30s timeout для внешних API
- 100 RPS rate limit per API key

---

**Статус**: ✅ Все вопросы отвечены  
**Приоритет**: Готов к началу разработки  
**Дата создания**: 2024-01-15  
**Дата завершения**: 2024-01-15