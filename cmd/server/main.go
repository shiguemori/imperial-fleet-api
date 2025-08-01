package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
	
	"imperial-fleet-api/internal/infrastructure/auth"
	"imperial-fleet-api/internal/infrastructure/database"
	"imperial-fleet-api/internal/presentation/handlers"
	"imperial-fleet-api/internal/presentation/middleware"
	"imperial-fleet-api/internal/presentation/routes"
	"imperial-fleet-api/pkg/config"
	"imperial-fleet-api/pkg/utils"
)

// @title Imperial Fleet API
// @version 1.0
// @description A comprehensive API for managing the Imperial Fleet spaceships
// @termsOfService http://swagger.io/terms/

// @contact.name Imperial Fleet Support
// @contact.url http://www.imperial-fleet.com/support
// @contact.email support@imperial-fleet.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Setup logging
	logger := setupLogging(cfg.Logging)
	logger.Info("Starting Imperial Fleet API...")

	// Register custom validators
	utils.RegisterCustomValidators()

	// Initialize rate limiters
	middleware.InitRateLimiters()

	// Setup database
	db, err := database.New(&cfg.Database)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.AutoMigrate(); err != nil {
		logger.Fatalf("Failed to run migrations: %v", err)
	}

	// Create indexes
	if err := db.CreateIndexes(); err != nil {
		logger.Warnf("Failed to create indexes: %v", err)
	}

	// Seed database in development
	if cfg.IsDevelopment() {
		if err := db.SeedData(); err != nil {
			logger.Warnf("Failed to seed database: %v", err)
		}
	}

	// Initialize repositories
	userRepo := database.NewUserRepository(db.DB)
	spaceshipRepo := database.NewSpaceshipRepository(db.DB)
	armamentRepo := database.NewArmamentRepository(db.DB)

	// Initialize services
	jwtService := auth.NewJWTService(&cfg.JWT)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userRepo, spaceshipRepo, jwtService)
	spaceshipHandler := handlers.NewSpaceshipHandler(spaceshipRepo, armamentRepo)

	// Setup routes
	router := routes.NewRouter(cfg, spaceshipHandler, authHandler, jwtService)
	engine := router.SetupRoutes()

	// Create HTTP server
	server := &http.Server{
		Addr:         cfg.GetServerAddress(),
		Handler:      engine,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Infof("Server starting on %s", cfg.GetServerAddress())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Start metrics server if enabled
	if cfg.Metrics.Enabled {
		go startMetricsServer(cfg, logger)
	}

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Errorf("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited")
}

// setupLogging configures the logging system
func setupLogging(cfg config.LoggingConfig) *logrus.Logger {
	logger := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Set log format
	if cfg.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	// Set output
	if cfg.Output == "stdout" {
		logger.SetOutput(os.Stdout)
	} else {
		// In production, you might want to write to files
		logger.SetOutput(os.Stdout)
	}

	return logger
}

// startMetricsServer starts the metrics server
func startMetricsServer(cfg *config.Config, logger *logrus.Logger) {
	metricsAddr := cfg.GetMetricsAddress()

	http.HandleFunc(cfg.Metrics.Path, func(w http.ResponseWriter, r *http.Request) {
		// This would typically serve Prometheus metrics
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, `# HELP imperial_fleet_info Information about the Imperial Fleet API
# TYPE imperial_fleet_info gauge
imperial_fleet_info{version="1.0.0",environment="%s"} 1

# HELP imperial_fleet_uptime_seconds Uptime of the Imperial Fleet API in seconds
# TYPE imperial_fleet_uptime_seconds counter
imperial_fleet_uptime_seconds %d

# HELP imperial_fleet_build_info Build information
# TYPE imperial_fleet_build_info gauge
imperial_fleet_build_info{version="1.0.0",go_version="1.24",build_time="2024-01-01T00:00:00Z"} 1
`, cfg.Server.Mode, int64(time.Since(time.Now()).Seconds()))
	})

	logger.Infof("Metrics server starting on %s", metricsAddr)
	if err := http.ListenAndServe(metricsAddr, nil); err != nil {
		logger.Errorf("Metrics server failed: %v", err)
	}
}
