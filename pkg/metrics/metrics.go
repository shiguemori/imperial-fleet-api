package metrics

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds all application metrics
type Metrics struct {
	// HTTP metrics
	HTTPRequestsTotal     *prometheus.CounterVec
	HTTPRequestDuration   *prometheus.HistogramVec
	HTTPRequestSize       *prometheus.HistogramVec
	HTTPResponseSize      *prometheus.HistogramVec
	HTTPActiveConnections prometheus.Gauge

	// Database metrics
	DBConnectionsActive prometheus.Gauge
	DBConnectionsIdle   prometheus.Gauge
	DBConnectionsTotal  prometheus.Gauge
	DBQueryDuration     *prometheus.HistogramVec
	DBQueriesTotal      *prometheus.CounterVec

	// Business metrics
	SpaceshipsTotal    prometheus.Gauge
	SpaceshipsByStatus *prometheus.GaugeVec
	SpaceshipsByClass  *prometheus.GaugeVec
	UsersTotal         prometheus.Gauge
	UsersByRank        *prometheus.GaugeVec
	AuthAttemptsTotal  *prometheus.CounterVec
	FleetTotalValue    prometheus.Gauge
	FleetTotalCrew     prometheus.Gauge

	// System metrics
	GoRoutines    prometheus.Gauge
	MemoryUsage   prometheus.Gauge
	CPUUsage      prometheus.Gauge
	UptimeSeconds prometheus.Gauge

	// Cache metrics
	CacheHitsTotal         *prometheus.CounterVec
	CacheMissesTotal       *prometheus.CounterVec
	CacheOperationDuration *prometheus.HistogramVec

	// Error metrics
	ErrorsTotal *prometheus.CounterVec
	PanicTotal  prometheus.Counter
}

// NewMetrics creates and registers all application metrics
func NewMetrics() *Metrics {
	return &Metrics{
		// HTTP metrics
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "endpoint", "status_code"},
		),
		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "Duration of HTTP requests in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint", "status_code"},
		),
		HTTPRequestSize: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_size_bytes",
				Help:    "Size of HTTP requests in bytes",
				Buckets: prometheus.ExponentialBuckets(100, 10, 8),
			},
			[]string{"method", "endpoint"},
		),
		HTTPResponseSize: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_response_size_bytes",
				Help:    "Size of HTTP responses in bytes",
				Buckets: prometheus.ExponentialBuckets(100, 10, 8),
			},
			[]string{"method", "endpoint", "status_code"},
		),
		HTTPActiveConnections: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "http_active_connections",
				Help: "Number of active HTTP connections",
			},
		),

		// Database metrics
		DBConnectionsActive: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_active",
				Help: "Number of active database connections",
			},
		),
		DBConnectionsIdle: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_idle",
				Help: "Number of idle database connections",
			},
		),
		DBConnectionsTotal: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_total",
				Help: "Total number of database connections",
			},
		),
		DBQueryDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "db_query_duration_seconds",
				Help:    "Duration of database queries in seconds",
				Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5},
			},
			[]string{"operation", "table"},
		),
		DBQueriesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "db_queries_total",
				Help: "Total number of database queries",
			},
			[]string{"operation", "table", "status"},
		),

		// Business metrics
		SpaceshipsTotal: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "spaceships_total",
				Help: "Total number of spaceships in the fleet",
			},
		),
		SpaceshipsByStatus: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "spaceships_by_status",
				Help: "Number of spaceships by status",
			},
			[]string{"status"},
		),
		SpaceshipsByClass: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "spaceships_by_class",
				Help: "Number of spaceships by class",
			},
			[]string{"class"},
		),
		UsersTotal: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "users_total",
				Help: "Total number of users",
			},
		),
		UsersByRank: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "users_by_rank",
				Help: "Number of users by rank",
			},
			[]string{"rank"},
		),
		AuthAttemptsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "auth_attempts_total",
				Help: "Total number of authentication attempts",
			},
			[]string{"type", "status"},
		),
		FleetTotalValue: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "fleet_total_value",
				Help: "Total value of the fleet",
			},
		),
		FleetTotalCrew: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "fleet_total_crew",
				Help: "Total crew members in the fleet",
			},
		),

		// System metrics
		GoRoutines: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "go_routines",
				Help: "Number of goroutines",
			},
		),
		MemoryUsage: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "memory_usage_bytes",
				Help: "Memory usage in bytes",
			},
		),
		CPUUsage: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "cpu_usage_percent",
				Help: "CPU usage percentage",
			},
		),
		UptimeSeconds: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "uptime_seconds",
				Help: "Application uptime in seconds",
			},
		),

		// Cache metrics
		CacheHitsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cache_hits_total",
				Help: "Total number of cache hits",
			},
			[]string{"cache_name"},
		),
		CacheMissesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cache_misses_total",
				Help: "Total number of cache misses",
			},
			[]string{"cache_name"},
		),
		CacheOperationDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "cache_operation_duration_seconds",
				Help:    "Duration of cache operations in seconds",
				Buckets: []float64{0.0001, 0.0005, 0.001, 0.005, 0.01, 0.05, 0.1},
			},
			[]string{"cache_name", "operation"},
		),

		// Error metrics
		ErrorsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "errors_total",
				Help: "Total number of errors",
			},
			[]string{"type", "component"},
		),
		PanicTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "panic_total",
				Help: "Total number of panics",
			},
		),
	}
}

// PrometheusMiddleware returns a Gin middleware for collecting HTTP metrics
func (m *Metrics) PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Increment active connections
		m.HTTPActiveConnections.Inc()
		defer m.HTTPActiveConnections.Dec()

		// Record request size
		if c.Request.ContentLength > 0 {
			m.HTTPRequestSize.WithLabelValues(
				c.Request.Method,
				c.FullPath(),
			).Observe(float64(c.Request.ContentLength))
		}

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start).Seconds()
		statusCode := strconv.Itoa(c.Writer.Status())

		// Record metrics
		m.HTTPRequestsTotal.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
			statusCode,
		).Inc()

		m.HTTPRequestDuration.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
			statusCode,
		).Observe(duration)

		// Record response size
		if c.Writer.Size() > 0 {
			m.HTTPResponseSize.WithLabelValues(
				c.Request.Method,
				c.FullPath(),
				statusCode,
			).Observe(float64(c.Writer.Size()))
		}

		// Record errors
		if c.Writer.Status() >= 400 {
			errorType := "client_error"
			if c.Writer.Status() >= 500 {
				errorType = "server_error"
			}
			m.ErrorsTotal.WithLabelValues(errorType, "http").Inc()
		}
	}
}

// RecordDBQuery records database query metrics
func (m *Metrics) RecordDBQuery(operation, table string, duration time.Duration, err error) {
	status := "success"
	if err != nil {
		status = "error"
		m.ErrorsTotal.WithLabelValues("database_error", "database").Inc()
	}

	m.DBQueriesTotal.WithLabelValues(operation, table, status).Inc()
	m.DBQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
}

// RecordAuthAttempt records authentication attempt metrics
func (m *Metrics) RecordAuthAttempt(authType, status string) {
	m.AuthAttemptsTotal.WithLabelValues(authType, status).Inc()
}

// RecordCacheOperation records cache operation metrics
func (m *Metrics) RecordCacheOperation(cacheName, operation string, duration time.Duration, hit bool) {
	if hit {
		m.CacheHitsTotal.WithLabelValues(cacheName).Inc()
	} else {
		m.CacheMissesTotal.WithLabelValues(cacheName).Inc()
	}
	m.CacheOperationDuration.WithLabelValues(cacheName, operation).Observe(duration.Seconds())
}

// UpdateBusinessMetrics updates business-related metrics
func (m *Metrics) UpdateBusinessMetrics(stats BusinessStats) {
	m.SpaceshipsTotal.Set(float64(stats.TotalSpaceships))
	m.FleetTotalValue.Set(stats.FleetTotalValue)
	m.FleetTotalCrew.Set(float64(stats.FleetTotalCrew))
	m.UsersTotal.Set(float64(stats.TotalUsers))

	// Update spaceships by status
	for status, count := range stats.SpaceshipsByStatus {
		m.SpaceshipsByStatus.WithLabelValues(status).Set(float64(count))
	}

	// Update spaceships by class
	for class, count := range stats.SpaceshipsByClass {
		m.SpaceshipsByClass.WithLabelValues(class).Set(float64(count))
	}

	// Update users by rank
	for rank, count := range stats.UsersByRank {
		m.UsersByRank.WithLabelValues(rank).Set(float64(count))
	}
}

// UpdateSystemMetrics updates system-related metrics
func (m *Metrics) UpdateSystemMetrics(stats SystemStats) {
	m.GoRoutines.Set(float64(stats.GoRoutines))
	m.MemoryUsage.Set(float64(stats.MemoryUsage))
	m.CPUUsage.Set(stats.CPUUsage)
	m.UptimeSeconds.Set(stats.UptimeSeconds)
}

// UpdateDBMetrics updates database-related metrics
func (m *Metrics) UpdateDBMetrics(stats DBStats) {
	m.DBConnectionsActive.Set(float64(stats.ActiveConnections))
	m.DBConnectionsIdle.Set(float64(stats.IdleConnections))
	m.DBConnectionsTotal.Set(float64(stats.TotalConnections))
}

// BusinessStats holds business metrics data
type BusinessStats struct {
	TotalSpaceships    int64
	FleetTotalValue    float64
	FleetTotalCrew     int64
	TotalUsers         int64
	SpaceshipsByStatus map[string]int64
	SpaceshipsByClass  map[string]int64
	UsersByRank        map[string]int64
}

// SystemStats holds system metrics data
type SystemStats struct {
	GoRoutines    int
	MemoryUsage   uint64
	CPUUsage      float64
	UptimeSeconds float64
}

// DBStats holds database metrics data
type DBStats struct {
	ActiveConnections int
	IdleConnections   int
	TotalConnections  int
}
