/**
 * @file: handler.go
 * @description: HTTP обработчики для Fiber приложения
 * @dependencies: fiber, proxy usecase, logger
 * @created: 2024-01-15
 */

package http

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"

	"github.com/proxytracker/app/internal/usecase/proxy"
)

// ProxyHandler обработчик HTTP запросов
type ProxyHandler struct {
	proxyService proxy.ProxyService
	logger       *logrus.Logger
}

// NewProxyHandler создает новый экземпляр обработчика
func NewProxyHandler(proxyService proxy.ProxyService, logger *logrus.Logger) *ProxyHandler {
	return &ProxyHandler{
		proxyService: proxyService,
		logger:       logger,
	}
}

// HandleProxyRequest обрабатывает входящий POST запрос для проксирования
func (h *ProxyHandler) HandleProxyRequest(c *fiber.Ctx) error {
	fmt.Printf("[[[[[[[[]]]]]]]")
	// Логируем входящий запрос
	h.logger.WithFields(logrus.Fields{
		"method":     c.Method(),
		"path":       c.Path(),
		"ip":         c.IP(),
		"user_agent": c.Get("User-Agent"),
	}).Info("Received proxy request")

	// Проверяем что это POST запрос
	if c.Method() != "POST" {
		h.logger.WithField("method", c.Method()).Warn("Invalid HTTP method")
		return c.Status(fiber.StatusMethodNotAllowed).JSON(fiber.Map{
			"error": "Only POST method is allowed",
		})
	}

	// Проверяем Content-Type
	if c.Get("Content-Type") != "application/json" {
		h.logger.WithField("content_type", c.Get("Content-Type")).Warn("Invalid content type")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Content-Type must be application/json",
		})
	}

	// Получаем тело запроса
	requestBody := c.Body()
	if len(requestBody) == 0 {
		h.logger.Warn("Empty request body")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Request body is required",
		})
	}

	fmt.Printf("Request body: %+v", requestBody)

	// Обрабатываем запрос через прокси сервис
	response, err := h.proxyService.ProcessRequest(c.Context(), requestBody)
	if err != nil {
		h.logger.WithError(err).Error("Failed to process proxy request")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal server error",
			"details": err.Error(),
		})
	}

	// Возвращаем успешный ответ
	return c.Status(fiber.StatusOK).JSON(response)
}

// HealthCheck проверка состояния сервиса
func (h *ProxyHandler) HealthCheck(c *fiber.Ctx) error {
	fmt.Printf("[[[[[[[[]]]]]]]")
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "healthy",
		"service": "ProxyTracker",
		"version": "1.0.0",
	})
}

// GetStats возвращает статистику по запросам
func (h *ProxyHandler) GetStats(c *fiber.Ctx) error {
	// TODO: Реализовать получение статистики через репозиторий
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Stats endpoint - to be implemented",
	})
}
