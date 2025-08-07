/**
 * @file: main.go
 * @description: Точка входа в приложение ProxyTracker
 * @dependencies: все внутренние пакеты приложения
 * @created: 2024-01-15
 */

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/proxytracker/app/internal/config"
	"github.com/proxytracker/app/internal/infrastructure/database"
	"github.com/proxytracker/app/internal/infrastructure/logger"
	"github.com/proxytracker/app/internal/infrastructure/metrics"
	httpHandler "github.com/proxytracker/app/internal/interface/http"
	"github.com/proxytracker/app/internal/interface/repository/postgres"
	"github.com/proxytracker/app/internal/usecase/proxy"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Инициализируем логгер
	appLogger, err := logger.NewLogger(&cfg.Logging)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	appLogger.Info("Starting ProxyTracker application")

	// Подключаемся к базе данных
	db, err := database.NewPostgresConnection(&cfg.Database)
	if err != nil {
		appLogger.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	appLogger.Info("Successfully connected to PostgreSQL database")

	// Выполняем миграции
	if err := database.RunMigrations(db); err != nil {
		appLogger.WithError(err).Fatal("Failed to run database migrations")
	}

	appLogger.Info("Database migrations completed successfully")

	// Инициализируем репозитории
	sessionRepo := postgres.NewSessionRepository(db)

	// Инициализируем метрики
	prometheusMetrics := metrics.NewPrometheusMetrics()
	prometheusMetrics.InitializeHealthChecks()

	// Устанавливаем начальные статусы здоровья
	prometheusMetrics.SetHealthStatus("database", true)
	prometheusMetrics.SetHealthStatus("application", true)

	// Инициализируем метрику success rate (за последние 30 минут)
	if successRate, err := sessionRepo.GetRecentSuccessRate(context.Background(), 30); err == nil {
		prometheusMetrics.SetRequestSuccessRate(successRate)
		appLogger.WithField("success_rate", successRate).Info("Initialized request success rate metric")
	} else {
		appLogger.WithError(err).Warn("Failed to initialize success rate metric")
		// Устанавливаем 100% как начальное значение, если нет данных
		prometheusMetrics.SetRequestSuccessRate(100.0)
	}

	// Инициализируем сервисы
	proxyService := proxy.NewProxyService(sessionRepo, cfg, appLogger, prometheusMetrics)

	// Инициализируем HTTP обработчики
	handler := httpHandler.NewProxyHandler(proxyService, appLogger)

	// Создаем Fiber приложение
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			appLogger.WithError(err).Error("Unhandled error in Fiber")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal server error",
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New())

	// API маршруты
	api := app.Group("/api/v1")
	api.Post("/proxy", handler.HandleProxyRequest)
	api.Get("/health", handler.HealthCheck)
	api.Get("/stats", handler.GetStats)

	// Prometheus метрики endpoint
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	// Запускаем периодическое обновление метрик success rate
	stopMetrics := make(chan struct{})
	go func() {
		ticker := time.NewTicker(30 * time.Second) // Обновляем каждые 30 секунд
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// Обновляем success rate за последние 30 минут
				if successRate, err := sessionRepo.GetRecentSuccessRate(context.Background(), 30); err == nil {
					prometheusMetrics.SetRequestSuccessRate(successRate)
				} else {
					appLogger.WithError(err).Warn("Failed to update success rate metric")
				}
			case <-stopMetrics:
				return
			}
		}
	}()

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		appLogger.Info("Gracefully shutting down...")
		close(stopMetrics) // Останавливаем обновление метрик
		app.Shutdown()
	}()

	// Запускаем сервер
	serverAddr := cfg.Server.Host + ":" + cfg.Server.Port
	appLogger.WithField("address", serverAddr).Info("Starting HTTP server")

	if err := app.Listen(serverAddr); err != nil {
		appLogger.WithError(err).Fatal("Failed to start server")
	}

	appLogger.Info("ProxyTracker application stopped")
}
