/**
 * @file: service.go
 * @description: Основная бизнес-логика проксирования запросов
 * @dependencies: entity, repository, config, logger, metrics
 * @created: 2024-01-15
 */

package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/proxytracker/app/internal/config"
	"github.com/proxytracker/app/internal/domain/entity"
	"github.com/proxytracker/app/internal/domain/repository"
)

// ProxyService интерфейс для сервиса проксирования
type ProxyService interface {
	ProcessRequest(ctx context.Context, requestBody []byte) (*ProxyResponse, error)
}

// ProxyResponse ответ от прокси сервиса
type ProxyResponse struct {
	SessionID string      `json:"session_id"`
	Response  interface{} `json:"response"`
	Status    int         `json:"status"`
	Duration  int64       `json:"duration_ms"`
}

// service реализация ProxyService
type service struct {
	sessionRepo repository.SessionRepository
	config      *config.Config
	logger      *logrus.Logger
	httpClient  *http.Client
	metrics     MetricsCollector
}

// MetricsCollector интерфейс для сбора метрик
type MetricsCollector interface {
	RecordRequestDuration(duration time.Duration, status, method, targetStatus string)
	IncrementTotalRequests(status, method string)
	IncrementErrorRequests(errorType, method string)
	RecordResponseSize(size int, status string)
	RecordRequestSize(size int, method string)
	IncrementTargetAPIStatus(statusCode string)
	SetHealthStatus(component string, healthy bool)
}

// NewProxyService создает новый экземпляр прокси сервиса
func NewProxyService(
	sessionRepo repository.SessionRepository,
	cfg *config.Config,
	logger *logrus.Logger,
	metrics MetricsCollector,
) ProxyService {
	return &service{
		sessionRepo: sessionRepo,
		config:      cfg,
		logger:      logger,
		httpClient: &http.Client{
			Timeout: cfg.Proxy.Timeout,
		},
		metrics: metrics,
	}
}

// ProcessRequest обрабатывает входящий запрос и проксирует его
func (s *service) ProcessRequest(ctx context.Context, requestBody []byte) (*ProxyResponse, error) {
	startTime := time.Now()

	// Генерируем уникальный ID для сессии
	sessionID := uuid.New().String()

	// Создаем новую сессию
	session := entity.NewSession(string(requestBody), s.config.Proxy.GetTargetURL())
	session.ID = sessionID

	// Сохраняем начальную сессию в БД
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		s.logger.WithError(err).Error("Failed to create session in database")
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"session_id":   sessionID,
		"target_url":   session.TargetURL,
		"request_size": len(requestBody),
	}).Info("Starting proxy request")

	// Записываем размер запроса
	s.metrics.RecordRequestSize(len(requestBody), "POST")

	// Проксируем запрос
	response, status, err := s.makeProxyRequest(ctx, requestBody)
	duration := time.Since(startTime)

	fmt.Printf("Response: %+v", response)

	// Обновляем сессию с результатом
	if err != nil {
		session.SetError(err.Error(), duration)
		s.metrics.IncrementErrorRequests("proxy_error", "POST")
		s.metrics.IncrementTotalRequests("failed", "POST")
		s.metrics.RecordRequestDuration(duration, "failed", "POST", "0")

		s.logger.WithFields(logrus.Fields{
			"session_id":  sessionID,
			"error":       err.Error(),
			"duration_ms": duration.Milliseconds(),
		}).Error("Proxy request failed")
	} else {
		session.SetResponse(string(response), status, duration)

		// Определяем статус для метрик
		statusCategory := "success"
		if status >= 400 {
			statusCategory = "error"
		}
		statusCodeStr := fmt.Sprintf("%d", status)
		targetStatusStr := fmt.Sprintf("%d", status)

		s.metrics.IncrementTotalRequests(statusCategory, "POST")
		s.metrics.IncrementTargetAPIStatus(statusCodeStr)
		s.metrics.RecordResponseSize(len(response), statusCategory)
		s.metrics.RecordRequestDuration(duration, statusCategory, "POST", targetStatusStr)

		s.logger.WithFields(logrus.Fields{
			"session_id":    sessionID,
			"status":        status,
			"duration_ms":   duration.Milliseconds(),
			"response_size": len(response),
		}).Info("Proxy request completed")
	}

	// Обновляем сессию в БД
	if updateErr := s.sessionRepo.Update(ctx, session); updateErr != nil {
		s.logger.WithError(updateErr).Error("Failed to update session in database")
	}

	// Возвращаем результат
	if err != nil {
		return nil, err
	}

	// Парсим JSON ответ для возврата
	var responseData interface{}
	if jsonErr := json.Unmarshal(response, &responseData); jsonErr != nil {
		// Если не можем распарсить JSON, возвращаем как строку
		responseData = string(response)
	}

	return &ProxyResponse{
		SessionID: sessionID,
		Response:  responseData,
		Status:    status,
		Duration:  duration.Milliseconds(),
	}, nil
}

// makeProxyRequest выполняет HTTP запрос к целевому API
func (s *service) makeProxyRequest(ctx context.Context, requestBody []byte) ([]byte, int, error) {
	fmt.Printf("from NewProxyService: %+v\n", requestBody)

	targetURL := s.config.Proxy.GetTargetURL()

	// Создаем HTTP запрос
	req, err := http.NewRequestWithContext(ctx, "POST", targetURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	// Устанавливаем заголовки
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "ProxyTracker/1.0")

	fmt.Println("-----", req)

	// Выполняем запрос
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Читаем тело ответа
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response body: %w", err)
	}

	return responseBody, resp.StatusCode, nil
}
