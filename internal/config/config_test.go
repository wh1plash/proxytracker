/**
 * @file: config_test.go
 * @description: Unit тесты для системы конфигурации
 * @dependencies: testing, os, time
 * @created: 2024-01-15
 */

package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig_Defaults(t *testing.T) {
	// Очищаем переменные окружения
	clearEnvVars()
	
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	
	// Проверяем дефолтные значения
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("Expected default host 0.0.0.0, got %s", cfg.Server.Host)
	}
	
	if cfg.Server.Port != "8083" {
		t.Errorf("Expected default port 8083, got %s", cfg.Server.Port)
	}
	
	if cfg.Database.Host != "postgres" {
		t.Errorf("Expected default DB host postgres, got %s", cfg.Database.Host)
	}
	
	if cfg.Database.Port != "5432" {
		t.Errorf("Expected default DB port 5432, got %s", cfg.Database.Port)
	}
	
	if cfg.Proxy.Timeout != 30*time.Second {
		t.Errorf("Expected default timeout 30s, got %v", cfg.Proxy.Timeout)
	}
}

func TestLoadConfig_EnvironmentOverrides(t *testing.T) {
	// Очищаем переменные окружения
	clearEnvVars()
	
	// Устанавливаем тестовые значения
	os.Setenv("SERVER_HOST", "127.0.0.1")
	os.Setenv("SERVER_PORT", "9000")
	os.Setenv("DB_HOST", "testdb")
	os.Setenv("DB_PASSWORD", "secret123")
	os.Setenv("REQUEST_URL", "https://test.api.com")
	os.Setenv("REQUEST_TIMEOUT", "45s")
	
	defer clearEnvVars()
	
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	
	// Проверяем что переменные окружения переопределили дефолты
	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("Expected host 127.0.0.1, got %s", cfg.Server.Host)
	}
	
	if cfg.Server.Port != "9000" {
		t.Errorf("Expected port 9000, got %s", cfg.Server.Port)
	}
	
	if cfg.Database.Host != "testdb" {
		t.Errorf("Expected DB host testdb, got %s", cfg.Database.Host)
	}
	
	if cfg.Database.Password != "secret123" {
		t.Errorf("Expected DB password secret123, got %s", cfg.Database.Password)
	}
	
	if cfg.Proxy.RequestURL != "https://test.api.com" {
		t.Errorf("Expected request URL https://test.api.com, got %s", cfg.Proxy.RequestURL)
	}
	
	if cfg.Proxy.Timeout != 45*time.Second {
		t.Errorf("Expected timeout 45s, got %v", cfg.Proxy.Timeout)
	}
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		key          string
		value        string
		defaultValue int
		expected     int
	}{
		{"TEST_INT", "123", 456, 123},
		{"TEST_INT_INVALID", "abc", 456, 456},
		{"TEST_INT_EMPTY", "", 456, 456},
	}
	
	for _, test := range tests {
		if test.value != "" {
			os.Setenv(test.key, test.value)
		} else {
			os.Unsetenv(test.key)
		}
		
		result := getEnvAsInt(test.key, test.defaultValue)
		if result != test.expected {
			t.Errorf("getEnvAsInt(%s, %d) = %d, expected %d", 
				test.key, test.defaultValue, result, test.expected)
		}
		
		os.Unsetenv(test.key)
	}
}

func TestGetEnvAsDuration(t *testing.T) {
	tests := []struct {
		key          string
		value        string
		defaultValue time.Duration
		expected     time.Duration
	}{
		{"TEST_DURATION", "30s", time.Minute, 30 * time.Second},
		{"TEST_DURATION", "5m", time.Minute, 5 * time.Minute},
		{"TEST_DURATION_INVALID", "invalid", time.Minute, time.Minute},
		{"TEST_DURATION_EMPTY", "", time.Minute, time.Minute},
	}
	
	for _, test := range tests {
		if test.value != "" {
			os.Setenv(test.key, test.value)
		} else {
			os.Unsetenv(test.key)
		}
		
		result := getEnvAsDuration(test.key, test.defaultValue)
		if result != test.expected {
			t.Errorf("getEnvAsDuration(%s, %v) = %v, expected %v", 
				test.key, test.defaultValue, result, test.expected)
		}
		
		os.Unsetenv(test.key)
	}
}

func TestDatabaseConfig_GetDSN(t *testing.T) {
	cfg := &DatabaseConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "testuser",
		Password: "testpass",
		Name:     "testdb",
		SSLMode:  "disable",
	}
	
	expectedDSN := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	actualDSN := cfg.GetDSN()
	
	if actualDSN != expectedDSN {
		t.Errorf("Expected DSN %s, got %s", expectedDSN, actualDSN)
	}
}

func TestProxyConfig_GetTargetURL(t *testing.T) {
	cfg := &ProxyConfig{
		RequestURL:     "https://api.example.com",
		RequestPort:    "443",
		RequestContext: "/api/v1/endpoint",
	}
	
	expectedURL := "https://api.example.com:443/api/v1/endpoint"
	actualURL := cfg.GetTargetURL()
	
	if actualURL != expectedURL {
		t.Errorf("Expected URL %s, got %s", expectedURL, actualURL)
	}
}

// clearEnvVars очищает все тестовые переменные окружения
func clearEnvVars() {
	envVars := []string{
		"SERVER_HOST", "SERVER_PORT",
		"DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "DB_SSL_MODE",
		"LOG_LEVEL", "LOG_FILE_PATH", "LOG_MAX_SIZE", "LOG_MAX_BACKUPS",
		"PROMETHEUS_PORT", "METRICS_PATH",
		"REQUEST_URL", "REQUEST_PORT", "REQUEST_CONTEXT", "REQUEST_TIMEOUT",
	}
	
	for _, env := range envVars {
		os.Unsetenv(env)
	}
}