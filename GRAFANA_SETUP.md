# Настройка мониторинга ProxyTracker в Grafana

## 🔐 Доступ к Grafana

1. **URL**: http://localhost:3000
2. **Логин**: admin
3. **Пароль**: admin (изменить при первом входе)

## 📊 Дашборды

### 1. Базовый дашборд (уже настроен)
- **Файл**: `configs/grafana/dashboards/proxytracker.json`
- **Основные метрики**: запросы, ошибки, время ответа

### 2. Продвинутый дашборд (новый) 
- **Файл**: `configs/grafana/dashboards/proxytracker-advanced.json`
- **UID**: `proxytracker-advanced`

#### Включенные панели:
1. **Request Rate** - Частота запросов в секунду
2. **Error Rate** - Частота ошибок с цветными порогами
3. **Average Response Time** - Среднее время ответа
4. **System Health** - Статус компонентов (DB, API, App)
5. **Request Duration Distribution** - Процентили времени ответа
6. **Target API Status Codes** - Распределение статус-кодов
7. **Request and Response Sizes** - Размеры запросов и ответов
8. **Database Sessions** - Количество сессий в БД
9. **Error Types Distribution** - Типы ошибок

## 🚨 Настройка алертов

### 1. Алерт на высокий Error Rate
```yaml
- alert: ProxyTrackerHighErrorRate
  expr: rate(proxytracker_error_requests_total[5m]) > 0.1
  for: 2m
  labels:
    severity: warning
  annotations:
    summary: "High error rate in ProxyTracker"
    description: "Error rate is {{ $value }} errors/sec for more than 2 minutes"
```

### 2. Алерт на медленные запросы
```yaml
- alert: ProxyTrackerSlowRequests
  expr: histogram_quantile(0.95, rate(proxytracker_request_duration_seconds_bucket[5m])) > 5
  for: 1m
  labels:
    severity: critical
  annotations:
    summary: "Slow requests in ProxyTracker"
    description: "95th percentile latency is {{ $value }}s"
```

### 3. Алерт на недоступность компонентов
```yaml
- alert: ProxyTrackerComponentDown
  expr: proxytracker_health_status < 1
  for: 30s
  labels:
    severity: critical
  annotations:
    summary: "ProxyTracker component is down"
    description: "Component {{ $labels.component }} is unhealthy"
```

## 📈 Доступные метрики

### Основные метрики запросов:
- `proxytracker_total_requests` - Общее количество запросов
- `proxytracker_error_requests_total` - Количество ошибок
- `proxytracker_request_duration_seconds` - Время выполнения запросов

### Метрики размеров:
- `proxytracker_request_size_bytes` - Размер запросов
- `proxytracker_response_size_bytes` - Размер ответов

### Метрики целевого API:
- `proxytracker_target_api_responses_total` - Статусы от целевого API

### Метрики здоровья:
- `proxytracker_health_status` - Статус компонентов (1=здоров, 0=нездоров)
- `proxytracker_sessions_in_database_total` - Сессии в БД

## 🔧 Полезные PromQL запросы

### Процентили времени ответа:
```promql
histogram_quantile(0.95, rate(proxytracker_request_duration_seconds_bucket[5m]))
```

### Частота запросов по статусу:
```promql
sum(rate(proxytracker_total_requests[5m])) by (status)
```

### Топ статус-кодов от API:
```promql
topk(5, proxytracker_target_api_responses_total)
```

### Средний размер ответа:
```promql
rate(proxytracker_response_size_bytes_sum[5m]) / rate(proxytracker_response_size_bytes_count[5m])
```

## 📋 Инструкция по импорту дашборда

1. Зайти в Grafana (http://localhost:3000)
2. Перейти в **+ → Import**
3. Загрузить файл `proxytracker-advanced.json` или скопировать JSON
4. Выбрать Prometheus data source
5. Сохранить дашборд

## 🎯 Рекомендуемые пороги для алертов

- **Error Rate**: > 0.1 (10% ошибок)
- **Response Time P95**: > 5s
- **Response Time P99**: > 10s  
- **Health Status**: < 1 (любой компонент нездоров)

## 🔄 Автообновление

- **Дашборд**: обновляется каждые 30 секунд
- **Метрики**: собираются каждые 15 секунд в Prometheus
- **Alerts**: проверяются каждую минуту

---

## 📝 Примечания

- Все метрики автоматически добавляют лейблы для фильтрации
- Дашборд поддерживает drill-down для детального анализа
- Grafana автоматически подключается к Prometheus через Docker сеть
- Данные сохраняются в Docker volumes для персистентности