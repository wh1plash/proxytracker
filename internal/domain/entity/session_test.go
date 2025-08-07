/**
 * @file: session_test.go
 * @description: Unit тесты для Session entity
 * @dependencies: testing, time
 * @created: 2024-01-15
 */

package entity

import (
	"testing"
	"time"
)

func TestNewSession(t *testing.T) {
	msg := "test message"
	targetURL := "https://api.example.com"

	session := NewSession(msg, targetURL)

	// Проверяем основные поля
	if session.Msg != msg {
		t.Errorf("Expected msg %s, got %s", msg, session.Msg)
	}

	if session.TargetURL != targetURL {
		t.Errorf("Expected targetURL %s, got %s", targetURL, session.TargetURL)
	}

	// Проверяем что время установлено
	if session.RequestTime.IsZero() {
		t.Error("RequestTime should not be zero")
	}

	if session.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if session.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should not be zero")
	}

	// Проверяем что nullable поля пустые
	if session.Response != nil {
		t.Error("Response should be nil for new session")
	}

	if session.Status != nil {
		t.Error("Status should be nil for new session")
	}

	if session.Error != nil {
		t.Error("Error should be nil for new session")
	}
}

func TestSession_SetResponse(t *testing.T) {
	session := NewSession("test", "https://api.example.com")

	response := "test response"
	status := 200
	duration := 150 * time.Millisecond

	session.SetResponse(response, status, duration)

	// Проверяем что все поля установлены
	if session.Response == nil || *session.Response != response {
		t.Errorf("Expected response %s, got %v", response, session.Response)
	}

	if session.Status == nil || *session.Status != status {
		t.Errorf("Expected status %d, got %v", status, session.Status)
	}

	if session.DurationMs == nil || *session.DurationMs != 150 {
		t.Errorf("Expected duration 150ms, got %v", session.DurationMs)
	}

	if session.ResponseTime == nil {
		t.Error("ResponseTime should not be nil")
	}

	// Проверяем что UpdatedAt обновился
	if session.UpdatedAt.Before(session.CreatedAt) {
		t.Error("UpdatedAt should be updated after SetResponse")
	}
}

func TestSession_SetError(t *testing.T) {
	session := NewSession("test", "https://api.example.com")

	errMsg := "connection timeout"
	duration := 30 * time.Second

	session.SetError(errMsg, duration)

	// Проверяем что ошибка установлена
	if session.Error == nil || *session.Error != errMsg {
		t.Errorf("Expected error %s, got %v", errMsg, session.Error)
	}

	if session.DurationMs == nil || *session.DurationMs != 30000 {
		t.Errorf("Expected duration 30000ms, got %v", session.DurationMs)
	}

	if session.ResponseTime == nil {
		t.Error("ResponseTime should not be nil after error")
	}
}

func TestSession_IsCompleted(t *testing.T) {
	session := NewSession("test", "https://api.example.com")

	// Новая сессия не завершена
	if session.IsCompleted() {
		t.Error("New session should not be completed")
	}

	// Сессия с ответом завершена
	session.SetResponse("response", 200, time.Millisecond)
	if !session.IsCompleted() {
		t.Error("Session with response should be completed")
	}

	// Сброс и проверка с ошибкой
	session = NewSession("test", "https://api.example.com")
	session.SetError("error", time.Millisecond)
	if !session.IsCompleted() {
		t.Error("Session with error should be completed")
	}
}

func TestSession_GetDuration(t *testing.T) {
	session := NewSession("test", "https://api.example.com")

	// Без duration должно вернуть 0
	if session.GetDuration() != 0 {
		t.Error("Duration should be 0 for session without duration")
	}

	duration := 500 * time.Millisecond
	session.SetResponse("response", 200, duration)

	if session.GetDuration() != duration {
		t.Errorf("Expected duration %v, got %v", duration, session.GetDuration())
	}
}

func TestSession_GetStatusCode(t *testing.T) {
	session := NewSession("test", "https://api.example.com")

	// Без статуса должно вернуть 0
	if session.GetStatusCode() != 0 {
		t.Error("Status code should be 0 for session without status")
	}

	session.SetResponse("response", 404, time.Millisecond)

	if session.GetStatusCode() != 404 {
		t.Errorf("Expected status code 404, got %d", session.GetStatusCode())
	}
}

func TestSession_HasError(t *testing.T) {
	session := NewSession("test", "https://api.example.com")

	// Новая сессия без ошибки
	if session.HasError() {
		t.Error("New session should not have error")
	}

	// Сессия с успешным ответом не должна иметь ошибку
	session.SetResponse("response", 200, time.Millisecond)
	if session.HasError() {
		t.Error("Session with successful response should not have error")
	}

	// Сброс и установка ошибки
	session = NewSession("test", "https://api.example.com")
	session.SetError("connection failed", time.Second)
	if !session.HasError() {
		t.Error("Session with error should have error")
	}
}
