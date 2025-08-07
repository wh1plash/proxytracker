/**
 * @file: config.go
 * @description: Система конфигурации для ProxyTracker
 * @dependencies: godotenv для загрузки .env файлов
 * @created: 2024-01-15
 */

package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config содержит всю конфигурацию приложения
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logging  LoggingConfig
	Metrics  MetricsConfig
	Proxy    ProxyConfig
}

// ServerConfig настройки HTTP сервера
type ServerConfig struct {
	Host string
	Port string
}

// DatabaseConfig настройки PostgreSQL
type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
}

// LoggingConfig настройки логирования
type LoggingConfig struct {
	Level      string
	FilePath   string
	MaxSize    int
	MaxBackups int
}

// MetricsConfig настройки Prometheus метрик
type MetricsConfig struct {
	PrometheusPort string
	MetricsPath    string
}

// ProxyConfig настройки проксирования
type ProxyConfig struct {
	RequestURL     string
	RequestPort    string
	RequestContext string
	Timeout        time.Duration
}

// LoadConfig загружает конфигурацию из переменных окружения
func LoadConfig() (*Config, error) {
	// Пытаемся загрузить .env файл, но не фейлим если его нет
	_ = godotenv.Load()

	cfg := &Config{
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnv("SERVER_PORT", "8083"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "postgres"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "proxytracker"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		Logging: LoggingConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			FilePath:   getEnv("LOG_FILE_PATH", "/var/log/proxytracker.log"),
			MaxSize:    getEnvAsInt("LOG_MAX_SIZE", 100),
			MaxBackups: getEnvAsInt("LOG_MAX_BACKUPS", 3),
		},
		Metrics: MetricsConfig{
			PrometheusPort: getEnv("PROMETHEUS_PORT", "9090"),
			MetricsPath:    getEnv("METRICS_PATH", "/metrics"),
		},
		Proxy: ProxyConfig{
			RequestURL:     getEnv("REQUEST_URL", ""),
			RequestPort:    getEnv("REQUEST_PORT", "443"),
			RequestContext: getEnv("REQUEST_CONTEXT", "/"),
			Timeout:        getEnvAsDuration("REQUEST_TIMEOUT", 30*time.Second),
		},
	}

	return cfg, nil
}

// getEnv получает переменную окружения или возвращает дефолтное значение
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt получает переменную окружения как int или возвращает дефолтное значение
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsDuration получает переменную окружения как time.Duration или возвращает дефолтное значение
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// GetDSN возвращает строку подключения к PostgreSQL
func (c *DatabaseConfig) GetDSN() string {
	return "host=" + c.Host +
		" port=" + c.Port +
		" user=" + c.User +
		" password=" + c.Password +
		" dbname=" + c.Name +
		" sslmode=" + c.SSLMode
}

// GetTargetURL возвращает полный URL для проксирования
func (c *ProxyConfig) GetTargetURL() string {
	return c.RequestURL + ":" + c.RequestPort + c.RequestContext
}
