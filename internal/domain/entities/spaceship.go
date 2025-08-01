package entities

import (
	"time"
)

// Spaceship represents a spaceship in the Imperial Fleet
type Spaceship struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"uniqueIndex;not null;size:255" validate:"required,min=1,max=255"`
	Class     string    `json:"class" gorm:"not null;size:100" validate:"required,min=1,max=100"`
	Crew      int       `json:"crew" gorm:"not null;check:crew >= 0" validate:"required,gte=0"`
	ImageURL  string    `json:"image" gorm:"column:image_url;size:500" validate:"omitempty,url"`
	Value     float64   `json:"value" gorm:"not null;type:decimal(12,2);check:value >= 0" validate:"required,gte=0"`
	Status    string    `json:"status" gorm:"not null;size:50" validate:"required,spaceship_status"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	CreatedBy *uint     `json:"created_by,omitempty" gorm:"index"`
	UpdatedBy *uint     `json:"updated_by,omitempty" gorm:"index"`

	// Relationships
	Armaments []Armament `json:"armament,omitempty" gorm:"foreignKey:SpaceshipID;constraint:OnDelete:CASCADE"`
	Creator   *User      `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
	Updater   *User      `json:"updater,omitempty" gorm:"foreignKey:UpdatedBy"`
}

// TableName returns the table name for the Spaceship entity
func (Spaceship) TableName() string {
	return "spaceships"
}

// SpaceshipStatus represents valid spaceship statuses
type SpaceshipStatus string

const (
	StatusOperational SpaceshipStatus = "operational"
	StatusDamaged     SpaceshipStatus = "damaged"
	StatusDestroyed   SpaceshipStatus = "destroyed"
	StatusMaintenance SpaceshipStatus = "maintenance"
)

// IsValidStatus checks if the status is valid
func IsValidStatus(status string) bool {
	switch SpaceshipStatus(status) {
	case StatusOperational, StatusDamaged, StatusDestroyed, StatusMaintenance:
		return true
	default:
		return false
	}
}

// GetValidStatuses returns all valid statuses
func GetValidStatuses() []string {
	return []string{
		string(StatusOperational),
		string(StatusDamaged),
		string(StatusDestroyed),
		string(StatusMaintenance),
	}
}

// SpaceshipFilter represents filters for spaceship queries
type SpaceshipFilter struct {
	Name   string `form:"name" json:"name"`
	Class  string `form:"class" json:"class"`
	Status string `form:"status" json:"status"`
	Page   int    `form:"page" json:"page" validate:"min=1"`
	Limit  int    `form:"limit" json:"limit" validate:"min=1,max=100"`
	Sort   string `form:"sort" json:"sort"`
	Order  string `form:"order" json:"order" validate:"oneof=asc desc"`
}

// SetDefaults sets default values for the filter
func (f *SpaceshipFilter) SetDefaults() {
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
func (f *SpaceshipFilter) GetOffset() int {
	return (f.Page - 1) * f.Limit
}

// SpaceshipSummary represents a summary view of a spaceship
type SpaceshipSummary struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// ToSummary converts a Spaceship to SpaceshipSummary
func (s *Spaceship) ToSummary() *SpaceshipSummary {
	return &SpaceshipSummary{
		ID:     s.ID,
		Name:   s.Name,
		Status: s.Status,
	}
}
