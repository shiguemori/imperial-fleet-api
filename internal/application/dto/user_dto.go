package dto

import (
	"imperial-fleet-api/internal/domain/entities"
)

// UserResponse represents the user data returned in API responses
type UserResponse struct {
	ID        uint   `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Rank      string `json:"rank"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// FromEntity converts User entity to UserResponse
func (resp *UserResponse) FromEntity(user *entities.User) {
	resp.ID = user.ID
	resp.Email = user.Email
	resp.Name = user.Name
	resp.Rank = user.Rank
	resp.IsActive = user.IsActive
	resp.CreatedAt = user.CreatedAt.Format("2006-01-02T15:04:05Z")
	resp.UpdatedAt = user.UpdatedAt.Format("2006-01-02T15:04:05Z")
}

// UserSummaryResponse represents a summary response for user data
type UserSummaryResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Rank string `json:"rank"`
}

// FromEntity converts User entity to UserSummaryResponse
func (resp *UserSummaryResponse) FromEntity(user *entities.User) {
	resp.ID = user.ID
	resp.Name = user.Name
	resp.Rank = user.Rank
}

// UserCreateRequest represents the request to create a new user
type UserCreateRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=100"`
	Name     string `json:"name" validate:"required,min=1,max=255"`
	Rank     string `json:"rank" validate:"omitempty,max=100"`
}

// ToEntity converts UserCreateRequest to User entity
func (req *UserCreateRequest) ToEntity() (*entities.User, error) {
	return req.ToUserCreateRequest().ToEntity()
}

// ToUserCreateRequest converts to entities.UserCreateRequest
func (req *UserCreateRequest) ToUserCreateRequest() *entities.UserCreateRequest {
	return &entities.UserCreateRequest{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Rank:     req.Rank,
	}
}

// UserUpdateRequest represents the request to update a user
type UserUpdateRequest struct {
	Name     *string `json:"name" validate:"omitempty,min=1,max=255"`
	Rank     *string `json:"rank" validate:"omitempty,max=100"`
	IsActive *bool   `json:"is_active" validate:"omitempty"`
}

// ApplyToEntity applies the update request to an existing user entity
func (req *UserUpdateRequest) ApplyToEntity(user *entities.User) {
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Rank != nil {
		user.Rank = *req.Rank
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
}

// UserLoginRequest represents the login request
type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// ToEntity converts UserLoginRequest to entities.UserLoginRequest
func (req *UserLoginRequest) ToEntity() *entities.UserLoginRequest {
	return &entities.UserLoginRequest{
		Email:    req.Email,
		Password: req.Password,
	}
}

// UserLoginResponse represents the login response
type UserLoginResponse struct {
	AccessToken  string       `json:"access_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int          `json:"expires_in"`
	RefreshToken string       `json:"refresh_token,omitempty"`
	User         UserResponse `json:"user"`
}

// UserPasswordChangeRequest represents a password change request
type UserPasswordChangeRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=100"`
}

// UserListResponse represents the response for user listings
type UserListResponse struct {
	Data       []UserResponse     `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

// UserStatsResponse represents user statistics
type UserStatsResponse struct {
	Total           int64            `json:"total"`
	Active          int64            `json:"active"`
	Inactive        int64            `json:"inactive"`
	ByRank          map[string]int64 `json:"by_rank"`
	RecentlyJoined  int64            `json:"recently_joined"`
	TotalSpaceships int64            `json:"total_spaceships"`
}

// UserFilterRequest represents filtering options for user queries
type UserFilterRequest struct {
	Name     string `form:"name" json:"name"`
	Email    string `form:"email" json:"email"`
	Rank     string `form:"rank" json:"rank"`
	IsActive *bool  `form:"is_active" json:"is_active"`
	Page     int    `form:"page" json:"page" validate:"min=1"`
	Limit    int    `form:"limit" json:"limit" validate:"min=1,max=100"`
	Sort     string `form:"sort" json:"sort"`
	Order    string `form:"order" json:"order" validate:"oneof=asc desc"`
}

// ToEntity converts UserFilterRequest to entities.UserFilter
func (req *UserFilterRequest) ToEntity() *entities.UserFilter {
	filter := &entities.UserFilter{
		Name:     req.Name,
		Email:    req.Email,
		Rank:     req.Rank,
		IsActive: req.IsActive,
		Page:     req.Page,
		Limit:    req.Limit,
		Sort:     req.Sort,
		Order:    req.Order,
	}
	filter.SetDefaults()
	return filter
}

// UserSearchRequest represents a user search request
type UserSearchRequest struct {
	Query string `form:"q" json:"query" validate:"required,min=1"`
	Page  int    `form:"page" json:"page" validate:"min=1"`
	Limit int    `form:"limit" json:"limit" validate:"min=1,max=100"`
}

// UserProfileResponse represents the current user's profile
type UserProfileResponse struct {
	ID                uint   `json:"id"`
	Email             string `json:"email"`
	Name              string `json:"name"`
	Rank              string `json:"rank"`
	IsActive          bool   `json:"is_active"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
	SpaceshipsCreated int64  `json:"spaceships_created"`
	CanManageFleet    bool   `json:"can_manage_fleet"`
	CanDeleteShips    bool   `json:"can_delete_ships"`
}

// FromEntity converts User entity to UserProfileResponse
func (resp *UserProfileResponse) FromEntity(user *entities.User, spaceshipsCreated int64) {
	resp.ID = user.ID
	resp.Email = user.Email
	resp.Name = user.Name
	resp.Rank = user.Rank
	resp.IsActive = user.IsActive
	resp.CreatedAt = user.CreatedAt.Format("2006-01-02T15:04:05Z")
	resp.UpdatedAt = user.UpdatedAt.Format("2006-01-02T15:04:05Z")
	resp.SpaceshipsCreated = spaceshipsCreated
	resp.CanManageFleet = user.CanManageSpaceships()
	resp.CanDeleteShips = user.CanDeleteSpaceships()
}

// RefreshTokenRequest represents a token refresh request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// RefreshTokenResponse represents a token refresh response
type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
}
