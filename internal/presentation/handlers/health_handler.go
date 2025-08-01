package handlers

import (
	"github.com/gin-gonic/gin"
	"imperial-fleet-api/pkg/health"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	healthManager *health.Manager
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(healthManager *health.Manager) *HealthHandler {
	return &HealthHandler{
		healthManager: healthManager,
	}
}

// Health godoc
// @Summary Health check
// @Description Get application health status
// @Tags monitoring
// @Produce json
// @Success 200 {object} health.Response
// @Success 503 {object} health.Response
// @Router /health [get]
func (h *HealthHandler) Health() gin.HandlerFunc {
	return h.healthManager.Handler()
}

// Readiness godoc
// @Summary Readiness check
// @Description Check if application is ready to serve traffic
// @Tags monitoring
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Success 503 {object} map[string]interface{}
// @Router /ready [get]
func (h *HealthHandler) Readiness() gin.HandlerFunc {
	return h.healthManager.ReadinessHandler()
}

// Liveness godoc
// @Summary Liveness check
// @Description Check if application is alive
// @Tags monitoring
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /live [get]
func (h *HealthHandler) Liveness() gin.HandlerFunc {
	return h.healthManager.LivenessHandler()
}
