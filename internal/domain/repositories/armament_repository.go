package repositories

import (
	"context"
	"imperial-fleet-api/internal/domain/entities"
)

// ArmamentRepository defines the interface for armament data operations
type ArmamentRepository interface {
	// Create creates a new armament
	Create(ctx context.Context, armament *entities.Armament) error

	// CreateBulk creates multiple armaments
	CreateBulk(ctx context.Context, armaments []*entities.Armament) error

	// GetByID retrieves an armament by ID
	GetByID(ctx context.Context, id uint) (*entities.Armament, error)

	// GetBySpaceshipID retrieves all armaments for a spaceship
	GetBySpaceshipID(ctx context.Context, spaceshipID uint) ([]*entities.Armament, error)

	// List retrieves armaments with pagination
	List(ctx context.Context, page, limit int) ([]*entities.Armament, int64, error)

	// Update updates an existing armament
	Update(ctx context.Context, armament *entities.Armament) error

	// Delete deletes an armament by ID
	Delete(ctx context.Context, id uint) error

	// DeleteBySpaceshipID deletes all armaments for a spaceship
	DeleteBySpaceshipID(ctx context.Context, spaceshipID uint) error

	// Exists checks if an armament exists by ID
	Exists(ctx context.Context, id uint) (bool, error)

	// GetByTitle retrieves armaments by title
	GetByTitle(ctx context.Context, title string) ([]*entities.Armament, error)

	// GetStats retrieves armament statistics
	GetStats(ctx context.Context) (*ArmamentStats, error)

	// GetMostCommon retrieves the most commonly used armaments
	GetMostCommon(ctx context.Context, limit int) ([]*ArmamentUsage, error)

	// GetBySpaceshipClass retrieves armaments used by spaceships of a specific class
	GetBySpaceshipClass(ctx context.Context, class string) ([]*entities.Armament, error)

	// UpdateQuantity updates the quantity of an armament
	UpdateQuantity(ctx context.Context, id uint, quantity int) error

	// ReplaceSpaceshipArmaments replaces all armaments for a spaceship
	ReplaceSpaceshipArmaments(ctx context.Context, spaceshipID uint, armaments []*entities.Armament) error
}

// ArmamentStats represents statistics about armaments
type ArmamentStats struct {
	Total          int64                    `json:"total"`
	UniqueTypes    int64                    `json:"unique_types"`
	TotalQuantity  int64                    `json:"total_quantity"`
	AveragePerShip float64                  `json:"average_per_ship"`
	ByType         map[string]*ArmamentStat `json:"by_type"`
	MostCommon     []*ArmamentUsage         `json:"most_common"`
	LeastCommon    []*ArmamentUsage         `json:"least_common"`
}

// ArmamentStat represents statistics for a specific armament type
type ArmamentStat struct {
	Title         string  `json:"title"`
	Count         int64   `json:"count"`          // Number of spaceships with this armament
	TotalQuantity int64   `json:"total_quantity"` // Total quantity across all spaceships
	AverageQty    float64 `json:"average_qty"`    // Average quantity per spaceship
	MaxQuantity   int     `json:"max_quantity"`   // Maximum quantity on a single ship
	MinQuantity   int     `json:"min_quantity"`   // Minimum quantity on a single ship
}

// ArmamentUsage represents usage statistics for an armament type
type ArmamentUsage struct {
	Title         string  `json:"title"`
	UsageCount    int64   `json:"usage_count"`    // Number of spaceships using this armament
	TotalQuantity int64   `json:"total_quantity"` // Total quantity across all spaceships
	Percentage    float64 `json:"percentage"`     // Percentage of spaceships using this armament
}

// ArmamentFilter represents filters for armament queries
type ArmamentFilter struct {
	Title       string `form:"title" json:"title"`
	SpaceshipID *uint  `form:"spaceship_id" json:"spaceship_id"`
	MinQuantity *int   `form:"min_quantity" json:"min_quantity"`
	MaxQuantity *int   `form:"max_quantity" json:"max_quantity"`
	Page        int    `form:"page" json:"page" validate:"min=1"`
	Limit       int    `form:"limit" json:"limit" validate:"min=1,max=100"`
	Sort        string `form:"sort" json:"sort"`
	Order       string `form:"order" json:"order" validate:"oneof=asc desc"`
}

// SetDefaults sets default values for the filter
func (f *ArmamentFilter) SetDefaults() {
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
		f.Sort = "title"
	}
	if f.Order == "" {
		f.Order = "asc"
	}
}

// GetOffset calculates the offset for pagination
func (f *ArmamentFilter) GetOffset() int {
	return (f.Page - 1) * f.Limit
}

// ArmamentBulkOperation represents a bulk operation on armaments
type ArmamentBulkOperation struct {
	SpaceshipID uint                       `json:"spaceship_id" validate:"required"`
	Operation   ArmamentOperationType      `json:"operation" validate:"required"`
	Armaments   []entities.ArmamentRequest `json:"armaments" validate:"required,dive"`
}

// ArmamentOperationType represents the type of bulk operation
type ArmamentOperationType string

const (
	ArmamentOperationReplace ArmamentOperationType = "replace" // Replace all armaments
	ArmamentOperationAdd     ArmamentOperationType = "add"     // Add new armaments
	ArmamentOperationUpdate  ArmamentOperationType = "update"  // Update existing armaments
)

// IsValidOperation checks if the operation type is valid
func IsValidOperation(operation string) bool {
	switch ArmamentOperationType(operation) {
	case ArmamentOperationReplace, ArmamentOperationAdd, ArmamentOperationUpdate:
		return true
	default:
		return false
	}
}
