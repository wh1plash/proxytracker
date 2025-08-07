/**
 * @file: prometheus.go
 * @description: Расширенные метрики Prometheus для мониторинга ProxyTracker
 * @dependencies: prometheus client_golang
 * @created: 2024-01-15
 */

package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// PrometheusMetrics структура для хранения всех Prometheus метрик
type PrometheusMetrics struct {
	// Основные метрики запросов
	RequestDuration *prometheus.HistogramVec
	TotalRequests   *prometheus.CounterVec
	ErrorRequests   *prometheus.CounterVec

	// Метрики размеров
	ResponseSizeBytes *prometheus.HistogramVec
	RequestSizeBytes  *prometheus.HistogramVec

	// Метрики активности
	ActiveConnections prometheus.Gauge

	// Метрики базы данных
	DatabaseOperationDuration *prometheus.HistogramVec

	// Метрики качества сервиса
	RequestSuccessRate prometheus.Gauge

	// Метрики целевого API
	TargetAPIStatus *prometheus.CounterVec

	// Метрики здоровья
	HealthStatus *prometheus.GaugeVec
}

// NewPrometheusMetrics создает новый экземпляр расширенных метрик Prometheus
func NewPrometheusMetrics() *PrometheusMetrics {
	return &PrometheusMetrics{
		// Основные метрики
		RequestDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "proxytracker_request_duration_seconds",
			Help:    "Duration of proxy requests in seconds",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		}, []string{"status", "method", "target_status"}),

		TotalRequests: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "proxytracker_total_requests",
			Help: "Total number of proxy requests",
		}, []string{"status", "method"}),

		ErrorRequests: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "proxytracker_error_requests_total",
			Help: "Total number of proxy requests that resulted in errors",
		}, []string{"error_type", "method"}),

		// Метрики размеров
		ResponseSizeBytes: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "proxytracker_response_size_bytes",
			Help:    "Size of proxy responses in bytes",
			Buckets: []float64{100, 1000, 10000, 100000, 1000000},
		}, []string{"status"}),

		RequestSizeBytes: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "proxytracker_request_size_bytes",
			Help:    "Size of proxy requests in bytes",
			Buckets: []float64{100, 1000, 10000, 100000},
		}, []string{"method"}),

		// Метрики активности
		ActiveConnections: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "proxytracker_active_connections",
			Help: "Number of active proxy connections",
		}),

		// Метрики базы данных
		DatabaseOperationDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "proxytracker_database_operation_duration_seconds",
			Help:    "Duration of database operations in seconds",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
		}, []string{"operation", "status"}),

		// Метрики качества сервиса
		RequestSuccessRate: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "proxytracker_request_success_rate",
			Help: "Success rate of proxy requests (percentage from 0 to 100)",
		}),

		// Метрики целевого API
		TargetAPIStatus: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "proxytracker_target_api_responses_total",
			Help: "Total number of responses from target API by status code",
		}, []string{"status_code"}),

		// Метрики здоровья
		HealthStatus: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "proxytracker_health_status",
			Help: "Health status of components (1 = healthy, 0 = unhealthy)",
		}, []string{"component"}),
	}
}

// RecordRequestDuration записывает время выполнения запроса
func (m *PrometheusMetrics) RecordRequestDuration(duration time.Duration, status, method, targetStatus string) {
	m.RequestDuration.WithLabelValues(status, method, targetStatus).Observe(duration.Seconds())
}

// IncrementTotalRequests увеличивает счетчик общего количества запросов
func (m *PrometheusMetrics) IncrementTotalRequests(status, method string) {
	m.TotalRequests.WithLabelValues(status, method).Inc()
}

// IncrementErrorRequests увеличивает счетчик ошибок
func (m *PrometheusMetrics) IncrementErrorRequests(errorType, method string) {
	m.ErrorRequests.WithLabelValues(errorType, method).Inc()
}

// RecordResponseSize записывает размер ответа
func (m *PrometheusMetrics) RecordResponseSize(size int, status string) {
	m.ResponseSizeBytes.WithLabelValues(status).Observe(float64(size))
}

// RecordRequestSize записывает размер запроса
func (m *PrometheusMetrics) RecordRequestSize(size int, method string) {
	m.RequestSizeBytes.WithLabelValues(method).Observe(float64(size))
}

// SetActiveConnections устанавливает количество активных соединений
func (m *PrometheusMetrics) SetActiveConnections(count float64) {
	m.ActiveConnections.Set(count)
}

// RecordDatabaseOperation записывает время операции с БД
func (m *PrometheusMetrics) RecordDatabaseOperation(duration time.Duration, operation, status string) {
	m.DatabaseOperationDuration.WithLabelValues(operation, status).Observe(duration.Seconds())
}

// SetRequestSuccessRate устанавливает процент успешных запросов
func (m *PrometheusMetrics) SetRequestSuccessRate(rate float64) {
	m.RequestSuccessRate.Set(rate)
}

// IncrementTargetAPIStatus увеличивает счетчик статусов от целевого API
func (m *PrometheusMetrics) IncrementTargetAPIStatus(statusCode string) {
	m.TargetAPIStatus.WithLabelValues(statusCode).Inc()
}

// SetHealthStatus устанавливает статус здоровья компонента
func (m *PrometheusMetrics) SetHealthStatus(component string, healthy bool) {
	status := 0.0
	if healthy {
		status = 1.0
	}
	m.HealthStatus.WithLabelValues(component).Set(status)
}

// InitializeHealthChecks инициализирует статусы здоровья всех компонентов
func (m *PrometheusMetrics) InitializeHealthChecks() {
	components := []string{"database", "target_api", "application"}
	for _, component := range components {
		m.SetHealthStatus(component, true) // По умолчанию все здоровы
	}
}
