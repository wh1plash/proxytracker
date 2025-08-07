/**
 * @file: session.go
 * @description: Доменная модель сессии проксирования
 * @dependencies: time для работы с временными метками
 * @created: 2024-01-15
 */

package entity

import (
	"time"
)

// Session представляет сессию проксирования запроса
type Session struct {
	ID           string     `json:"id" db:"id"`
	Msg          string     `json:"msg" db:"msg"`                     // Тело исходного запроса
	RequestTime  time.Time  `json:"request_time" db:"request_time"`   // Время получения запроса
	Response     *string    `json:"response" db:"response"`           // Ответ от целевого endpoint (nullable)
	ResponseTime *time.Time `json:"response_time" db:"response_time"` // Время получения ответа (nullable)
	Status       *int       `json:"status" db:"status"`               // HTTP статус ответа (nullable)
	Error        *string    `json:"error" db:"error"`                 // Ошибка если возникла (nullable)
	DurationMs   *int       `json:"duration_ms" db:"duration_ms"`     // Время выполнения в миллисекундах (nullable)
	TargetURL    string     `json:"target_url" db:"target_url"`       // URL целевого endpoint
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`       // Время создания записи
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`       // Время последнего обновления
}

// NewSession создает новую сессию
func NewSession(msg, targetURL string) *Session {
	now := time.Now()
	return &Session{
		Msg:         msg,
		RequestTime: now,
		TargetURL:   targetURL,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// SetResponse устанавливает ответ и завершает сессию
func (s *Session) SetResponse(response string, status int, duration time.Duration) {
	now := time.Now()
	s.Response = &response
	s.ResponseTime = &now
	s.Status = &status
	durationMs := int(duration.Milliseconds())
	s.DurationMs = &durationMs
	s.UpdatedAt = now
}

// SetError устанавливает ошибку для сессии
func (s *Session) SetError(err string, duration time.Duration) {
	now := time.Now()
	s.Error = &err
	s.ResponseTime = &now
	durationMs := int(duration.Milliseconds())
	s.DurationMs = &durationMs
	s.UpdatedAt = now
}

// IsCompleted проверяет завершена ли сессия (есть ответ или ошибка)
func (s *Session) IsCompleted() bool {
	return s.Response != nil || s.Error != nil
}

// GetDuration возвращает длительность выполнения запроса
func (s *Session) GetDuration() time.Duration {
	if s.DurationMs != nil {
		return time.Duration(*s.DurationMs) * time.Millisecond
	}
	return 0
}

// GetStatusCode возвращает HTTP статус код или 0 если не установлен
func (s *Session) GetStatusCode() int {
	if s.Status != nil {
		return *s.Status
	}
	return 0
}

// HasError проверяет есть ли ошибка в сессии
func (s *Session) HasError() bool {
	return s.Error != nil
}
