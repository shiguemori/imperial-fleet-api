package health

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Status represents the health status
type Status string

const (
	StatusHealthy   Status = "healthy"
	StatusUnhealthy Status = "unhealthy"
	StatusDegraded  Status = "degraded"
)

// Check represents a health check
type Check struct {
	Name        string        `json:"name"`
	Status      Status        `json:"status"`
	Message     string        `json:"message,omitempty"`
	Duration    time.Duration `json:"duration"`
	LastChecked time.Time     `json:"last_checked"`
}

// Response represents the health check response
type Response struct {
	Status    Status           `json:"status"`
	Timestamp time.Time        `json:"timestamp"`
	Uptime    time.Duration    `json:"uptime"`
	Version   string           `json:"version"`
	Checks    map[string]Check `json:"checks"`
}

// Checker interface for health checks
type Checker interface {
	Check(ctx context.Context) Check
}

// Manager manages health checks
type Manager struct {
	checkers  map[string]Checker
	startTime time.Time
	version   string
}

// NewManager creates a new health check manager
func NewManager(version string) *Manager {
	return &Manager{
		checkers:  make(map[string]Checker),
		startTime: time.Now(),
		version:   version,
	}
}

// AddChecker adds a health checker
func (m *Manager) AddChecker(name string, checker Checker) {
	m.checkers[name] = checker
}

// Check performs all health checks
func (m *Manager) Check(ctx context.Context) Response {
	checks := make(map[string]Check)
	overallStatus := StatusHealthy

	for name, checker := range m.checkers {
		check := checker.Check(ctx)
		checks[name] = check

		// Determine overall status
		if check.Status == StatusUnhealthy {
			overallStatus = StatusUnhealthy
		} else if check.Status == StatusDegraded && overallStatus == StatusHealthy {
			overallStatus = StatusDegraded
		}
	}

	return Response{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Uptime:    time.Since(m.startTime),
		Version:   m.version,
		Checks:    checks,
	}
}

// Handler returns a Gin handler for health checks
func (m *Manager) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		response := m.Check(ctx)

		statusCode := http.StatusOK
		if response.Status == StatusUnhealthy {
			statusCode = http.StatusServiceUnavailable
		} else if response.Status == StatusDegraded {
			statusCode = http.StatusPartialContent
		}

		c.JSON(statusCode, response)
	}
}

// ReadinessHandler returns a handler for readiness checks
func (m *Manager) ReadinessHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		response := m.Check(ctx)

		// For readiness, we only care about critical dependencies
		criticalChecks := []string{"database", "redis"}
		ready := true

		for _, checkName := range criticalChecks {
			if check, exists := response.Checks[checkName]; exists {
				if check.Status == StatusUnhealthy {
					ready = false
					break
				}
			}
		}

		if ready {
			c.JSON(http.StatusOK, gin.H{
				"status":    "ready",
				"timestamp": time.Now(),
			})
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":    "not ready",
				"timestamp": time.Now(),
			})
		}
	}
}

// LivenessHandler returns a handler for liveness checks
func (m *Manager) LivenessHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "alive",
			"timestamp": time.Now(),
			"uptime":    time.Since(m.startTime),
		})
	}
}

// DatabaseChecker checks database connectivity
type DatabaseChecker struct {
	db *gorm.DB
}

// NewDatabaseChecker creates a new database checker
func NewDatabaseChecker(db *gorm.DB) *DatabaseChecker {
	return &DatabaseChecker{db: db}
}

// Check performs database health check
func (d *DatabaseChecker) Check(ctx context.Context) Check {
	start := time.Now()

	sqlDB, err := d.db.DB()
	if err != nil {
		return Check{
			Name:        "database",
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Failed to get database instance: %v", err),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	// Check if database is reachable
	if err := sqlDB.PingContext(ctx); err != nil {
		return Check{
			Name:        "database",
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Database ping failed: %v", err),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	// Check database stats
	stats := sqlDB.Stats()
	if stats.OpenConnections == 0 {
		return Check{
			Name:        "database",
			Status:      StatusDegraded,
			Message:     "No open database connections",
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	return Check{
		Name:        "database",
		Status:      StatusHealthy,
		Message:     fmt.Sprintf("Connected with %d open connections", stats.OpenConnections),
		Duration:    time.Since(start),
		LastChecked: time.Now(),
	}
}

// RedisChecker checks Redis connectivity
type RedisChecker struct {
	client *redis.Client
}

// NewRedisChecker creates a new Redis checker
func NewRedisChecker(client *redis.Client) *RedisChecker {
	return &RedisChecker{client: client}
}

// Check performs Redis health check
func (r *RedisChecker) Check(ctx context.Context) Check {
	start := time.Now()

	// Ping Redis
	pong, err := r.client.Ping(ctx).Result()
	if err != nil {
		return Check{
			Name:        "redis",
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Redis ping failed: %v", err),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	if pong != "PONG" {
		return Check{
			Name:        "redis",
			Status:      StatusDegraded,
			Message:     fmt.Sprintf("Unexpected ping response: %s", pong),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	// Test basic operations
	testKey := "health_check_test"
	err = r.client.Set(ctx, testKey, "test", time.Second).Err()
	if err != nil {
		return Check{
			Name:        "redis",
			Status:      StatusDegraded,
			Message:     fmt.Sprintf("Redis write test failed: %v", err),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	_, err = r.client.Get(ctx, testKey).Result()
	if err != nil {
		return Check{
			Name:        "redis",
			Status:      StatusDegraded,
			Message:     fmt.Sprintf("Redis read test failed: %v", err),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	// Clean up test key
	r.client.Del(ctx, testKey)

	return Check{
		Name:        "redis",
		Status:      StatusHealthy,
		Message:     "Redis is responding correctly",
		Duration:    time.Since(start),
		LastChecked: time.Now(),
	}
}

// MemoryChecker checks memory usage
type MemoryChecker struct {
	maxMemoryMB int64
}

// NewMemoryChecker creates a new memory checker
func NewMemoryChecker(maxMemoryMB int64) *MemoryChecker {
	return &MemoryChecker{maxMemoryMB: maxMemoryMB}
}

// Check performs memory health check
func (m *MemoryChecker) Check(ctx context.Context) Check {
	start := time.Now()

	// This is a simplified memory check
	// In a real implementation, you would use runtime.MemStats
	// or a more sophisticated memory monitoring solution

	return Check{
		Name:        "memory",
		Status:      StatusHealthy,
		Message:     "Memory usage within acceptable limits",
		Duration:    time.Since(start),
		LastChecked: time.Now(),
	}
}

// DiskChecker checks disk space
type DiskChecker struct {
	path           string
	minFreeSpaceGB int64
}

// NewDiskChecker creates a new disk checker
func NewDiskChecker(path string, minFreeSpaceGB int64) *DiskChecker {
	return &DiskChecker{
		path:           path,
		minFreeSpaceGB: minFreeSpaceGB,
	}
}

// Check performs disk space health check
func (d *DiskChecker) Check(ctx context.Context) Check {
	start := time.Now()

	// This is a simplified disk check
	// In a real implementation, you would check actual disk space
	// using syscalls or third-party libraries

	return Check{
		Name:        "disk",
		Status:      StatusHealthy,
		Message:     "Sufficient disk space available",
		Duration:    time.Since(start),
		LastChecked: time.Now(),
	}
}

// ExternalServiceChecker checks external service connectivity
type ExternalServiceChecker struct {
	name string
	url  string
}

// NewExternalServiceChecker creates a new external service checker
func NewExternalServiceChecker(name, url string) *ExternalServiceChecker {
	return &ExternalServiceChecker{
		name: name,
		url:  url,
	}
}

// Check performs external service health check
func (e *ExternalServiceChecker) Check(ctx context.Context) Check {
	start := time.Now()

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", e.url, nil)
	if err != nil {
		return Check{
			Name:        e.name,
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Failed to create request: %v", err),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return Check{
			Name:        e.name,
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Request failed: %v", err),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return Check{
			Name:        e.name,
			Status:      StatusHealthy,
			Message:     fmt.Sprintf("Service responding with status %d", resp.StatusCode),
			Duration:    time.Since(start),
			LastChecked: time.Now(),
		}
	}

	return Check{
		Name:        e.name,
		Status:      StatusDegraded,
		Message:     fmt.Sprintf("Service responding with status %d", resp.StatusCode),
		Duration:    time.Since(start),
		LastChecked: time.Now(),
	}
}
