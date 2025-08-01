package middleware

import (
	"github.com/gin-gonic/gin"
	"strings"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/infrastructure/auth"
	"imperial-fleet-api/pkg/errors"
	"imperial-fleet-api/pkg/utils"
)

// AuthMiddleware creates a middleware for JWT authentication
func AuthMiddleware(jwtService *auth.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.SendError(c, errors.NewUnauthorizedError("Authorization header is required"))
			c.Abort()
			return
		}

		// Extract token from header
		token, err := auth.ExtractTokenFromHeader(authHeader)
		if err != nil {
			utils.SendError(c, errors.NewUnauthorizedError(err.Error()))
			c.Abort()
			return
		}

		// Validate token
		claims, err := jwtService.ValidateAccessToken(token)
		if err != nil {
			utils.SendError(c, errors.NewUnauthorizedError("Invalid or expired token"))
			c.Abort()
			return
		}

		// Check if user is active
		if !claims.IsActive {
			utils.SendError(c, errors.NewUnauthorizedError("Account is deactivated"))
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_name", claims.Name)
		c.Set("user_rank", claims.Rank)
		c.Set("user_is_active", claims.IsActive)

		c.Next()
	}
}

// OptionalAuthMiddleware creates a middleware for optional JWT authentication
// If a valid token is provided, user info is set in context
// If no token or invalid token, the request continues without user info
func OptionalAuthMiddleware(jwtService *auth.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		// Extract token from header
		token, err := auth.ExtractTokenFromHeader(authHeader)
		if err != nil {
			c.Next()
			return
		}

		// Validate token
		claims, err := jwtService.ValidateAccessToken(token)
		if err != nil {
			c.Next()
			return
		}

		// Check if user is active
		if !claims.IsActive {
			c.Next()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_name", claims.Name)
		c.Set("user_rank", claims.Rank)
		c.Set("user_is_active", claims.IsActive)

		c.Next()
	}
}

// RequireRankMiddleware creates a middleware that requires specific ranks
func RequireRankMiddleware(allowedRanks ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user rank from context (should be set by AuthMiddleware)
		userRank, exists := c.Get("user_rank")
		if !exists {
			utils.SendError(c, errors.NewUnauthorizedError("User not authenticated"))
			c.Abort()
			return
		}

		// Check if user rank is allowed
		rankStr := userRank.(string)
		for _, allowedRank := range allowedRanks {
			if strings.EqualFold(rankStr, allowedRank) {
				c.Next()
				return
			}
		}

		utils.SendError(c, errors.NewForbiddenError("Insufficient rank privileges"))
		c.Abort()
	}
}

// RequireHighRankMiddleware creates a middleware that requires high-ranking users
func RequireHighRankMiddleware() gin.HandlerFunc {
	highRanks := []string{
		string(entities.RankGeneral),
		string(entities.RankAdmiral),
		string(entities.RankGrandAdmiral),
		string(entities.RankDarkLord),
		string(entities.RankEmperor),
	}
	return RequireRankMiddleware(highRanks...)
}

// RequireDeletePermissionMiddleware creates a middleware that requires delete permissions
func RequireDeletePermissionMiddleware() gin.HandlerFunc {
	deleteRanks := []string{
		string(entities.RankColonel),
		string(entities.RankGeneral),
		string(entities.RankAdmiral),
		string(entities.RankGrandAdmiral),
		string(entities.RankDarkLord),
		string(entities.RankEmperor),
	}
	return RequireRankMiddleware(deleteRanks...)
}

// GetUserFromContext extracts user information from gin context
func GetUserFromContext(c *gin.Context) (*UserContext, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return nil, false
	}

	userEmail, _ := c.Get("user_email")
	userName, _ := c.Get("user_name")
	userRank, _ := c.Get("user_rank")
	userIsActive, _ := c.Get("user_is_active")

	return &UserContext{
		ID:       userID.(uint),
		Email:    userEmail.(string),
		Name:     userName.(string),
		Rank:     userRank.(string),
		IsActive: userIsActive.(bool),
	}, true
}

// UserContext represents user information in context
type UserContext struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Rank     string `json:"rank"`
	IsActive bool   `json:"is_active"`
}

// CanManageSpaceships checks if user can manage spaceships
func (u *UserContext) CanManageSpaceships() bool {
	return u.IsActive
}

// CanDeleteSpaceships checks if user can delete spaceships
func (u *UserContext) CanDeleteSpaceships() bool {
	deleteRanks := []string{
		string(entities.RankColonel),
		string(entities.RankGeneral),
		string(entities.RankAdmiral),
		string(entities.RankGrandAdmiral),
		string(entities.RankDarkLord),
		string(entities.RankEmperor),
	}

	for _, rank := range deleteRanks {
		if u.Rank == rank {
			return u.IsActive
		}
	}
	return false
}

// IsHighRank checks if user has high rank
func (u *UserContext) IsHighRank() bool {
	highRanks := []string{
		string(entities.RankGeneral),
		string(entities.RankAdmiral),
		string(entities.RankGrandAdmiral),
		string(entities.RankDarkLord),
		string(entities.RankEmperor),
	}

	for _, rank := range highRanks {
		if u.Rank == rank {
			return true
		}
	}
	return false
}
