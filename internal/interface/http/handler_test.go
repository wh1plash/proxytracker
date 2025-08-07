/**
 * @file: handler_test.go
 * @description: Unit тесты для HTTP handlers
 * @dependencies: testing, fiber, logrus, mocks
 * @created: 2024-01-15
 */

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"

	"github.com/proxytracker/app/internal/usecase/proxy"
)

// MockProxyService для тестирования
type MockProxyService struct {
	shouldError bool
	response    *proxy.ProxyResponse
}

func (m *MockProxyService) ProcessRequest(ctx context.Context, requestBody []byte) (*proxy.ProxyResponse, error) {
	if m.shouldError {
		return nil, errors.New("mock error")
	}
	return m.response, nil
}

func createTestApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})
	return app
}

func createTestLogger() *logrus.Logger {
	logger := logrus.New()
	logger.SetOutput(io.Discard) // Не выводим логи в тестах
	return logger
}

func TestProxyHandler_HandleProxyRequest_Success(t *testing.T) {
	// Настройка мока
	mockService := &MockProxyService{
		shouldError: false,
		response: &proxy.ProxyResponse{
			SessionID: "test-session-123",
			Response:  map[string]interface{}{"status": "success"},
			Status:    200,
			Duration:  150,
		},
	}
	
	handler := NewProxyHandler(mockService, createTestLogger())
	app := createTestApp()
	app.Post("/proxy", handler.HandleProxyRequest)
	
	// Подготовка запроса
	requestBody := map[string]interface{}{
		"terminalId": "12345",
		"amount":     100,
	}
	bodyBytes, _ := json.Marshal(requestBody)
	
	// Выполнение запроса
	req := httptest.NewRequest("POST", "/proxy", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	// Проверка ответа
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	
	var response proxy.ProxyResponse
	body, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	
	if response.SessionID != "test-session-123" {
		t.Errorf("Expected session ID test-session-123, got %s", response.SessionID)
	}
	
	if response.Status != 200 {
		t.Errorf("Expected status 200, got %d", response.Status)
	}
}

func TestProxyHandler_HandleProxyRequest_InvalidMethod(t *testing.T) {
	mockService := &MockProxyService{}
	handler := NewProxyHandler(mockService, createTestLogger())
	app := createTestApp()
	app.Get("/proxy", handler.HandleProxyRequest) // Используем GET вместо POST
	
	req := httptest.NewRequest("GET", "/proxy", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	if resp.StatusCode != fiber.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", resp.StatusCode)
	}
}

func TestProxyHandler_HandleProxyRequest_InvalidContentType(t *testing.T) {
	mockService := &MockProxyService{}
	handler := NewProxyHandler(mockService, createTestLogger())
	app := createTestApp()
	app.Post("/proxy", handler.HandleProxyRequest)
	
	req := httptest.NewRequest("POST", "/proxy", bytes.NewReader([]byte("test")))
	req.Header.Set("Content-Type", "text/plain") // Неправильный Content-Type
	
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestProxyHandler_HandleProxyRequest_EmptyBody(t *testing.T) {
	mockService := &MockProxyService{}
	handler := NewProxyHandler(mockService, createTestLogger())
	app := createTestApp()
	app.Post("/proxy", handler.HandleProxyRequest)
	
	req := httptest.NewRequest("POST", "/proxy", bytes.NewReader([]byte("")))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestProxyHandler_HandleProxyRequest_ServiceError(t *testing.T) {
	mockService := &MockProxyService{
		shouldError: true,
	}
	
	handler := NewProxyHandler(mockService, createTestLogger())
	app := createTestApp()
	app.Post("/proxy", handler.HandleProxyRequest)
	
	requestBody := map[string]interface{}{
		"terminalId": "12345",
		"amount":     100,
	}
	bodyBytes, _ := json.Marshal(requestBody)
	
	req := httptest.NewRequest("POST", "/proxy", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", resp.StatusCode)
	}
}

func TestProxyHandler_HealthCheck(t *testing.T) {
	mockService := &MockProxyService{}
	handler := NewProxyHandler(mockService, createTestLogger())
	app := createTestApp()
	app.Get("/health", handler.HealthCheck)
	
	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	
	var response map[string]interface{}
	body, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	
	if response["status"] != "healthy" {
		t.Errorf("Expected status healthy, got %v", response["status"])
	}
	
	if response["service"] != "ProxyTracker" {
		t.Errorf("Expected service ProxyTracker, got %v", response["service"])
	}
}

func TestProxyHandler_GetStats(t *testing.T) {
	mockService := &MockProxyService{}
	handler := NewProxyHandler(mockService, createTestLogger())
	app := createTestApp()
	app.Get("/stats", handler.GetStats)
	
	req := httptest.NewRequest("GET", "/stats", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	
	var response map[string]interface{}
	body, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	
	// Проверяем что есть какой-то ответ (пока что placeholder)
	if response["message"] == nil {
		t.Error("Expected message in stats response")
	}
}