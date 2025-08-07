# Инструкция по исправлению nginx proxy конфигурации

## Проблема
При отправке запроса на `https://proxy.symboltransport.com/api/v1/proxy` получалась ошибка:
- **Ответ сервера**: `{"error": "Internal server error"}`
- **Лог приложения**: `{"error":"Method Not Allowed","level":"error","msg":"Unhandled error in Fiber","time":"2025-08-07T10:56:13.995Z"}`

## Причина
В nginx конфигурации запросы проксировались без сохранения исходного URI:
```nginx
proxy_pass http://proxy;  # ❌ Неправильно - отправляет только "/"
```

Приложение ожидает запросы на `/api/v1/proxy`, но получало только `/`.

## Решение
Изменить nginx конфигурацию для сохранения исходного пути:
```nginx
proxy_pass http://proxy$request_uri;  # ✅ Правильно - сохраняет полный путь
```

## Инструкция по применению на продакшене

### 1. Обновить nginx конфигурацию
```bash
# Создать резервную копию
sudo cp /etc/nginx/sites-available/proxy.symboltransport.com /etc/nginx/sites-available/proxy.symboltransport.com.backup

# Редактировать конфигурацию
sudo nano /etc/nginx/sites-available/proxy.symboltransport.com
```

Найти секцию:
```nginx
location / {
    include    proxy_params;
    proxy_redirect    http:// $scheme://;
    proxy_pass        http://proxy;
    proxy_redirect http:// $scheme://;
}
```

Заменить на:
```nginx
location / {
    include    proxy_params;
    proxy_redirect    http:// $scheme://;
    proxy_pass        http://proxy$request_uri;
    proxy_redirect http:// $scheme://;
}
```

### 2. Проверить синтаксис nginx
```bash
sudo nginx -t
```

### 3. Перезагрузить nginx
```bash
sudo systemctl reload nginx
```

### 4. Протестировать исправление
```bash
# Использовать созданный тестовый скрипт
./test-nginx-proxy.sh

# Или вручную:
curl -X POST https://proxy.symboltransport.com/api/v1/proxy \
  -H "Content-Type: application/json" \
  -d '{"message": "test", "timestamp": "'$(date -u +%Y-%m-%dT%H:%M:%S.%3NZ)'"}'
```

### 5. Проверить логи
```bash
# Логи nginx
sudo tail -f /var/log/nginx/proxy.symboltransport.com.access.log
sudo tail -f /var/log/nginx/proxy.symboltransport.com.error.log

# Логи приложения
docker-compose logs -f proxytracker
```

## Ожидаемый результат
После исправления:
- ✅ Запросы на `/api/v1/proxy` будут работать
- ✅ HTTP статус: 200 OK  
- ✅ В логах приложения не будет ошибок "Method Not Allowed"
- ✅ API endpoint'ы будут доступны через nginx proxy

## Откат изменений (если нужен)
```bash
# Восстановить из резервной копии
sudo cp /etc/nginx/sites-available/proxy.symboltransport.com.backup /etc/nginx/sites-available/proxy.symboltransport.com
sudo nginx -t
sudo systemctl reload nginx
```

## Дополнительные эндпоинты для тестирования
```bash
# Health check
curl https://proxy.symboltransport.com/api/v1/health

# Метрики
curl https://proxy.symboltransport.com/metrics

# Статистика
curl https://proxy.symboltransport.com/api/v1/stats
```