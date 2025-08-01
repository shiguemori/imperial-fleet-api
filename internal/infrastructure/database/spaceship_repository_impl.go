package database

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/domain/repositories"
)

// SpaceshipRepositoryImpl implements the SpaceshipRepository interface
type SpaceshipRepositoryImpl struct {
	db *gorm.DB
}

// NewSpaceshipRepository creates a new spaceship repository
func NewSpaceshipRepository(db *gorm.DB) repositories.SpaceshipRepository {
	return &SpaceshipRepositoryImpl{
		db: db,
	}
}

// Create creates a new spaceship
func (r *SpaceshipRepositoryImpl) Create(ctx context.Context, spaceship *entities.Spaceship) error {
	if err := r.db.WithContext(ctx).Create(spaceship).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
			return fmt.Errorf("spaceship with name %s already exists", spaceship.Name)
		}
		return fmt.Errorf("failed to create spaceship: %w", err)
	}
	return nil
}

// GetByID retrieves a spaceship by its ID
func (r *SpaceshipRepositoryImpl) GetByID(ctx context.Context, id uint) (*entities.Spaceship, error) {
	var spaceship entities.Spaceship
	if err := r.db.WithContext(ctx).
		Preload("Armaments").
		Preload("Creator").
		Preload("Updater").
		First(&spaceship, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("spaceship with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to get spaceship by ID: %w", err)
	}
	return &spaceship, nil
}

// GetByName retrieves a spaceship by its name
func (r *SpaceshipRepositoryImpl) GetByName(ctx context.Context, name string) (*entities.Spaceship, error) {
	var spaceship entities.Spaceship
	if err := r.db.WithContext(ctx).
		Preload("Armaments").
		Preload("Creator").
		Preload("Updater").
		Where("name = ?", name).
		First(&spaceship).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("spaceship with name %s not found", name)
		}
		return nil, fmt.Errorf("failed to get spaceship by name: %w", err)
	}
	return &spaceship, nil
}

// List retrieves spaceships with filtering and pagination
func (r *SpaceshipRepositoryImpl) List(ctx context.Context, filter *entities.SpaceshipFilter) ([]*entities.SpaceshipSummary, int64, error) {
	var spaceships []*entities.Spaceship
	var total int64

	query := r.db.WithContext(ctx).Model(&entities.Spaceship{})

	// Apply filters
	query = r.applyFilters(query, filter)

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count spaceships: %w", err)
	}

	// Apply pagination and sorting
	query = r.applySorting(query, filter)
	query = query.Offset(filter.GetOffset()).Limit(filter.Limit)

	// Get spaceships
	if err := query.Find(&spaceships).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list spaceships: %w", err)
	}

	// Convert to summary
	summaries := make([]*entities.SpaceshipSummary, len(spaceships))
	for i, spaceship := range spaceships {
		summaries[i] = spaceship.ToSummary()
	}

	return summaries, total, nil
}

// ListDetailed retrieves detailed spaceships with filtering and pagination
func (r *SpaceshipRepositoryImpl) ListDetailed(ctx context.Context, filter *entities.SpaceshipFilter) ([]*entities.Spaceship, int64, error) {
	var spaceships []*entities.Spaceship
	var total int64

	query := r.db.WithContext(ctx).Model(&entities.Spaceship{})

	// Apply filters
	query = r.applyFilters(query, filter)

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count spaceships: %w", err)
	}

	// Apply pagination and sorting
	query = r.applySorting(query, filter)
	query = query.Offset(filter.GetOffset()).Limit(filter.Limit)

	// Get spaceships with relationships
	if err := query.
		Preload("Armaments").
		Preload("Creator").
		Preload("Updater").
		Find(&spaceships).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list detailed spaceships: %w", err)
	}

	return spaceships, total, nil
}

// Update updates an existing spaceship
func (r *SpaceshipRepositoryImpl) Update(ctx context.Context, spaceship *entities.Spaceship) error {
	if err := r.db.WithContext(ctx).Save(spaceship).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
			return fmt.Errorf("spaceship with name %s already exists", spaceship.Name)
		}
		return fmt.Errorf("failed to update spaceship: %w", err)
	}
	return nil
}

// Delete deletes a spaceship by ID
func (r *SpaceshipRepositoryImpl) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&entities.Spaceship{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete spaceship: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("spaceship with ID %d not found", id)
	}
	return nil
}

// Exists checks if a spaceship exists by ID
func (r *SpaceshipRepositoryImpl) Exists(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check spaceship existence: %w", err)
	}
	return count > 0, nil
}

// ExistsByName checks if a spaceship exists by name
func (r *SpaceshipRepositoryImpl) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check spaceship existence by name: %w", err)
	}
	return count > 0, nil
}

// ExistsByNameExcludingID checks if a spaceship exists by name excluding a specific ID
func (r *SpaceshipRepositoryImpl) ExistsByNameExcludingID(ctx context.Context, name string, excludeID uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).
		Where("name = ? AND id != ?", name, excludeID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check spaceship existence by name excluding ID: %w", err)
	}
	return count > 0, nil
}

// GetStats retrieves statistics about spaceships
func (r *SpaceshipRepositoryImpl) GetStats(ctx context.Context) (*repositories.SpaceshipStats, error) {
	stats := &repositories.SpaceshipStats{
		ByStatus: make(map[string]int64),
		ByClass:  make(map[string]int64),
	}

	// Get total spaceships
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).Count(&stats.Total).Error; err != nil {
		return nil, fmt.Errorf("failed to count total spaceships: %w", err)
	}

	// Get statistics by status
	var statusStats []struct {
		Status string `json:"status"`
		Count  int64  `json:"count"`
	}
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Find(&statusStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get status statistics: %w", err)
	}

	for _, stat := range statusStats {
		stats.ByStatus[stat.Status] = stat.Count
	}

	// Get statistics by class
	var classStats []struct {
		Class string `json:"class"`
		Count int64  `json:"count"`
	}
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).
		Select("class, COUNT(*) as count").
		Group("class").
		Find(&classStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get class statistics: %w", err)
	}

	for _, stat := range classStats {
		stats.ByClass[stat.Class] = stat.Count
	}

	// Get total value and crew
	var aggregates struct {
		TotalValue float64 `json:"total_value"`
		TotalCrew  int64   `json:"total_crew"`
	}
	if err := r.db.WithContext(ctx).Model(&entities.Spaceship{}).
		Select("SUM(value) as total_value, SUM(crew) as total_crew").
		Scan(&aggregates).Error; err != nil {
		return nil, fmt.Errorf("failed to get aggregates: %w", err)
	}

	stats.TotalValue = aggregates.TotalValue
	stats.TotalCrew = aggregates.TotalCrew

	// Calculate averages
	if stats.Total > 0 {
		stats.AverageValue = stats.TotalValue / float64(stats.Total)
		stats.AverageCrew = float64(stats.TotalCrew) / float64(stats.Total)
	}

	// Get most expensive spaceship
	var mostExpensive entities.Spaceship
	if err := r.db.WithContext(ctx).
		Order("value DESC").
		First(&mostExpensive).Error; err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("failed to get most expensive spaceship: %w", err)
	} else if err == nil {
		stats.MostExpensive = &mostExpensive
	}

	// Get spaceship with largest crew
	var largestCrew entities.Spaceship
	if err := r.db.WithContext(ctx).
		Order("crew DESC").
		First(&largestCrew).Error; err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("failed to get spaceship with largest crew: %w", err)
	} else if err == nil {
		stats.LargestCrew = &largestCrew
	}

	// Get recently added spaceships
	var recentlyAdded []*entities.Spaceship
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(5).
		Find(&recentlyAdded).Error; err != nil {
		return nil, fmt.Errorf("failed to get recently added spaceships: %w", err)
	}
	stats.RecentlyAdded = recentlyAdded

	return stats, nil
}

// GetByStatus retrieves spaceships by status
func (r *SpaceshipRepositoryImpl) GetByStatus(ctx context.Context, status string) ([]*entities.Spaceship, error) {
	var spaceships []*entities.Spaceship
	if err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Preload("Armaments").
		Find(&spaceships).Error; err != nil {
		return nil, fmt.Errorf("failed to get spaceships by status: %w", err)
	}
	return spaceships, nil
}

// GetByClass retrieves spaceships by class
func (r *SpaceshipRepositoryImpl) GetByClass(ctx context.Context, class string) ([]*entities.Spaceship, error) {
	var spaceships []*entities.Spaceship
	if err := r.db.WithContext(ctx).
		Where("class = ?", class).
		Preload("Armaments").
		Find(&spaceships).Error; err != nil {
		return nil, fmt.Errorf("failed to get spaceships by class: %w", err)
	}
	return spaceships, nil
}

// UpdateStatus updates the status of a spaceship
func (r *SpaceshipRepositoryImpl) UpdateStatus(ctx context.Context, id uint, status string, updatedBy uint) error {
	result := r.db.WithContext(ctx).Model(&entities.Spaceship{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_by": updatedBy,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update spaceship status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("spaceship with ID %d not found", id)
	}
	return nil
}

// BulkUpdateStatus updates the status of multiple spaceships
func (r *SpaceshipRepositoryImpl) BulkUpdateStatus(ctx context.Context, ids []uint, status string, updatedBy uint) error {
	result := r.db.WithContext(ctx).Model(&entities.Spaceship{}).
		Where("id IN ?", ids).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_by": updatedBy,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to bulk update spaceship status: %w", result.Error)
	}
	return nil
}

// GetCreatedByUser retrieves spaceships created by a specific user
func (r *SpaceshipRepositoryImpl) GetCreatedByUser(ctx context.Context, userID uint, filter *entities.SpaceshipFilter) ([]*entities.Spaceship, int64, error) {
	var spaceships []*entities.Spaceship
	var total int64

	query := r.db.WithContext(ctx).Model(&entities.Spaceship{}).Where("created_by = ?", userID)

	// Apply filters
	query = r.applyFilters(query, filter)

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count user spaceships: %w", err)
	}

	// Apply pagination and sorting
	query = r.applySorting(query, filter)
	query = query.Offset(filter.GetOffset()).Limit(filter.Limit)

	// Get spaceships with relationships
	if err := query.
		Preload("Armaments").
		Find(&spaceships).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get user spaceships: %w", err)
	}

	return spaceships, total, nil
}

// applyFilters applies filters to the query
func (r *SpaceshipRepositoryImpl) applyFilters(query *gorm.DB, filter *entities.SpaceshipFilter) *gorm.DB {
	if filter.Name != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(filter.Name)+"%")
	}
	if filter.Class != "" {
		query = query.Where("LOWER(class) LIKE ?", "%"+strings.ToLower(filter.Class)+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	return query
}

// applySorting applies sorting to the query
func (r *SpaceshipRepositoryImpl) applySorting(query *gorm.DB, filter *entities.SpaceshipFilter) *gorm.DB {
	validSortFields := map[string]bool{
		"name":       true,
		"class":      true,
		"status":     true,
		"crew":       true,
		"value":      true,
		"created_at": true,
		"updated_at": true,
	}

	sortField := filter.Sort
	if !validSortFields[sortField] {
		sortField = "name"
	}

	sortOrder := strings.ToUpper(filter.Order)
	if sortOrder != "ASC" && sortOrder != "DESC" {
		sortOrder = "ASC"
	}

	return query.Order(fmt.Sprintf("%s %s", sortField, sortOrder))
}
