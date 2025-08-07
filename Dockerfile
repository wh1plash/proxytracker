# Используем официальный образ Go как базовый
FROM golang:1.24-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go mod файлы
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/server/main.go

# Создаем финальный образ
FROM alpine:latest

# Устанавливаем ca-certificates для HTTPS запросов
RUN apk --no-cache add ca-certificates

# Создаем пользователя для безопасности
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Создаем директории для приложения и логов
RUN mkdir -p /app /var/log && \
    chown -R appuser:appgroup /app /var/log

WORKDIR /app

# Копируем бинарный файл из builder образа
COPY --from=builder /app/main .

# Копируем пример конфигурации
COPY --from=builder /app/.env .

# Меняем владельца файлов и делаем файл исполняемым
RUN chmod +x main && chown -R appuser:appgroup /app

# Переключаемся на непривилегированного пользователя
USER appuser

# Открываем порт 8083
EXPOSE 8083

# Запускаем приложение
CMD ["./main"]