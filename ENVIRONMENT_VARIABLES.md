# Переменные окружения ProxyTracker

## 📋 Обзор

Все настройки ProxyTracker настраиваются через переменные окружения. Docker-compose автоматически читает их из `.env` файла.

## 🔧 Основные переменные

### Сервер приложения
```bash
SERVER_HOST=0.0.0.0          # Хост для привязки сервера
SERVER_PORT=8083             # Порт HTTP сервера
```

### Целевой API (обязательные)
```bash
REQUEST_URL=https://api.example.com    # URL целевого API
REQUEST_PORT=443                       # Порт целевого API
REQUEST_CONTEXT=/api/v1/endpoint       # Путь к endpoint
REQUEST_TIMEOUT=30s                    # Timeout запроса
```

### База данных PostgreSQL
```bash
DB_HOST=postgres             # Хост БД (в Docker это имя сервиса)
DB_PORT=5432                # Порт PostgreSQL
DB_NAME=proxytracker        # Имя базы данных
DB_USER=postgres            # Пользователь БД
DB_PASSWORD=password        # Пароль БД
DB_SSL_MODE=disable         # Режим SSL
```

### Логирование
```bash
LOG_LEVEL=info                           # Уровень логов (debug,info,warn,error)
LOG_FILE_PATH=/var/log/proxytracker.log  # Путь к лог файлу
LOG_MAX_SIZE=100                         # Максимальный размер лога (MB)
LOG_MAX_BACKUPS=3                        # Количество архивных логов
```

### Мониторинг
```bash
PROMETHEUS_PORT=9090         # Порт Prometheus
METRICS_PATH=/metrics        # Путь к метрикам
```

### Grafana
```bash
GRAFANA_PORT=3000                # Порт Grafana
GRAFANA_ADMIN_USER=admin         # Админ пользователь
GRAFANA_ADMIN_PASSWORD=admin     # Пароль админа
GRAFANA_ALLOW_SIGN_UP=false      # Разрешить регистрацию
```

## 🚀 Быстрая настройка

### 1. Копируйте пример конфигурации
```bash
cp env_example .env
```

### 2. Отредактируйте .env файл
```bash
nano .env
```

**Обязательно измените:**
- `REQUEST_URL` - ваш целевой API
- `GRAFANA_ADMIN_PASSWORD` - безопасный пароль
- `DB_PASSWORD` - пароль базы данных

### 3. Запустите с вашими настройками
```bash
docker-compose up -d
```

## 📊 Примеры конфигурации

### Разработка (localhost)
```bash
SERVER_PORT=8083
REQUEST_URL=http://localhost:3001
GRAFANA_PORT=3000
LOG_LEVEL=debug
```

### Продакшн
```bash
SERVER_PORT=80
REQUEST_URL=https://production-api.company.com
GRAFANA_PORT=3000
GRAFANA_ADMIN_PASSWORD=strong_password_here
LOG_LEVEL=info
DB_PASSWORD=secure_db_password
```

### Тестирование
```bash
SERVER_PORT=8084
REQUEST_URL=https://httpbin.org
REQUEST_CONTEXT=/post
GRAFANA_PORT=3001
LOG_LEVEL=debug
```

## 🔒 Безопасность

### Чувствительные переменные
Обязательно измените в продакшене:
- `DB_PASSWORD`
- `GRAFANA_ADMIN_PASSWORD`

### .env файл
- ✅ Включен в `.gitignore`
- ✅ Не попадает в Git репозиторий
- ✅ Индивидуален для каждого окружения

## 🐳 Docker Compose Features

### Fallback значения
Используется синтаксис `${VAR:-default}`:
```yaml
ports:
  - "${SERVER_PORT:-8083}:${SERVER_PORT:-8083}"
```

### Автоматическое чтение .env
Docker Compose автоматически читает `.env` файл из текущей директории.

### Проверка конфигурации
```bash
# Посмотреть итоговую конфигурацию
docker-compose config

# Проверить с другими переменными
SERVER_PORT=9000 docker-compose config
```

## 🔍 Отладка

### Проверка переменных
```bash
# В контейнере приложения
docker-compose exec proxytracker env | grep -E "(SERVER|REQUEST|DB)_"

# Локально
echo $REQUEST_URL
```

### Логи переменных
При запуске приложение логирует загруженную конфигурацию (без паролей).

---

**Последнее обновление**: 2024-01-15