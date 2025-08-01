package repositories

import (
	"context"
	"imperial-fleet-api/internal/domain/entities"
)

// SpaceshipRepository defines the interface for spaceship data operations
type SpaceshipRepository interface {
	// Create creates a new spaceship
	Create(ctx context.Context, spaceship *entities.Spaceship) error

	// GetByID retrieves a spaceship by its ID
	GetByID(ctx context.Context, id uint) (*entities.Spaceship, error)

	// GetByName retrieves a spaceship by its name
	GetByName(ctx context.Context, name string) (*entities.Spaceship, error)

	// List retrieves spaceships with filtering and pagination
	List(ctx context.Context, filter *entities.SpaceshipFilter) ([]*entities.SpaceshipSummary, int64, error)

	// ListDetailed retrieves detailed spaceships with filtering and pagination
	ListDetailed(ctx context.Context, filter *entities.SpaceshipFilter) ([]*entities.Spaceship, int64, error)

	// Update updates an existing spaceship
	Update(ctx context.Context, spaceship *entities.Spaceship) error

	// Delete deletes a spaceship by ID
	Delete(ctx context.Context, id uint) error

	// Exists checks if a spaceship exists by ID
	Exists(ctx context.Context, id uint) (bool, error)

	// ExistsByName checks if a spaceship exists by name
	ExistsByName(ctx context.Context, name string) (bool, error)

	// ExistsByNameExcludingID checks if a spaceship exists by name excluding a specific ID
	ExistsByNameExcludingID(ctx context.Context, name string, excludeID uint) (bool, error)

	// GetStats retrieves statistics about spaceships
	GetStats(ctx context.Context) (*SpaceshipStats, error)

	// GetByStatus retrieves spaceships by status
	GetByStatus(ctx context.Context, status string) ([]*entities.Spaceship, error)

	// GetByClass retrieves spaceships by class
	GetByClass(ctx context.Context, class string) ([]*entities.Spaceship, error)

	// UpdateStatus updates the status of a spaceship
	UpdateStatus(ctx context.Context, id uint, status string, updatedBy uint) error

	// BulkUpdateStatus updates the status of multiple spaceships
	BulkUpdateStatus(ctx context.Context, ids []uint, status string, updatedBy uint) error

	// GetCreatedByUser retrieves spaceships created by a specific user
	GetCreatedByUser(ctx context.Context, userID uint, filter *entities.SpaceshipFilter) ([]*entities.Spaceship, int64, error)
}

// SpaceshipStats represents statistics about spaceships
type SpaceshipStats struct {
	Total         int64                 `json:"total"`
	ByStatus      map[string]int64      `json:"by_status"`
	ByClass       map[string]int64      `json:"by_class"`
	TotalValue    float64               `json:"total_value"`
	TotalCrew     int64                 `json:"total_crew"`
	AverageValue  float64               `json:"average_value"`
	AverageCrew   float64               `json:"average_crew"`
	MostExpensive *entities.Spaceship   `json:"most_expensive,omitempty"`
	LargestCrew   *entities.Spaceship   `json:"largest_crew,omitempty"`
	RecentlyAdded []*entities.Spaceship `json:"recently_added,omitempty"`
}

// SpaceshipSearchCriteria represents advanced search criteria
type SpaceshipSearchCriteria struct {
	Name          string   `json:"name"`
	Class         string   `json:"class"`
	Status        string   `json:"status"`
	MinValue      *float64 `json:"min_value"`
	MaxValue      *float64 `json:"max_value"`
	MinCrew       *int     `json:"min_crew"`
	MaxCrew       *int     `json:"max_crew"`
	CreatedBy     *uint    `json:"created_by"`
	CreatedAfter  *string  `json:"created_after"`
	CreatedBefore *string  `json:"created_before"`
	HasArmament   *bool    `json:"has_armament"`
	ArmamentType  string   `json:"armament_type"`
	Page          int      `json:"page"`
	Limit         int      `json:"limit"`
	Sort          string   `json:"sort"`
	Order         string   `json:"order"`
}

// SetDefaults sets default values for search criteria
func (sc *SpaceshipSearchCriteria) SetDefaults() {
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
func (sc *SpaceshipSearchCriteria) GetOffset() int {
	return (sc.Page - 1) * sc.Limit
}
