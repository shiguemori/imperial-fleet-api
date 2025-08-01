package repositories

import (
	"context"
	"imperial-fleet-api/internal/domain/entities"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *entities.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uint) (*entities.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*entities.User, error)

	// List retrieves users with pagination
	List(ctx context.Context, page, limit int) ([]*entities.User, int64, error)

	// Update updates an existing user
	Update(ctx context.Context, user *entities.User) error

	// Delete deletes a user by ID
	Delete(ctx context.Context, id uint) error

	// Exists checks if a user exists by ID
	Exists(ctx context.Context, id uint) (bool, error)

	// ExistsByEmail checks if a user exists by email
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// ExistsByEmailExcludingID checks if a user exists by email excluding a specific ID
	ExistsByEmailExcludingID(ctx context.Context, email string, excludeID uint) (bool, error)

	// UpdatePassword updates user password
	UpdatePassword(ctx context.Context, userID uint, passwordHash string) error

	// UpdateLastLogin updates user's last login time
	UpdateLastLogin(ctx context.Context, userID uint) error

	// SetActive sets user active status
	SetActive(ctx context.Context, userID uint, isActive bool) error

	// GetActiveUsers retrieves all active users
	GetActiveUsers(ctx context.Context) ([]*entities.User, error)

	// GetByRank retrieves users by rank
	GetByRank(ctx context.Context, rank string) ([]*entities.User, error)

	// Search searches users by name or email
	Search(ctx context.Context, query string, page, limit int) ([]*entities.User, int64, error)

	// GetStats retrieves user statistics
	GetStats(ctx context.Context) (*UserStats, error)

	// GetRecentlyRegistered retrieves recently registered users
	GetRecentlyRegistered(ctx context.Context, limit int) ([]*entities.User, error)
}

// UserStats represents statistics about users
type UserStats struct {
	Total           int64            `json:"total"`
	Active          int64            `json:"active"`
	Inactive        int64            `json:"inactive"`
	ByRank          map[string]int64 `json:"by_rank"`
	RecentlyJoined  int64            `json:"recently_joined"`  // Last 30 days
	TotalSpaceships int64            `json:"total_spaceships"` // Total spaceships created by all users
}

// UserFilter represents filters for user queries
type UserFilter struct {
	Name     string `form:"name" json:"name"`
	Email    string `form:"email" json:"email"`
	Rank     string `form:"rank" json:"rank"`
	IsActive *bool  `form:"is_active" json:"is_active"`
	Page     int    `form:"page" json:"page" validate:"min=1"`
	Limit    int    `form:"limit" json:"limit" validate:"min=1,max=100"`
	Sort     string `form:"sort" json:"sort"`
	Order    string `form:"order" json:"order" validate:"oneof=asc desc"`
}

// SetDefaults sets default values for the filter
func (f *UserFilter) SetDefaults() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = 10
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Sort == "" {
		f.Sort = "name"
	}
	if f.Order == "" {
		f.Order = "asc"
	}
}

// GetOffset calculates the offset for pagination
func (f *UserFilter) GetOffset() int {
	return (f.Page - 1) * f.Limit
}

// UserSearchCriteria represents advanced search criteria for users
type UserSearchCriteria struct {
	Query         string  `json:"query"` // Search in name and email
	Rank          string  `json:"rank"`
	IsActive      *bool   `json:"is_active"`
	CreatedAfter  *string `json:"created_after"`
	CreatedBefore *string `json:"created_before"`
	HasSpaceships *bool   `json:"has_spaceships"` // Users who have created spaceships
	Page          int     `json:"page"`
	Limit         int     `json:"limit"`
	Sort          string  `json:"sort"`
	Order         string  `json:"order"`
}

// SetDefaults sets default values for search criteria
func (sc *UserSearchCriteria) SetDefaults() {
	if sc.Page < 1 {
		sc.Page = 1
	}
	if sc.Limit < 1 {
		sc.Limit = 10
	}
	if sc.Limit > 100 {
		sc.Limit = 100
	}
	if sc.Sort == "" {
		sc.Sort = "name"
	}
	if sc.Order == "" {
		sc.Order = "asc"
	}
}

// GetOffset calculates the offset for pagination
func (sc *UserSearchCriteria) GetOffset() int {
	return (sc.Page - 1) * sc.Limit
}
