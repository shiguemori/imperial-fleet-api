package dto

import (
	"imperial-fleet-api/pkg/utils"
)

// PaginationResponse represents pagination metadata in API responses
type PaginationResponse struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// FromPagination converts utils.Pagination to PaginationResponse
func (resp *PaginationResponse) FromPagination(pagination utils.Pagination) {
	resp.Page = pagination.Page
	resp.Limit = pagination.Limit
	resp.Total = pagination.Total
	resp.TotalPages = pagination.TotalPages
	resp.HasNext = pagination.HasNext
	resp.HasPrev = pagination.HasPrev
}

// SuccessResponse represents a successful API response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

// ErrorResponse represents an error API response
type ErrorResponse struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail"`
	Instance string            `json:"instance,omitempty"`
	Errors   []ValidationError `json:"errors,omitempty"`
}

// ValidationError represents a field validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp string                 `json:"timestamp"`
	Version   string                 `json:"version"`
	Uptime    string                 `json:"uptime"`
	Database  DatabaseHealthResponse `json:"database"`
	Memory    MemoryHealthResponse   `json:"memory"`
}

// DatabaseHealthResponse represents database health information
type DatabaseHealthResponse struct {
	Status      string                 `json:"status"`
	Connected   bool                   `json:"connected"`
	Connections map[string]interface{} `json:"connections,omitempty"`
}

// MemoryHealthResponse represents memory health information
type MemoryHealthResponse struct {
	Allocated string `json:"allocated"`
	Total     string `json:"total"`
	System    string `json:"system"`
	GCRuns    uint32 `json:"gc_runs"`
}

// MetricsResponse represents metrics endpoint response
type MetricsResponse struct {
	Requests    RequestMetrics  `json:"requests"`
	Database    DatabaseMetrics `json:"database"`
	System      SystemMetrics   `json:"system"`
	Business    BusinessMetrics `json:"business"`
	LastUpdated string          `json:"last_updated"`
}

// RequestMetrics represents HTTP request metrics
type RequestMetrics struct {
	Total       int64            `json:"total"`
	PerSecond   float64          `json:"per_second"`
	AverageTime float64          `json:"average_time_ms"`
	ErrorRate   float64          `json:"error_rate_percent"`
	ByStatus    map[string]int64 `json:"by_status"`
	ByEndpoint  map[string]int64 `json:"by_endpoint"`
}

// DatabaseMetrics represents database metrics
type DatabaseMetrics struct {
	Connections  map[string]interface{} `json:"connections"`
	QueryTime    float64                `json:"average_query_time_ms"`
	SlowQueries  int64                  `json:"slow_queries"`
	TotalQueries int64                  `json:"total_queries"`
}

// SystemMetrics represents system metrics
type SystemMetrics struct {
	CPUUsage    float64 `json:"cpu_usage_percent"`
	MemoryUsage float64 `json:"memory_usage_percent"`
	DiskUsage   float64 `json:"disk_usage_percent"`
	Goroutines  int     `json:"goroutines"`
	GCPauses    float64 `json:"gc_pause_ms"`
}

// BusinessMetrics represents business-specific metrics
type BusinessMetrics struct {
	TotalSpaceships    int64            `json:"total_spaceships"`
	TotalUsers         int64            `json:"total_users"`
	ActiveUsers        int64            `json:"active_users"`
	SpaceshipsByStatus map[string]int64 `json:"spaceships_by_status"`
	UsersByRank        map[string]int64 `json:"users_by_rank"`
	RecentActivity     ActivityMetrics  `json:"recent_activity"`
}

// ActivityMetrics represents recent activity metrics
type ActivityMetrics struct {
	SpaceshipsCreatedToday int64 `json:"spaceships_created_today"`
	UsersRegisteredToday   int64 `json:"users_registered_today"`
	LoginAttemptsToday     int64 `json:"login_attempts_today"`
	APICallsToday          int64 `json:"api_calls_today"`
}

// VersionResponse represents version information
type VersionResponse struct {
	Version   string `json:"version"`
	BuildTime string `json:"build_time"`
	GitCommit string `json:"git_commit"`
	GoVersion string `json:"go_version"`
}

// ConfigResponse represents configuration information (sanitized)
type ConfigResponse struct {
	Environment string                 `json:"environment"`
	Server      ServerConfigResponse   `json:"server"`
	Database    DatabaseConfigResponse `json:"database"`
	JWT         JWTConfigResponse      `json:"jwt"`
	Logging     LoggingConfigResponse  `json:"logging"`
	Metrics     MetricsConfigResponse  `json:"metrics"`
}

// ServerConfigResponse represents server configuration
type ServerConfigResponse struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	Mode string `json:"mode"`
}

// DatabaseConfigResponse represents database configuration (sanitized)
type DatabaseConfigResponse struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Name         string `json:"name"`
	MaxOpenConns int    `json:"max_open_conns"`
	MaxIdleConns int    `json:"max_idle_conns"`
}

// JWTConfigResponse represents JWT configuration (sanitized)
type JWTConfigResponse struct {
	AccessTokenTTL  int    `json:"access_token_ttl"`
	RefreshTokenTTL int    `json:"refresh_token_ttl"`
	Issuer          string `json:"issuer"`
	Audience        string `json:"audience"`
}

// LoggingConfigResponse represents logging configuration
type LoggingConfigResponse struct {
	Level  string `json:"level"`
	Format string `json:"format"`
	Output string `json:"output"`
}

// MetricsConfigResponse represents metrics configuration
type MetricsConfigResponse struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
	Port    int    `json:"port"`
}

// BulkOperationResponse represents the response for bulk operations
type BulkOperationResponse struct {
	Success   bool     `json:"success"`
	Processed int      `json:"processed"`
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors,omitempty"`
	Message   string   `json:"message"`
}

// SearchResponse represents a generic search response
type SearchResponse struct {
	Query      string             `json:"query"`
	Results    interface{}        `json:"results"`
	Total      int64              `json:"total"`
	Pagination PaginationResponse `json:"pagination"`
	Took       string             `json:"took"` // Time taken for search
}

// ExportRequest represents a data export request
type ExportRequest struct {
	Format  string            `json:"format" validate:"required,oneof=json csv xlsx"`
	Filters map[string]string `json:"filters,omitempty"`
	Fields  []string          `json:"fields,omitempty"`
}

// ExportResponse represents a data export response
type ExportResponse struct {
	Success  bool   `json:"success"`
	Format   string `json:"format"`
	Filename string `json:"filename"`
	URL      string `json:"url,omitempty"`
	Size     int64  `json:"size"`
	Records  int64  `json:"records"`
}

// ImportRequest represents a data import request
type ImportRequest struct {
	Format     string `json:"format" validate:"required,oneof=json csv xlsx"`
	URL        string `json:"url,omitempty"`
	Data       string `json:"data,omitempty"`
	SkipErrors bool   `json:"skip_errors"`
	DryRun     bool   `json:"dry_run"`
}

// ImportResponse represents a data import response
type ImportResponse struct {
	Success   bool     `json:"success"`
	Processed int      `json:"processed"`
	Created   int      `json:"created"`
	Updated   int      `json:"updated"`
	Skipped   int      `json:"skipped"`
	Errors    []string `json:"errors,omitempty"`
	DryRun    bool     `json:"dry_run"`
}
