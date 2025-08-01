package services

import (
	"context"
	"runtime"
	"time"

	"gorm.io/gorm"
	"imperial-fleet-api/internal/domain/repositories"
	"imperial-fleet-api/pkg/logger"
	"imperial-fleet-api/pkg/metrics"
)

// MetricsService collects and updates business metrics
type MetricsService struct {
	spaceshipRepo repositories.SpaceshipRepository
	userRepo      repositories.UserRepository
	db            *gorm.DB
	metrics       *metrics.Metrics
	logger        logger.Logger
	startTime     time.Time
}

// NewMetricsService creates a new metrics service
func NewMetricsService(
	spaceshipRepo repositories.SpaceshipRepository,
	userRepo repositories.UserRepository,
	db *gorm.DB,
	metrics *metrics.Metrics,
	logger logger.Logger,
) *MetricsService {
	return &MetricsService{
		spaceshipRepo: spaceshipRepo,
		userRepo:      userRepo,
		db:            db,
		metrics:       metrics,
		logger:        logger,
		startTime:     time.Now(),
	}
}

// Start begins the metrics collection process
func (s *MetricsService) Start(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Initial collection
	s.collectMetrics(ctx)

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Metrics service stopped")
			return
		case <-ticker.C:
			s.collectMetrics(ctx)
		}
	}
}

// collectMetrics collects all metrics
func (s *MetricsService) collectMetrics(ctx context.Context) {
	s.logger.Debug("Collecting metrics")

	// Collect business metrics
	s.collectBusinessMetrics(ctx)

	// Collect system metrics
	s.collectSystemMetrics()

	// Collect database metrics
	s.collectDatabaseMetrics()

	s.logger.Debug("Metrics collection completed")
}

// collectBusinessMetrics collects business-related metrics
func (s *MetricsService) collectBusinessMetrics(ctx context.Context) {
	// Get spaceship statistics
	spaceshipStats, err := s.spaceshipRepo.GetStats(ctx)
	if err != nil {
		s.logger.Error("Failed to get spaceship stats", logger.Error(err))
		return
	}

	// Get user statistics
	userStats, err := s.getUserStats(ctx)
	if err != nil {
		s.logger.Error("Failed to get user stats", logger.Error(err))
		return
	}

	// Update business metrics
	businessStats := metrics.BusinessStats{
		TotalSpaceships:    spaceshipStats.Total,
		FleetTotalValue:    spaceshipStats.TotalValue,
		FleetTotalCrew:     spaceshipStats.TotalCrew,
		TotalUsers:         userStats.Total,
		SpaceshipsByStatus: spaceshipStats.ByStatus,
		SpaceshipsByClass:  spaceshipStats.ByClass,
		UsersByRank:        userStats.ByRank,
	}

	s.metrics.UpdateBusinessMetrics(businessStats)
}

// collectSystemMetrics collects system-related metrics
func (s *MetricsService) collectSystemMetrics() {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	systemStats := metrics.SystemStats{
		GoRoutines:    runtime.NumGoroutine(),
		MemoryUsage:   memStats.Alloc,
		CPUUsage:      0, // Would need additional library for CPU usage
		UptimeSeconds: time.Since(s.startTime).Seconds(),
	}

	s.metrics.UpdateSystemMetrics(systemStats)
}

// collectDatabaseMetrics collects database-related metrics
func (s *MetricsService) collectDatabaseMetrics() {
	sqlDB, err := s.db.DB()
	if err != nil {
		s.logger.Error("Failed to get database instance", logger.Error(err))
		return
	}

	stats := sqlDB.Stats()
	dbStats := metrics.DBStats{
		ActiveConnections: stats.InUse,
		IdleConnections:   stats.Idle,
		TotalConnections:  stats.OpenConnections,
	}

	s.metrics.UpdateDBMetrics(dbStats)
}

// getUserStats gets user statistics
func (s *MetricsService) getUserStats(ctx context.Context) (*UserStats, error) {
	var stats UserStats
	var usersByRank []struct {
		Rank  string
		Count int64
	}

	// Get total users
	err := s.db.WithContext(ctx).Model(&struct {
		ID       uint   `gorm:"primaryKey"`
		Email    string `gorm:"uniqueIndex"`
		Name     string
		Rank     string
		IsActive bool
	}{}).Count(&stats.Total).Error
	if err != nil {
		return nil, err
	}

	// Get users by rank
	err = s.db.WithContext(ctx).Model(&struct {
		ID       uint   `gorm:"primaryKey"`
		Email    string `gorm:"uniqueIndex"`
		Name     string
		Rank     string
		IsActive bool
	}{}).
		Select("rank, COUNT(*) as count").
		Where("is_active = ?", true).
		Group("rank").
		Scan(&usersByRank).Error
	if err != nil {
		return nil, err
	}

	// Convert to map
	stats.ByRank = make(map[string]int64)
	for _, item := range usersByRank {
		stats.ByRank[item.Rank] = item.Count
	}

	return &stats, nil
}

// UserStats holds user statistics
type UserStats struct {
	Total  int64
	ByRank map[string]int64
}

// RecordAuthAttempt records authentication attempt metrics
func (s *MetricsService) RecordAuthAttempt(authType, status string) {
	s.metrics.RecordAuthAttempt(authType, status)
}

// RecordCacheOperation records cache operation metrics
func (s *MetricsService) RecordCacheOperation(cacheName, operation string, duration time.Duration, hit bool) {
	s.metrics.RecordCacheOperation(cacheName, operation, duration, hit)
}

// RecordDBQuery records database query metrics
func (s *MetricsService) RecordDBQuery(operation, table string, duration time.Duration, err error) {
	s.metrics.RecordDBQuery(operation, table, duration, err)
}
