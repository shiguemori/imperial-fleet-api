package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/opentracing/opentracing-go/log"

	"imperial-fleet-api/internal/application/dto"
	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/domain/repositories"
	"imperial-fleet-api/internal/infrastructure/auth"
	"imperial-fleet-api/pkg/errors"
	"imperial-fleet-api/pkg/utils"
)

// AuthHandler handles HTTP requests for authentication
type AuthHandler struct {
	userRepo      repositories.UserRepository
	spaceshipRepo repositories.SpaceshipRepository
	jwtService    *auth.JWTService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(userRepo repositories.UserRepository, spaceshipRepo repositories.SpaceshipRepository, jwtService *auth.JWTService) *AuthHandler {
	return &AuthHandler{
		userRepo:      userRepo,
		spaceshipRepo: spaceshipRepo,
		jwtService:    jwtService,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user in the Imperial Fleet
// @Tags auth
// @Accept json
// @Produce json
// @Param user body dto.UserCreateRequest true "User registration data"
// @Success 201 {object} dto.UserResponse
// @Failure 400 {object} errors.AppError
// @Failure 409 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var request dto.UserCreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid request body"))
		return
	}

	// Validate request
	if err := utils.ValidateStruct(&request); err != nil {
		utils.SendError(c, err)
		return
	}

	// Check if user already exists
	exists, err := h.userRepo.ExistsByEmail(c.Request.Context(), request.Email)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to check user existence"))
		return
	}
	if exists {
		utils.SendError(c, errors.NewConflictError("user", "email already exists"))
		return
	}

	// Convert to entity
	user, err := request.ToEntity()
	if err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid user data"))
		return
	}

	// Create user
	if err := h.userRepo.Create(c.Request.Context(), user); err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to create user"))
		return
	}

	// Convert to response
	var response dto.UserResponse
	response.FromEntity(user)

	utils.SendCreated(c, response)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body dto.UserLoginRequest true "Login credentials"
// @Success 200 {object} dto.UserLoginResponse
// @Failure 400 {object} errors.AppError
// @Failure 401 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var request dto.UserLoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid request body"))
		return
	}

	// Validate request
	if err := utils.ValidateStruct(&request); err != nil {
		utils.SendError(c, err)
		return
	}

	// Get user by email
	user, err := h.userRepo.GetByEmail(c.Request.Context(), request.Email)
	if err != nil {
		utils.SendError(c, errors.NewUnauthorizedError("Invalid email or password"))
		return
	}

	// Check if user is active
	if !user.IsActive {
		utils.SendError(c, errors.NewUnauthorizedError("Account is deactivated"))
		return
	}

	// Verify password
	if !user.CheckPassword(request.Password) {
		utils.SendError(c, errors.NewUnauthorizedError("Invalid email or password"))
		return
	}

	// Generate tokens
	accessToken, err := h.jwtService.GenerateAccessToken(user)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to generate access token"))
		return
	}

	refreshToken, err := h.jwtService.GenerateRefreshToken(user)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to generate refresh token"))
		return
	}

	// Update last login
	if err = h.userRepo.UpdateLastLogin(c.Request.Context(), user.ID); err != nil {
		// Log error but don't fail the request
		log.Error(err)
	}

	// Create response
	response := dto.UserLoginResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    h.jwtService.GetAccessTokenTTL(),
		RefreshToken: refreshToken,
	}
	response.User.FromEntity(user)

	utils.SendSuccess(c, response)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Generate a new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param token body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} dto.RefreshTokenResponse
// @Failure 400 {object} errors.AppError
// @Failure 401 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var request dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid request body"))
		return
	}

	// Validate request
	if err := utils.ValidateStruct(&request); err != nil {
		utils.SendError(c, err)
		return
	}

	// Validate refresh token
	claims, err := h.jwtService.ValidateRefreshToken(request.RefreshToken)
	if err != nil {
		utils.SendError(c, errors.NewUnauthorizedError("Invalid refresh token"))
		return
	}

	// Get user
	user, err := h.userRepo.GetByID(c.Request.Context(), claims.UserID)
	if err != nil {
		utils.SendError(c, errors.NewUnauthorizedError("User not found"))
		return
	}

	// Check if user is still active
	if !user.IsActive {
		utils.SendError(c, errors.NewUnauthorizedError("Account is deactivated"))
		return
	}

	// Generate new access token
	accessToken, err := h.jwtService.GenerateAccessToken(user)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to generate access token"))
		return
	}

	// Optionally generate new refresh token
	newRefreshToken, err := h.jwtService.GenerateRefreshToken(user)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to generate refresh token"))
		return
	}

	response := dto.RefreshTokenResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    h.jwtService.GetAccessTokenTTL(),
		RefreshToken: newRefreshToken,
	}

	utils.SendSuccess(c, response)
}

// GetProfile godoc
// @Summary Get current user profile
// @Description Get the profile of the currently authenticated user
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} dto.UserProfileResponse
// @Failure 401 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		utils.SendError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	// Get user
	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uint))
	if err != nil {
		utils.SendError(c, errors.NewNotFoundError("user"))
		return
	}

	// Get user's spaceship count
	filter := &entities.SpaceshipFilter{Page: 1, Limit: 1}
	_, spaceshipsCreated, err := h.spaceshipRepo.GetCreatedByUser(c.Request.Context(), user.ID, filter)
	if err != nil {
		spaceshipsCreated = 0 // Don't fail the request
	}

	// Create response
	var response dto.UserProfileResponse
	response.FromEntity(user, spaceshipsCreated)

	utils.SendSuccess(c, response)
}

// UpdateProfile godoc
// @Summary Update current user profile
// @Description Update the profile of the currently authenticated user
// @Tags auth
// @Accept json
// @Produce json
// @Param user body dto.UserUpdateRequest true "Updated user data"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} errors.AppError
// @Failure 401 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/auth/profile [put]
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.SendError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	var request dto.UserUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid request body"))
		return
	}

	// Validate request
	if err := utils.ValidateStruct(&request); err != nil {
		utils.SendError(c, err)
		return
	}

	// Get user
	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uint))
	if err != nil {
		utils.SendError(c, errors.NewNotFoundError("user"))
		return
	}

	// Apply updates
	request.ApplyToEntity(user)

	// Update user
	if err := h.userRepo.Update(c.Request.Context(), user); err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to update profile"))
		return
	}

	// Convert to response
	var response dto.UserResponse
	response.FromEntity(user)

	utils.SendSuccess(c, response)
}

// ChangePassword godoc
// @Summary Change user password
// @Description Change the password of the currently authenticated user
// @Tags auth
// @Accept json
// @Produce json
// @Param password body dto.UserPasswordChangeRequest true "Password change data"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} errors.AppError
// @Failure 401 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/auth/change-password [post]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.SendError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	var request dto.UserPasswordChangeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid request body"))
		return
	}

	// Validate request
	if err := utils.ValidateStruct(&request); err != nil {
		utils.SendError(c, err)
		return
	}

	// Get user
	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uint))
	if err != nil {
		utils.SendError(c, errors.NewNotFoundError("user"))
		return
	}

	// Verify current password
	if !user.CheckPassword(request.CurrentPassword) {
		utils.SendError(c, errors.NewUnauthorizedError("Current password is incorrect"))
		return
	}

	// Set new password
	if err := user.SetPassword(request.NewPassword); err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to hash new password"))
		return
	}

	// Update password in database
	if err := h.userRepo.UpdatePassword(c.Request.Context(), user.ID, user.PasswordHash); err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to update password"))
		return
	}

	utils.SendSuccessWithMessage(c, nil, "Password changed successfully")
}

// Logout godoc
// @Summary Logout user
// @Description Logout the current user (client should discard tokens)
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} dto.SuccessResponse
// @Security BearerAuth
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	// In a stateless JWT implementation, logout is handled client-side
	// The client should simply discard the tokens
	// In a more sophisticated implementation, you might maintain a blacklist of tokens
	utils.SendSuccessWithMessage(c, nil, "Logged out successfully")
}
