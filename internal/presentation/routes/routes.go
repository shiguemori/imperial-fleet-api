package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"imperial-fleet-api/internal/infrastructure/auth"
	"imperial-fleet-api/internal/presentation/handlers"
	"imperial-fleet-api/internal/presentation/middleware"
	"imperial-fleet-api/pkg/config"
)

// Router holds all the dependencies needed for routing
type Router struct {
	config           *config.Config
	spaceshipHandler *handlers.SpaceshipHandler
	authHandler      *handlers.AuthHandler
	jwtService       *auth.JWTService
}

// NewRouter creates a new router with all dependencies
func NewRouter(
	config *config.Config,
	spaceshipHandler *handlers.SpaceshipHandler,
	authHandler *handlers.AuthHandler,
	jwtService *auth.JWTService,
) *Router {
	return &Router{
		config:           config,
		spaceshipHandler: spaceshipHandler,
		authHandler:      authHandler,
		jwtService:       jwtService,
	}
}

// SetupRoutes configures all routes and middleware
func (r *Router) SetupRoutes() *gin.Engine {
	// Set Gin mode
	gin.SetMode(r.config.Server.Mode)

	// Create Gin engine
	engine := gin.New()

	// Global middleware
	engine.Use(middleware.CORSMiddleware())
	engine.Use(middleware.SecurityHeadersMiddleware())
	engine.Use(middleware.RequestIDMiddleware())
	engine.Use(middleware.GlobalRateLimitMiddleware())
	engine.Use(gin.Recovery())

	// Health check endpoint (no rate limiting)
	engine.GET("/health", r.healthCheck)
	engine.GET("/health/ready", r.readinessCheck)
	engine.GET("/health/live", r.livenessCheck)

	// API version 1
	v1 := engine.Group("/api/v1")
	{
		// Authentication routes
		auth := v1.Group("/auth")
		auth.Use(middleware.AuthRateLimitMiddleware())
		{
			auth.POST("/register", r.authHandler.Register)
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/refresh", r.authHandler.RefreshToken)

			// Protected auth routes
			authProtected := auth.Group("")
			authProtected.Use(middleware.AuthMiddleware(r.jwtService))
			{
				authProtected.GET("/profile", r.authHandler.GetProfile)
				authProtected.PUT("/profile", r.authHandler.UpdateProfile)
				authProtected.POST("/change-password", r.authHandler.ChangePassword)
				authProtected.POST("/logout", r.authHandler.Logout)
			}
		}

		// Spaceship routes
		spaceships := v1.Group("/spaceships")
		spaceships.Use(middleware.APIRateLimitMiddleware())
		{
			// Public routes (with optional auth)
			spaceships.GET("", middleware.OptionalAuthMiddleware(r.jwtService), r.spaceshipHandler.ListSpaceships)
			spaceships.GET("/stats", r.spaceshipHandler.GetSpaceshipStats)
			spaceships.GET("/:id", middleware.OptionalAuthMiddleware(r.jwtService), r.spaceshipHandler.GetSpaceship)

			// Protected routes (require authentication)
			spaceshipsProtected := spaceships.Group("")
			spaceshipsProtected.Use(middleware.AuthMiddleware(r.jwtService))
			{
				spaceshipsProtected.POST("", r.spaceshipHandler.CreateSpaceship)
				spaceshipsProtected.PUT("/:id", r.spaceshipHandler.UpdateSpaceship)

				// Delete requires special permissions
				spaceshipsProtected.DELETE("/:id",
					middleware.RequireDeletePermissionMiddleware(),
					r.spaceshipHandler.DeleteSpaceship)
			}
		}
	}

	// Admin routes (require high rank)
	admin := engine.Group("/admin")
	admin.Use(middleware.AuthMiddleware(r.jwtService))
	admin.Use(middleware.RequireHighRankMiddleware())
	{
		admin.GET("/stats", r.adminStats)
		admin.GET("/users", r.adminListUsers)
		admin.GET("/system", r.systemInfo)
	}

	// Metrics endpoint (no authentication required)
	engine.GET("/metrics", r.metricsHandler)

	// API documentation
	engine.GET("/docs/*any", r.swaggerHandler)

	// Catch-all for undefined routes
	engine.NoRoute(r.notFoundHandler)

	return engine
}

// healthCheck provides basic health check
func (r *Router) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"version":   "1.0.0",
		"service":   "imperial-fleet-api",
	})
}

// readinessCheck checks if the service is ready to serve requests
func (r *Router) readinessCheck(c *gin.Context) {
	// Check database connectivity
	// In a real implementation, you would check all dependencies
	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"checks": gin.H{
			"database": "ok",
			"auth":     "ok",
		},
	})
}

// livenessCheck checks if the service is alive
func (r *Router) livenessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "alive",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// adminStats provides admin statistics
func (r *Router) adminStats(c *gin.Context) {
	// This would typically fetch real statistics
	c.JSON(http.StatusOK, gin.H{
		"users": gin.H{
			"total":  100,
			"active": 85,
		},
		"spaceships": gin.H{
			"total":       50,
			"operational": 35,
			"damaged":     10,
			"maintenance": 5,
		},
		"system": gin.H{
			"uptime": "24h",
			"memory": "512MB",
			"cpu":    "15%",
		},
	})
}

// adminListUsers provides admin user listing
func (r *Router) adminListUsers(c *gin.Context) {
	// This would typically fetch real user data
	c.JSON(http.StatusOK, gin.H{
		"users": []gin.H{
			{
				"id":        1,
				"email":     "vader@empire.com",
				"name":      "Darth Vader",
				"rank":      "Dark Lord",
				"is_active": true,
			},
		},
		"total": 1,
	})
}

// systemInfo provides system information
func (r *Router) systemInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version":     "1.0.0",
		"go_version":  "1.24",
		"build_time":  "2024-01-01T00:00:00Z",
		"git_commit":  "abc123",
		"environment": r.config.Server.Mode,
	})
}

// metricsHandler provides Prometheus metrics
func (r *Router) metricsHandler(c *gin.Context) {
	// This would typically use Prometheus metrics
	c.String(http.StatusOK, `# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",status="200"} 100
http_requests_total{method="POST",status="201"} 50
http_requests_total{method="PUT",status="200"} 25
http_requests_total{method="DELETE",status="200"} 10

# HELP http_request_duration_seconds HTTP request duration in seconds
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{le="0.1"} 80
http_request_duration_seconds_bucket{le="0.5"} 150
http_request_duration_seconds_bucket{le="1.0"} 180
http_request_duration_seconds_bucket{le="+Inf"} 185
http_request_duration_seconds_sum 45.5
http_request_duration_seconds_count 185

# HELP imperial_fleet_spaceships_total Total number of spaceships
# TYPE imperial_fleet_spaceships_total gauge
imperial_fleet_spaceships_total 50

# HELP imperial_fleet_users_total Total number of users
# TYPE imperial_fleet_users_total gauge
imperial_fleet_users_total 100
`)
}

// swaggerHandler serves API documentation
func (r *Router) swaggerHandler(c *gin.Context) {
	// This would typically serve Swagger UI
	c.JSON(http.StatusOK, gin.H{
		"message": "API Documentation",
		"swagger": "/docs/swagger.json",
		"redoc":   "/docs/redoc.html",
	})
}

// notFoundHandler handles 404 errors
func (r *Router) notFoundHandler(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{
		"type":     "not-found-error",
		"title":    "Endpoint Not Found",
		"status":   404,
		"detail":   "The requested endpoint does not exist",
		"instance": c.Request.URL.Path,
	})
}
