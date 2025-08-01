package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/domain/repositories"
)

// UserRepositoryImpl implements the UserRepository interface
type UserRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &UserRepositoryImpl{
		db: db,
	}
}

// Create creates a new user
func (r *UserRepositoryImpl) Create(ctx context.Context, user *entities.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
			return fmt.Errorf("user with email %s already exists", user.Email)
		}
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// GetByID retrieves a user by ID
func (r *UserRepositoryImpl) GetByID(ctx context.Context, id uint) (*entities.User, error) {
	var user entities.User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}
	return &user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	var user entities.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user with email %s not found", email)
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return &user, nil
}

// List retrieves users with pagination
func (r *UserRepositoryImpl) List(ctx context.Context, page, limit int) ([]*entities.User, int64, error) {
	var users []*entities.User
	var total int64

	// Count total records
	if err := r.db.WithContext(ctx).Model(&entities.User{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Get users with pagination
	if err := r.db.WithContext(ctx).
		Offset(offset).
		Limit(limit).
		Order("name ASC").
		Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	return users, total, nil
}

// Update updates an existing user
func (r *UserRepositoryImpl) Update(ctx context.Context, user *entities.User) error {
	if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
			return fmt.Errorf("user with email %s already exists", user.Email)
		}
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

// Delete deletes a user by ID
func (r *UserRepositoryImpl) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&entities.User{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("user with ID %d not found", id)
	}
	return nil
}

// Exists checks if a user exists by ID
func (r *UserRepositoryImpl) Exists(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.User{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return count > 0, nil
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check user existence by email: %w", err)
	}
	return count > 0, nil
}

// ExistsByEmailExcludingID checks if a user exists by email excluding a specific ID
func (r *UserRepositoryImpl) ExistsByEmailExcludingID(ctx context.Context, email string, excludeID uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.User{}).
		Where("email = ? AND id != ?", email, excludeID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check user existence by email excluding ID: %w", err)
	}
	return count > 0, nil
}

// UpdatePassword updates user password
func (r *UserRepositoryImpl) UpdatePassword(ctx context.Context, userID uint, passwordHash string) error {
	result := r.db.WithContext(ctx).Model(&entities.User{}).
		Where("id = ?", userID).
		Update("password_hash", passwordHash)

	if result.Error != nil {
		return fmt.Errorf("failed to update password: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("user with ID %d not found", userID)
	}
	return nil
}

// UpdateLastLogin updates user's last login time
func (r *UserRepositoryImpl) UpdateLastLogin(ctx context.Context, userID uint) error {
	result := r.db.WithContext(ctx).Model(&entities.User{}).
		Where("id = ?", userID).
		Update("updated_at", time.Now().UTC())

	if result.Error != nil {
		return fmt.Errorf("failed to update last login: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("user with ID %d not found", userID)
	}
	return nil
}

// SetActive sets user active status
func (r *UserRepositoryImpl) SetActive(ctx context.Context, userID uint, isActive bool) error {
	result := r.db.WithContext(ctx).Model(&entities.User{}).
		Where("id = ?", userID).
		Update("is_active", isActive)

	if result.Error != nil {
		return fmt.Errorf("failed to set user active status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("user with ID %d not found", userID)
	}
	return nil
}

// GetActiveUsers retrieves all active users
func (r *UserRepositoryImpl) GetActiveUsers(ctx context.Context) ([]*entities.User, error) {
	var users []*entities.User
	if err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("name ASC").
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}
	return users, nil
}

// GetByRank retrieves users by rank
func (r *UserRepositoryImpl) GetByRank(ctx context.Context, rank string) ([]*entities.User, error) {
	var users []*entities.User
	if err := r.db.WithContext(ctx).
		Where("rank = ?", rank).
		Order("name ASC").
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get users by rank: %w", err)
	}
	return users, nil
}

// Search searches users by name or email
func (r *UserRepositoryImpl) Search(ctx context.Context, query string, page, limit int) ([]*entities.User, int64, error) {
	var users []*entities.User
	var total int64

	searchQuery := "%" + strings.ToLower(query) + "%"

	// Count total matching records
	if err := r.db.WithContext(ctx).Model(&entities.User{}).
		Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", searchQuery, searchQuery).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count search results: %w", err)
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Get matching users with pagination
	if err := r.db.WithContext(ctx).
		Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", searchQuery, searchQuery).
		Offset(offset).
		Limit(limit).
		Order("name ASC").
		Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to search users: %w", err)
	}

	return users, total, nil
}

// GetStats retrieves user statistics
func (r *UserRepositoryImpl) GetStats(ctx context.Context) (*repositories.UserStats, error) {
	stats := &repositories.UserStats{
		ByRank: make(map[string]int64),
	}

	// Get total users
	if err := r.db.WithContext(ctx).Model(&entities.User{}).Count(&stats.Total).Error; err != nil {
		return nil, fmt.Errorf("failed to count total users: %w", err)
	}

	// Get active users
	if err := r.db.WithContext(ctx).Model(&entities.User{}).
		Where("is_active = ?", true).
		Count(&stats.Active).Error; err != nil {
		return nil, fmt.Errorf("failed to count active users: %w", err)
	}

	stats.Inactive = stats.Total - stats.Active

	// Get users by rank
	var rankStats []struct {
		Rank  string `json:"rank"`
		Count int64  `json:"count"`
	}
	if err := r.db.WithContext(ctx).Model(&entities.User{}).
		Select("rank, COUNT(*) as count").
		Group("rank").
		Find(&rankStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get rank statistics: %w", err)
	}

	for _, stat := range rankStats {
		stats.ByRank[stat.Rank] = stat.Count
	}

	// Get recently joined users (last 30 days)
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	if err := r.db.WithContext(ctx).Model(&entities.User{}).
		Where("created_at >= ?", thirtyDaysAgo).
		Count(&stats.RecentlyJoined).Error; err != nil {
		return nil, fmt.Errorf("failed to count recently joined users: %w", err)
	}

	// Get total spaceships created by all users
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).
		Where("created_by IS NOT NULL").
		Count(&stats.TotalSpaceships).Error; err != nil {
		return nil, fmt.Errorf("failed to count total spaceships: %w", err)
	}

	return stats, nil
}

// GetRecentlyRegistered retrieves recently registered users
func (r *UserRepositoryImpl) GetRecentlyRegistered(ctx context.Context, limit int) ([]*entities.User, error) {
	var users []*entities.User
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get recently registered users: %w", err)
	}
	return users, nil
}
