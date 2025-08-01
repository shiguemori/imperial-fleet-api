package middleware

import (
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"imperial-fleet-api/pkg/errors"
	"imperial-fleet-api/pkg/utils"
)

// RateLimiter implements a token bucket rate limiter
type RateLimiter struct {
	visitors map[string]*Visitor
	mu       sync.RWMutex
	rate     time.Duration
	capacity int
}

// Visitor represents a client with rate limiting info
type Visitor struct {
	tokens   int
	lastSeen time.Time
	mu       sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	return &RateLimiter{
		visitors: make(map[string]*Visitor),
		rate:     time.Minute / time.Duration(requestsPerMinute),
		capacity: requestsPerMinute,
	}
}

// Allow checks if a request should be allowed
func (rl *RateLimiter) Allow(identifier string) bool {
	rl.mu.Lock()
	visitor, exists := rl.visitors[identifier]
	if !exists {
		visitor = &Visitor{
			tokens:   rl.capacity,
			lastSeen: time.Now(),
		}
		rl.visitors[identifier] = visitor
	}
	rl.mu.Unlock()

	visitor.mu.Lock()
	defer visitor.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(visitor.lastSeen)

	// Add tokens based on elapsed time
	tokensToAdd := int(elapsed / rl.rate)
	if tokensToAdd > 0 {
		visitor.tokens += tokensToAdd
		if visitor.tokens > rl.capacity {
			visitor.tokens = rl.capacity
		}
		visitor.lastSeen = now
	}

	// Check if request can be allowed
	if visitor.tokens > 0 {
		visitor.tokens--
		return true
	}

	return false
}

// GetTokens returns the current number of tokens for an identifier
func (rl *RateLimiter) GetTokens(identifier string) int {
	rl.mu.RLock()
	visitor, exists := rl.visitors[identifier]
	rl.mu.RUnlock()

	if !exists {
		return rl.capacity
	}

	visitor.mu.Lock()
	defer visitor.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(visitor.lastSeen)

	// Calculate current tokens
	tokensToAdd := int(elapsed / rl.rate)
	currentTokens := visitor.tokens + tokensToAdd
	if currentTokens > rl.capacity {
		currentTokens = rl.capacity
	}

	return currentTokens
}

// Cleanup removes old visitors
func (rl *RateLimiter) Cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	cutoff := time.Now().Add(-time.Hour) // Remove visitors not seen for 1 hour
	for identifier, visitor := range rl.visitors {
		visitor.mu.Lock()
		if visitor.lastSeen.Before(cutoff) {
			delete(rl.visitors, identifier)
		}
		visitor.mu.Unlock()
	}
}

// Global rate limiters
var (
	globalRateLimiter *RateLimiter
	authRateLimiter   *RateLimiter
	apiRateLimiter    *RateLimiter
)

// InitRateLimiters initializes the rate limiters
func InitRateLimiters() {
	globalRateLimiter = NewRateLimiter(1000) // 1000 requests per minute globally
	authRateLimiter = NewRateLimiter(10)     // 10 auth requests per minute per IP
	apiRateLimiter = NewRateLimiter(100)     // 100 API requests per minute per user

	// Start cleanup goroutine
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			globalRateLimiter.Cleanup()
			authRateLimiter.Cleanup()
			apiRateLimiter.Cleanup()
		}
	}()
}

// GlobalRateLimitMiddleware applies global rate limiting by IP
func GlobalRateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if globalRateLimiter == nil {
			InitRateLimiters()
		}

		clientIP := c.ClientIP()
		if !globalRateLimiter.Allow(clientIP) {
			c.Header("X-RateLimit-Limit", "1000")
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

			utils.SendError(c, errors.NewTooManyRequestsError("Too many requests. Please try again later."))
			c.Abort()
			return
		}

		// Add rate limit headers
		remaining := globalRateLimiter.GetTokens(clientIP)
		c.Header("X-RateLimit-Limit", "1000")
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

		c.Next()
	}
}

// AuthRateLimitMiddleware applies rate limiting to authentication endpoints
func AuthRateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if authRateLimiter == nil {
			InitRateLimiters()
		}

		clientIP := c.ClientIP()
		if !authRateLimiter.Allow(clientIP) {
			c.Header("X-RateLimit-Limit", "10")
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

			utils.SendError(c, errors.NewTooManyRequestsError("Too many authentication attempts. Please try again later."))
			c.Abort()
			return
		}

		// Add rate limit headers
		remaining := authRateLimiter.GetTokens(clientIP)
		c.Header("X-RateLimit-Limit", "10")
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

		c.Next()
	}
}

// APIRateLimitMiddleware applies rate limiting to API endpoints per user
func APIRateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if apiRateLimiter == nil {
			InitRateLimiters()
		}

		// Use user ID if authenticated, otherwise use IP
		identifier := c.ClientIP()
		if userID, exists := c.Get("user_id"); exists {
			identifier = fmt.Sprintf("user:%d", userID.(uint))
		}

		if !apiRateLimiter.Allow(identifier) {
			c.Header("X-RateLimit-Limit", "100")
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

			utils.SendError(c, errors.NewTooManyRequestsError("Too many API requests. Please try again later."))
			c.Abort()
			return
		}

		// Add rate limit headers
		remaining := apiRateLimiter.GetTokens(identifier)
		c.Header("X-RateLimit-Limit", "100")
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

		c.Next()
	}
}

// CustomRateLimitMiddleware creates a custom rate limiter
func CustomRateLimitMiddleware(requestsPerMinute int, keyFunc func(*gin.Context) string) gin.HandlerFunc {
	limiter := NewRateLimiter(requestsPerMinute)

	return func(c *gin.Context) {
		key := keyFunc(c)
		if !limiter.Allow(key) {
			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", requestsPerMinute))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

			utils.SendError(c, errors.NewTooManyRequestsError("Too many requests. Please try again later."))
			c.Abort()
			return
		}

		// Add rate limit headers
		remaining := limiter.GetTokens(key)
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", requestsPerMinute))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

		c.Next()
	}
}
