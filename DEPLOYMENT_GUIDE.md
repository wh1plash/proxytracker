# 🚀 ProxyTracker Deployment Guide

## 📋 Оглавление

1. [Системные требования](#системные-требования)
2. [Подготовка к развертыванию](#подготовка-к-развертыванию)
3. [Development окружение](#development-окружение)
4. [Production развертывание](#production-развертывание)
5. [Monitoring и логирование](#monitoring-и-логирование)
6. [Backup и восстановление](#backup-и-восстановление)
7. [Troubleshooting](#troubleshooting)
8. [Безопасность](#безопасность)

---

## 🖥️ Системные требования

### Минимальные требования (Development)
- **RAM**: 2 GB
- **CPU**: 2 cores
- **Storage**: 5 GB свободного места
- **OS**: Ubuntu 20.04+, CentOS 7+, macOS 10.15+, Windows 10+

### Рекомендуемые требования (Production)
- **RAM**: 8 GB
- **CPU**: 4 cores
- **Storage**: 50 GB SSD
- **OS**: Ubuntu 22.04 LTS, CentOS Stream 9
- **Network**: 1 Gbps

### Необходимое ПО
```bash
# Docker & Docker Compose
docker --version  # >= 20.10.0
docker-compose --version  # >= 2.0.0

# Go (для разработки)
go version  # >= 1.21.0

# k6 (для нагрузочного тестирования)
k6 version  # >= 0.45.0
```

---

## 🛠️ Подготовка к развертыванию

### 1. Клонирование репозитория
```bash
git clone https://github.com/your-org/proxytracker.git
cd proxytracker
```

### 2. Настройка окружения
```bash
# Development
cp env_example .env
nano .env

# Production  
cp env_production .env
nano .env
```

### 3. Генерация секретов (КРИТИЧНО для Production)
```bash
# API ключ (32 символа)
export API_KEY=$(openssl rand -hex 16)

# Секрет Grafana (64 символа)
export GRAFANA_SECRET_KEY=$(openssl rand -hex 32)

# Пароль БД
export DB_PASSWORD=$(openssl rand -base64 32)

# Пароль администратора Grafana
export GRAFANA_ADMIN_PASSWORD=$(openssl rand -base64 16)

# Записываем в .env файл
echo "API_KEY=${API_KEY}" >> .env
echo "GRAFANA_SECRET_KEY=${GRAFANA_SECRET_KEY}" >> .env
echo "DB_PASSWORD=${DB_PASSWORD}" >> .env
echo "GRAFANA_ADMIN_PASSWORD=${GRAFANA_ADMIN_PASSWORD}" >> .env
```

---

## 🧪 Development окружение

### Быстрый старт
```bash
# 1. Запуск всех сервисов
docker-compose up -d

# 2. Проверка состояния
docker-compose ps

# 3. Просмотр логов
docker-compose logs -f proxytracker

# 4. Тестирование API
curl -X POST http://localhost:8083/api/v1/proxy \
  -H "Content-Type: application/json" \
  -d '{"test": "data"}'
```

### Полезные команды
```bash
# Пересборка приложения
docker-compose build proxytracker

# Остановка всех сервисов
docker-compose down

# Очистка данных (ОСТОРОЖНО!)
docker-compose down -v

# Просмотр использования ресурсов
docker stats

# Выполнение команд внутри контейнера
docker-compose exec proxytracker sh
```

### Доступные URL
- **API**: http://localhost:8083
- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090
- **Swagger UI**: http://localhost:8083/swagger (если настроен)

---

## 🏭 Production развертывание

### 1. Подготовка сервера
```bash
# Обновление системы
sudo apt update && sudo apt upgrade -y

# Установка Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER

# Установка Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Проверка
docker --version
docker-compose --version
```

### 2. Настройка SSL сертификатов
```bash
# Через Let's Encrypt (рекомендуется)
sudo apt install certbot
sudo certbot certonly --standalone -d api.your-domain.com -d monitoring.your-domain.com

# Копирование сертификатов
sudo cp /etc/letsencrypt/live/api.your-domain.com/fullchain.pem configs/ssl/
sudo cp /etc/letsencrypt/live/api.your-domain.com/privkey.pem configs/ssl/
sudo chmod 644 configs/ssl/fullchain.pem
sudo chmod 600 configs/ssl/privkey.pem
```

### 3. Настройка файрвола
```bash
# UFW (Ubuntu)
sudo ufw allow 22/tcp      # SSH
sudo ufw allow 80/tcp      # HTTP
sudo ufw allow 443/tcp     # HTTPS
sudo ufw enable

# Или iptables
sudo iptables -A INPUT -p tcp --dport 22 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 80 -j ACCEPT  
sudo iptables -A INPUT -p tcp --dport 443 -j ACCEPT
sudo iptables -A INPUT -j DROP
```

### 4. Развертывание Production
```bash
# Запуск Production конфигурации
docker-compose -f docker-compose.prod.yml up -d

# Проверка состояния
docker-compose -f docker-compose.prod.yml ps

# Проверка логов
docker-compose -f docker-compose.prod.yml logs -f

# Health check
curl -k https://api.your-domain.com/health
```

### 5. Настройка автозапуска
```bash
# Создание systemd сервиса
sudo tee /etc/systemd/system/proxytracker.service > /dev/null <<EOF
[Unit]
Description=ProxyTracker
Requires=docker.service
After=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
WorkingDirectory=/opt/proxytracker
ExecStart=/usr/local/bin/docker-compose -f docker-compose.prod.yml up -d
ExecStop=/usr/local/bin/docker-compose -f docker-compose.prod.yml down
TimeoutStartSec=0

[Install]
WantedBy=multi-user.target
EOF

# Активация сервиса
sudo systemctl enable proxytracker
sudo systemctl start proxytracker
sudo systemctl status proxytracker
```

---

## 📊 Monitoring и логирование

### Grafana настройка
1. Перейти на https://monitoring.your-domain.com
2. Войти с admin/[your_generated_password]
3. Импортировать дашборды из `configs/grafana/dashboards/`
4. Настроить алерты и уведомления

### Prometheus конфигурация
```yaml
# configs/prometheus.yml - добавить дополнительные targets
scrape_configs:
  - job_name: 'proxytracker'
    static_configs:
      - targets: ['proxytracker:8083']
    metrics_path: '/metrics'
    scrape_interval: 15s
  
  - job_name: 'node-exporter'
    static_configs:
      - targets: ['node-exporter:9100']
```

### Централизованное логирование
```bash
# Настройка log rotation
sudo tee /etc/logrotate.d/proxytracker > /dev/null <<EOF
/opt/proxytracker/logs/*.log {
    daily
    rotate 30
    compress
    delaycompress
    missingok
    create 644 root root
    postrotate
        docker-compose -f /opt/proxytracker/docker-compose.prod.yml restart proxytracker
    endscript
}
EOF
```

---

## 💾 Backup и восстановление

### Автоматический backup БД
```bash
# Создание backup скрипта
sudo tee /opt/proxytracker/backup.sh > /dev/null <<'EOF'
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/opt/backups/proxytracker"
mkdir -p $BACKUP_DIR

# Backup PostgreSQL
docker-compose -f /opt/proxytracker/docker-compose.prod.yml exec -T postgres \
  pg_dump -U postgres proxytracker | gzip > $BACKUP_DIR/postgres_$DATE.sql.gz

# Backup Grafana
docker-compose -f /opt/proxytracker/docker-compose.prod.yml exec -T grafana \
  tar czf - /var/lib/grafana > $BACKUP_DIR/grafana_$DATE.tar.gz

# Очистка старых backup'ов (старше 30 дней)
find $BACKUP_DIR -name "*.gz" -mtime +30 -delete

echo "Backup completed: $DATE"
EOF

chmod +x /opt/proxytracker/backup.sh

# Настройка cron задачи
(crontab -l 2>/dev/null; echo "0 2 * * * /opt/proxytracker/backup.sh") | crontab -
```

### Восстановление из backup
```bash
# Восстановление PostgreSQL
gunzip -c /opt/backups/proxytracker/postgres_YYYYMMDD_HHMMSS.sql.gz | \
  docker-compose -f docker-compose.prod.yml exec -T postgres \
  psql -U postgres -d proxytracker

# Восстановление Grafana
docker-compose -f docker-compose.prod.yml stop grafana
docker-compose -f docker-compose.prod.yml exec grafana \
  tar xzf - -C / < /opt/backups/proxytracker/grafana_YYYYMMDD_HHMMSS.tar.gz
docker-compose -f docker-compose.prod.yml start grafana
```

---

## 🐛 Troubleshooting

### Общие проблемы

#### 1. Контейнеры не запускаются
```bash
# Проверка логов
docker-compose logs

# Проверка ресурсов
docker system df
docker system prune -f

# Пересборка
docker-compose build --no-cache
```

#### 2. Ошибки подключения к БД
```bash
# Проверка состояния PostgreSQL
docker-compose exec postgres pg_isready -U postgres

# Просмотр логов БД
docker-compose logs postgres

# Проверка сетевого подключения
docker-compose exec proxytracker nc -zv postgres 5432
```

#### 3. Проблемы с SSL
```bash
# Проверка сертификатов
openssl x509 -in configs/ssl/fullchain.pem -text -noout

# Проверка статуса сервисов
docker-compose ps

# Перезагрузка сервисов
docker-compose restart proxytracker grafana
```

#### 4. Медленная работа
```bash
# Мониторинг ресурсов
docker stats

# Анализ производительности БД
docker-compose exec postgres psql -U postgres -d proxytracker -c "
SELECT query, mean_exec_time, calls 
FROM pg_stat_statements 
ORDER BY mean_exec_time DESC LIMIT 10;"

# Проверка сетевой задержки
docker-compose exec proxytracker ping -c 4 postgres
```

### Диагностические команды
```bash
# Проверка всей системы
curl -s http://localhost:8083/api/v1/health | jq .

# Проверка метрик
curl -s http://localhost:8083/metrics | grep proxytracker

# Тест производительности
k6 run load-testing/smoke-test.js

# Анализ логов
docker-compose logs --tail=100 -f proxytracker | grep ERROR
```

---

## 🔒 Безопасность

### Обязательные настройки
1. **Сменить все пароли по умолчанию**
2. **Настроить HTTPS с валидными сертификатами**
3. **Ограничить доступ к мониторингу по IP**
4. **Настроить файрвол**
5. **Регулярно обновлять Docker образы**

### Дополнительные меры
```bash
# Сканирование уязвимостей
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
  aquasec/trivy image proxytracker:latest

# Мониторинг файловой системы
sudo apt install aide
sudo aide --init
sudo mv /var/lib/aide/aide.db.new /var/lib/aide/aide.db

# Настройка fail2ban
sudo apt install fail2ban
sudo systemctl enable fail2ban
```

### Аудит безопасности
```bash
# Проверка открытых портов
nmap -sS localhost

# Анализ Docker конфигурации
docker run --rm -it --name docker-bench-security \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v /etc:/etc:ro \
  docker/docker-bench-security

# Проверка SSL конфигурации
testssl.sh https://api.your-domain.com
```

---

## 📈 Масштабирование

### Горизонтальное масштабирование
```yaml
# docker-compose.scale.yml
version: '3.8'
services:
  proxytracker:
    deploy:
      replicas: 3
  
  # Примечание: nginx больше не используется в проекте
  # Все сервисы доступны напрямую через свои порты
```

### Вертикальное масштабирование
```yaml
# Увеличение ресурсов в docker-compose.prod.yml
services:
  proxytracker:
    deploy:
      resources:
        limits:
          memory: 1G
          cpus: '2.0'
  
  postgres:
    deploy:
      resources:
        limits:
          memory: 2G
          cpus: '4.0'
```

---

## 📞 Поддержка

### Получение помощи
- **GitHub Issues**: https://github.com/your-org/proxytracker/issues
- **Documentation**: https://docs.proxytracker.com
- **Email**: support@proxytracker.com

### Полезные ресурсы
- [Docker Documentation](https://docs.docker.com/)
- [Prometheus Guide](https://prometheus.io/docs/)
- [Grafana Documentation](https://grafana.com/docs/)
- [PostgreSQL Manual](https://www.postgresql.org/docs/)

---

**Дата обновления**: 2024-01-15  
**Версия руководства**: 1.0.0  
**Совместимость**: ProxyTracker v1.0.0+