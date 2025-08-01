package database

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/domain/repositories"
)

// ArmamentRepositoryImpl implements the ArmamentRepository interface
type ArmamentRepositoryImpl struct {
	db *gorm.DB
}

// NewArmamentRepository creates a new armament repository
func NewArmamentRepository(db *gorm.DB) repositories.ArmamentRepository {
	return &ArmamentRepositoryImpl{
		db: db,
	}
}

// Create creates a new armament
func (r *ArmamentRepositoryImpl) Create(ctx context.Context, armament *entities.Armament) error {
	if err := r.db.WithContext(ctx).Create(armament).Error; err != nil {
		return fmt.Errorf("failed to create armament: %w", err)
	}
	return nil
}

// CreateBulk creates multiple armaments
func (r *ArmamentRepositoryImpl) CreateBulk(ctx context.Context, armaments []*entities.Armament) error {
	if len(armaments) == 0 {
		return nil
	}

	if err := r.db.WithContext(ctx).Create(&armaments).Error; err != nil {
		return fmt.Errorf("failed to create armaments in bulk: %w", err)
	}
	return nil
}

// GetByID retrieves an armament by ID
func (r *ArmamentRepositoryImpl) GetByID(ctx context.Context, id uint) (*entities.Armament, error) {
	var armament entities.Armament
	if err := r.db.WithContext(ctx).
		Preload("Spaceship").
		First(&armament, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("armament with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to get armament by ID: %w", err)
	}
	return &armament, nil
}

// GetBySpaceshipID retrieves all armaments for a spaceship
func (r *ArmamentRepositoryImpl) GetBySpaceshipID(ctx context.Context, spaceshipID uint) ([]*entities.Armament, error) {
	var armaments []*entities.Armament
	if err := r.db.WithContext(ctx).
		Where("spaceship_id = ?", spaceshipID).
		Order("title ASC").
		Find(&armaments).Error; err != nil {
		return nil, fmt.Errorf("failed to get armaments by spaceship ID: %w", err)
	}
	return armaments, nil
}

// List retrieves armaments with pagination
func (r *ArmamentRepositoryImpl) List(ctx context.Context, page, limit int) ([]*entities.Armament, int64, error) {
	var armaments []*entities.Armament
	var total int64

	// Count total records
	if err := r.db.WithContext(ctx).Model(&entities.Armament{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count armaments: %w", err)
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Get armaments with pagination
	if err := r.db.WithContext(ctx).
		Preload("Spaceship").
		Offset(offset).
		Limit(limit).
		Order("title ASC").
		Find(&armaments).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list armaments: %w", err)
	}

	return armaments, total, nil
}

// Update updates an existing armament
func (r *ArmamentRepositoryImpl) Update(ctx context.Context, armament *entities.Armament) error {
	if err := r.db.WithContext(ctx).Save(armament).Error; err != nil {
		return fmt.Errorf("failed to update armament: %w", err)
	}
	return nil
}

// Delete deletes an armament by ID
func (r *ArmamentRepositoryImpl) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&entities.Armament{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete armament: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("armament with ID %d not found", id)
	}
	return nil
}

// DeleteBySpaceshipID deletes all armaments for a spaceship
func (r *ArmamentRepositoryImpl) DeleteBySpaceshipID(ctx context.Context, spaceshipID uint) error {
	if err := r.db.WithContext(ctx).
		Where("spaceship_id = ?", spaceshipID).
		Delete(&entities.Armament{}).Error; err != nil {
		return fmt.Errorf("failed to delete armaments by spaceship ID: %w", err)
	}
	return nil
}

// Exists checks if an armament exists by ID
func (r *ArmamentRepositoryImpl) Exists(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.Armament{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check armament existence: %w", err)
	}
	return count > 0, nil
}

// GetByTitle retrieves armaments by title
func (r *ArmamentRepositoryImpl) GetByTitle(ctx context.Context, title string) ([]*entities.Armament, error) {
	var armaments []*entities.Armament
	if err := r.db.WithContext(ctx).
		Where("LOWER(title) LIKE ?", "%"+strings.ToLower(title)+"%").
		Preload("Spaceship").
		Order("title ASC").
		Find(&armaments).Error; err != nil {
		return nil, fmt.Errorf("failed to get armaments by title: %w", err)
	}
	return armaments, nil
}

// GetStats retrieves armament statistics
func (r *ArmamentRepositoryImpl) GetStats(ctx context.Context) (*repositories.ArmamentStats, error) {
	stats := &repositories.ArmamentStats{
		ByType: make(map[string]*repositories.ArmamentStat),
	}

	// Get total armaments
	if err := r.db.WithContext(ctx).Model(&entities.Armament{}).Count(&stats.Total).Error; err != nil {
		return nil, fmt.Errorf("failed to count total armaments: %w", err)
	}

	// Get unique types
	if err := r.db.WithContext(ctx).Model(&entities.Armament{}).
		Distinct("title").
		Count(&stats.UniqueTypes).Error; err != nil {
		return nil, fmt.Errorf("failed to count unique armament types: %w", err)
	}

	// Get total quantity
	var totalQuantity struct {
		Total int64 `json:"total"`
	}
	if err := r.db.WithContext(ctx).Model(&entities.Armament{}).
		Select("SUM(quantity) as total").
		Scan(&totalQuantity).Error; err != nil {
		return nil, fmt.Errorf("failed to get total quantity: %w", err)
	}
	stats.TotalQuantity = totalQuantity.Total

	// Calculate average per ship
	var spaceshipCount int64
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).Count(&spaceshipCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count spaceships: %w", err)
	}
	if spaceshipCount > 0 {
		stats.AveragePerShip = float64(stats.Total) / float64(spaceshipCount)
	}

	// Get statistics by type
	var typeStats []struct {
		Title         string `json:"title"`
		Count         int64  `json:"count"`
		TotalQuantity int64  `json:"total_quantity"`
		MaxQuantity   int    `json:"max_quantity"`
		MinQuantity   int    `json:"min_quantity"`
	}
	if err := r.db.WithContext(ctx).Model(&entities.Armament{}).
		Select("title, COUNT(*) as count, SUM(quantity) as total_quantity, MAX(quantity) as max_quantity, MIN(quantity) as min_quantity").
		Group("title").
		Find(&typeStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get type statistics: %w", err)
	}

	for _, stat := range typeStats {
		armamentStat := &repositories.ArmamentStat{
			Title:         stat.Title,
			Count:         stat.Count,
			TotalQuantity: stat.TotalQuantity,
			MaxQuantity:   stat.MaxQuantity,
			MinQuantity:   stat.MinQuantity,
		}
		if stat.Count > 0 {
			armamentStat.AverageQty = float64(stat.TotalQuantity) / float64(stat.Count)
		}
		stats.ByType[stat.Title] = armamentStat
	}

	// Get most common armaments
	mostCommon, err := r.GetMostCommon(ctx, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get most common armaments: %w", err)
	}
	stats.MostCommon = mostCommon

	// Get least common armaments (reverse order)
	var leastCommon []*repositories.ArmamentUsage
	if len(mostCommon) > 0 {
		// Reverse the slice for least common
		for i := len(mostCommon) - 1; i >= 0 && len(leastCommon) < 5; i-- {
			leastCommon = append(leastCommon, mostCommon[i])
		}
	}
	stats.LeastCommon = leastCommon

	return stats, nil
}

// GetMostCommon retrieves the most commonly used armaments
func (r *ArmamentRepositoryImpl) GetMostCommon(ctx context.Context, limit int) ([]*repositories.ArmamentUsage, error) {
	var results []struct {
		Title         string `json:"title"`
		UsageCount    int64  `json:"usage_count"`
		TotalQuantity int64  `json:"total_quantity"`
	}

	if err := r.db.WithContext(ctx).Model(&entities.Armament{}).
		Select("title, COUNT(*) as usage_count, SUM(quantity) as total_quantity").
		Group("title").
		Order("usage_count DESC, total_quantity DESC").
		Limit(limit).
		Find(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to get most common armaments: %w", err)
	}

	// Get total spaceships for percentage calculation
	var totalSpaceships int64
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).Count(&totalSpaceships).Error; err != nil {
		return nil, fmt.Errorf("failed to count total spaceships: %w", err)
	}

	usage := make([]*repositories.ArmamentUsage, len(results))
	for i, result := range results {
		percentage := float64(0)
		if totalSpaceships > 0 {
			percentage = (float64(result.UsageCount) / float64(totalSpaceships)) * 100
		}

		usage[i] = &repositories.ArmamentUsage{
			Title:         result.Title,
			UsageCount:    result.UsageCount,
			TotalQuantity: result.TotalQuantity,
			Percentage:    percentage,
		}
	}

	return usage, nil
}

// GetBySpaceshipClass retrieves armaments used by spaceships of a specific class
func (r *ArmamentRepositoryImpl) GetBySpaceshipClass(ctx context.Context, class string) ([]*entities.Armament, error) {
	var armaments []*entities.Armament
	if err := r.db.WithContext(ctx).
		Joins("JOIN spaceships ON armaments.spaceship_id = spaceships.id").
		Where("spaceships.class = ?", class).
		Preload("Spaceship").
		Order("armaments.title ASC").
		Find(&armaments).Error; err != nil {
		return nil, fmt.Errorf("failed to get armaments by spaceship class: %w", err)
	}
	return armaments, nil
}

// UpdateQuantity updates the quantity of an armament
func (r *ArmamentRepositoryImpl) UpdateQuantity(ctx context.Context, id uint, quantity int) error {
	result := r.db.WithContext(ctx).Model(&entities.Armament{}).
		Where("id = ?", id).
		Update("quantity", quantity)

	if result.Error != nil {
		return fmt.Errorf("failed to update armament quantity: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("armament with ID %d not found", id)
	}
	return nil
}

// ReplaceSpaceshipArmaments replaces all armaments for a spaceship
func (r *ArmamentRepositoryImpl) ReplaceSpaceshipArmaments(ctx context.Context, spaceshipID uint, armaments []*entities.Armament) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete existing armaments
		if err := tx.Where("spaceship_id = ?", spaceshipID).Delete(&entities.Armament{}).Error; err != nil {
			return fmt.Errorf("failed to delete existing armaments: %w", err)
		}

		// Create new armaments if any
		if len(armaments) > 0 {
			for _, armament := range armaments {
				armament.SpaceshipID = spaceshipID
			}
			if err := tx.Create(&armaments).Error; err != nil {
				return fmt.Errorf("failed to create new armaments: %w", err)
			}
		}

		return nil
	})
}
