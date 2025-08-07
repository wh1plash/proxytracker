/**
 * @file: session.go
 * @description: Интерфейс репозитория для работы с сессиями
 * @dependencies: entity пакет с доменными моделями, context для передачи контекста
 * @created: 2024-01-15
 */

package repository

import (
	"context"

	"github.com/proxytracker/app/internal/domain/entity"
)

// SessionRepository определяет интерфейс для работы с сессиями в хранилище
type SessionRepository interface {
	// Create создает новую сессию в базе данных
	Create(ctx context.Context, session *entity.Session) error

	// Update обновляет существующую сессию
	Update(ctx context.Context, session *entity.Session) error

	// GetByID получает сессию по ID
	GetByID(ctx context.Context, id string) (*entity.Session, error)

	// List получает список сессий с возможностью пагинации
	List(ctx context.Context, limit, offset int) ([]*entity.Session, error)

	// GetStats получает статистику по сессиям
	GetStats(ctx context.Context) (*SessionStats, error)

	// GetRecentSuccessRate возвращает процент успешных запросов за последние minutes минут
	GetRecentSuccessRate(ctx context.Context, minutes int) (float64, error)
}

// SessionStats содержит статистику по сессиям
type SessionStats struct {
	TotalRequests      int     `json:"total_requests"`
	SuccessfulRequests int     `json:"successful_requests"`
	FailedRequests     int     `json:"failed_requests"`
	AverageLatency     float64 `json:"average_latency_ms"`
}
