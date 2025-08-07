# ProxyTracker - Быстрый старт

## 🚀 Запуск проекта

### 1. Настройка конфигурации
```bash
# Копируем пример конфигурации
cp env_example .env

# Редактируем конфигурацию (обязательно установите ваш API endpoint)
nano .env
```

**Важные переменные для настройки:**
- `REQUEST_URL` - URL целевого API (обязательно)
- `REQUEST_PORT` - порт целевого API
- `REQUEST_CONTEXT` - путь к endpoint
- `SERVER_PORT` - порт ProxyTracker сервера
- `GRAFANA_ADMIN_PASSWORD` - пароль для Grafana

### 2. Запуск всех сервисов
```bash
# Запускаем все контейнеры
docker-compose up -d

# Проверяем статус
docker-compose ps
```

### 3. Проверка работоспособности
```bash
# Health check
curl http://localhost:8083/api/v1/health

# Prometheus метрики
curl http://localhost:8083/metrics
```

### 4. Тестовый запрос
```bash
curl -X POST http://localhost:8083/api/v1/proxy \
  -H "Content-Type: application/json" \
  -d '{
    "terminalId": "81525849",
    "amount": 100,
    "dateTime": "2022-11-20T16:13:33+03:00",
    "async": true,
    "keyName": "KEY_1",
    "message": "test_message_from_proxytracker"
  }'
```

## 📊 Мониторинг

- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090
- **API**: http://localhost:8083

## 🔧 Отладка

### Логи приложения
```bash
docker-compose logs -f proxytracker
```

### Логи PostgreSQL
```bash
docker-compose logs -f postgres
```

### Проверка БД
```bash
docker-compose exec postgres psql -U postgres -d proxytracker -c "SELECT * FROM sessions LIMIT 5;"
```

## 🛑 Остановка
```bash
docker-compose down
```

## ⚠️ Важные заметки

1. **Обязательно настройте** `REQUEST_URL` в `.env` файле
2. **Первый запуск** может занять время на скачивание образов
3. **Порты**: убедитесь что порты 8083, 3000, 9090, 5432 свободны
4. **Данные сохраняются** в Docker volumes между перезапусками