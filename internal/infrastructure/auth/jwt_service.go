package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/pkg/config"
)

// JWTService handles JWT token operations
type JWTService struct {
	config *config.JWTConfig
}

// NewJWTService creates a new JWT service
func NewJWTService(config *config.JWTConfig) *JWTService {
	return &JWTService{
		config: config,
	}
}

// AccessTokenClaims represents the claims in an access token
type AccessTokenClaims struct {
	UserID   uint   `json:"user_id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Rank     string `json:"rank"`
	IsActive bool   `json:"is_active"`
	jwt.RegisteredClaims
}

// RefreshTokenClaims represents the claims in a refresh token
type RefreshTokenClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// GenerateAccessToken generates a new access token for the user
func (s *JWTService) GenerateAccessToken(user *entities.User) (string, error) {
	now := time.Now()
	expirationTime := now.Add(time.Duration(s.config.AccessTokenTTL) * time.Second)

	claims := &AccessTokenClaims{
		UserID:   user.ID,
		Email:    user.Email,
		Name:     user.Name,
		Rank:     user.Rank,
		IsActive: user.IsActive,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    s.config.Issuer,
			Audience:  []string{s.config.Audience},
			Subject:   fmt.Sprintf("user:%d", user.ID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Secret))
}

// GenerateRefreshToken generates a new refresh token for the user
func (s *JWTService) GenerateRefreshToken(user *entities.User) (string, error) {
	now := time.Now()
	expirationTime := now.Add(time.Duration(s.config.RefreshTokenTTL) * time.Second)

	claims := &RefreshTokenClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    s.config.Issuer,
			Audience:  []string{s.config.Audience},
			Subject:   fmt.Sprintf("refresh:%d", user.ID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Secret))
}

// ValidateAccessToken validates an access token and returns the claims
func (s *JWTService) ValidateAccessToken(tokenString string) (*AccessTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AccessTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*AccessTokenClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// ValidateRefreshToken validates a refresh token and returns the claims
func (s *JWTService) ValidateRefreshToken(tokenString string) (*RefreshTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &RefreshTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*RefreshTokenClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GetAccessTokenTTL returns the access token TTL in seconds
func (s *JWTService) GetAccessTokenTTL() int {
	return s.config.AccessTokenTTL
}

// GetRefreshTokenTTL returns the refresh token TTL in seconds
func (s *JWTService) GetRefreshTokenTTL() int {
	return s.config.RefreshTokenTTL
}

// ExtractTokenFromHeader extracts the token from the Authorization header
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is required")
	}

	const bearerPrefix = "Bearer "
	if len(authHeader) < len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
		return "", fmt.Errorf("authorization header must start with 'Bearer '")
	}

	token := authHeader[len(bearerPrefix):]
	if token == "" {
		return "", fmt.Errorf("token is required")
	}

	return token, nil
}

// TokenInfo represents information about a token
type TokenInfo struct {
	UserID    uint      `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Rank      string    `json:"rank"`
	IsActive  bool      `json:"is_active"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Subject   string    `json:"subject"`
	Audience  []string  `json:"audience"`
	Issuer    string    `json:"issuer"`
}

// GetTokenInfo extracts information from an access token without validating it
func (s *JWTService) GetTokenInfo(tokenString string) (*TokenInfo, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &AccessTokenClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*AccessTokenClaims); ok {
		return &TokenInfo{
			UserID:    claims.UserID,
			Email:     claims.Email,
			Name:      claims.Name,
			Rank:      claims.Rank,
			IsActive:  claims.IsActive,
			IssuedAt:  claims.IssuedAt.Time,
			ExpiresAt: claims.ExpiresAt.Time,
			Subject:   claims.Subject,
			Audience:  claims.Audience,
			Issuer:    claims.Issuer,
		}, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

// IsTokenExpired checks if a token is expired without validating the signature
func (s *JWTService) IsTokenExpired(tokenString string) (bool, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &AccessTokenClaims{})
	if err != nil {
		return true, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*AccessTokenClaims); ok {
		return claims.ExpiresAt.Before(time.Now()), nil
	}

	return true, fmt.Errorf("invalid token claims")
}
