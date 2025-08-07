/**
 * @file: session.go
 * @description: PostgreSQL реализация SessionRepository
 * @dependencies: database/sql, lib/pq, entity, repository interface
 * @created: 2024-01-15
 */

package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/proxytracker/app/internal/domain/entity"
	"github.com/proxytracker/app/internal/domain/repository"
)

// sessionRepository PostgreSQL реализация SessionRepository
type sessionRepository struct {
	db *sql.DB
}

// NewSessionRepository создает новый экземпляр PostgreSQL репозитория
func NewSessionRepository(db *sql.DB) repository.SessionRepository {
	return &sessionRepository{
		db: db,
	}
}

// Create создает новую сессию в базе данных
func (r *sessionRepository) Create(ctx context.Context, session *entity.Session) error {
	query := `
		INSERT INTO sessions (
			id, msg, request_time, response, response_time, 
			status, error, duration_ms, target_url, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	// Генерируем UUID если не установлен
	if session.ID == "" {
		session.ID = uuid.New().String()
	}

	_, err := r.db.ExecContext(ctx, query,
		session.ID,
		session.Msg,
		session.RequestTime,
		session.Response,
		session.ResponseTime,
		session.Status,
		session.Error,
		session.DurationMs,
		session.TargetURL,
		session.CreatedAt,
		session.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	return nil
}

// Update обновляет существующую сессию
func (r *sessionRepository) Update(ctx context.Context, session *entity.Session) error {
	query := `
		UPDATE sessions 
		SET response = $2, response_time = $3, status = $4, error = $5, 
			duration_ms = $6, updated_at = $7
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		session.ID,
		session.Response,
		session.ResponseTime,
		session.Status,
		session.Error,
		session.DurationMs,
		session.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("session with id %s not found", session.ID)
	}

	return nil
}

// GetByID получает сессию по ID
func (r *sessionRepository) GetByID(ctx context.Context, id string) (*entity.Session, error) {
	query := `
		SELECT id, msg, request_time, response, response_time, 
			   status, error, duration_ms, target_url, created_at, updated_at
		FROM sessions 
		WHERE id = $1
	`

	session := &entity.Session{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&session.ID,
		&session.Msg,
		&session.RequestTime,
		&session.Response,
		&session.ResponseTime,
		&session.Status,
		&session.Error,
		&session.DurationMs,
		&session.TargetURL,
		&session.CreatedAt,
		&session.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session with id %s not found", id)
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return session, nil
}

// List получает список сессий с пагинацией
func (r *sessionRepository) List(ctx context.Context, limit, offset int) ([]*entity.Session, error) {
	query := `
		SELECT id, msg, request_time, response, response_time, 
			   status, error, duration_ms, target_url, created_at, updated_at
		FROM sessions 
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*entity.Session

	for rows.Next() {
		session := &entity.Session{}

		err := rows.Scan(
			&session.ID,
			&session.Msg,
			&session.RequestTime,
			&session.Response,
			&session.ResponseTime,
			&session.Status,
			&session.Error,
			&session.DurationMs,
			&session.TargetURL,
			&session.CreatedAt,
			&session.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan session: %w", err)
		}

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return sessions, nil
}

// GetStats получает статистику по сессиям
func (r *sessionRepository) GetStats(ctx context.Context) (*repository.SessionStats, error) {
	query := `
		SELECT 
			COUNT(*) as total_requests,
			COUNT(CASE WHEN status >= 200 AND status < 400 THEN 1 END) as successful_requests,
			COUNT(CASE WHEN status >= 400 OR error IS NOT NULL THEN 1 END) as failed_requests,
			COALESCE(AVG(duration_ms), 0) as average_latency
		FROM sessions
	`

	stats := &repository.SessionStats{}

	err := r.db.QueryRowContext(ctx, query).Scan(
		&stats.TotalRequests,
		&stats.SuccessfulRequests,
		&stats.FailedRequests,
		&stats.AverageLatency,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return stats, nil
}

// GetRecentSuccessRate возвращает процент успешных запросов за последние minutes минут
func (r *sessionRepository) GetRecentSuccessRate(ctx context.Context, minutes int) (float64, error) {
	query := `
		WITH recent_stats AS (
			SELECT 
				COUNT(*) as total_requests,
				COUNT(CASE WHEN status >= 200 AND status < 400 THEN 1 END) as successful_requests
			FROM sessions 
			WHERE created_at >= NOW() - INTERVAL '%d minutes'
		)
		SELECT 
			CASE 
				WHEN total_requests = 0 THEN 100.0
				ELSE (successful_requests::float / total_requests::float) * 100.0
			END as success_rate
		FROM recent_stats
	`

	var successRate float64
	err := r.db.QueryRowContext(ctx, fmt.Sprintf(query, minutes)).Scan(&successRate)
	if err != nil {
		return 0, fmt.Errorf("failed to get success rate: %w", err)
	}

	return successRate, nil
}
