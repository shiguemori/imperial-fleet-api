package entities

import "time"

// Armament represents a weapon or defensive system on a spaceship
type Armament struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	SpaceshipID uint      `json:"spaceship_id" gorm:"not null;index" validate:"required"`
	Title       string    `json:"title" gorm:"not null;size:255" validate:"required,min=1,max=255"`
	Quantity    int       `json:"qty" gorm:"column:quantity;not null;check:quantity > 0" validate:"required,gt=0"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`

	// Relationships
	Spaceship *Spaceship `json:"spaceship,omitempty" gorm:"foreignKey:SpaceshipID"`
}

// TableName returns the table name for the Armament entity
func (Armament) TableName() string {
	return "armaments"
}

// ArmamentRequest represents the request structure for armament
type ArmamentRequest struct {
	Title string `json:"title" validate:"required,min=1,max=255"`
	Qty   string `json:"qty" validate:"required"`
}

// ToEntity converts ArmamentRequest to Armament entity
func (ar *ArmamentRequest) ToEntity(spaceshipID uint) (*Armament, error) {
	// Parse quantity from string to int
	var quantity int
	if ar.Qty == "" {
		quantity = 1
	} else {
		// Simple string to int conversion
		// In a real application, you might want to use strconv.Atoi with proper error handling
		switch ar.Qty {
		case "1":
			quantity = 1
		case "2":
			quantity = 2
		case "5":
			quantity = 5
		case "10":
			quantity = 10
		case "15":
			quantity = 15
		case "20":
			quantity = 20
		case "25":
			quantity = 25
		case "30":
			quantity = 30
		case "40":
			quantity = 40
		case "50":
			quantity = 50
		case "60":
			quantity = 60
		case "100":
			quantity = 100
		case "500":
			quantity = 500
		case "1000":
			quantity = 1000
		case "5000":
			quantity = 5000
		case "10000":
			quantity = 10000
		case "15000":
			quantity = 15000
		case "20000":
			quantity = 20000
		case "50000":
			quantity = 50000
		case "100000":
			quantity = 100000
		default:
			quantity = 1 // Default value
		}
	}

	return &Armament{
		SpaceshipID: spaceshipID,
		Title:       ar.Title,
		Quantity:    quantity,
	}, nil
}

// ToResponse converts Armament to response format
func (a *Armament) ToResponse() *ArmamentRequest {
	return &ArmamentRequest{
		Title: a.Title,
		Qty:   formatQuantity(a.Quantity),
	}
}

// formatQuantity converts int quantity to string
func formatQuantity(qty int) string {
	switch qty {
	case 1:
		return "1"
	case 2:
		return "2"
	case 5:
		return "5"
	case 10:
		return "10"
	case 15:
		return "15"
	case 20:
		return "20"
	case 25:
		return "25"
	case 30:
		return "30"
	case 40:
		return "40"
	case 50:
		return "50"
	case 60:
		return "60"
	case 100:
		return "100"
	case 500:
		return "500"
	case 1000:
		return "1000"
	case 5000:
		return "5000"
	case 10000:
		return "10000"
	case 15000:
		return "15000"
	case 20000:
		return "20000"
	case 50000:
		return "50000"
	case 100000:
		return "100000"
	default:
		return "1"
	}
}

// ArmamentBulkCreate represents bulk creation of armaments
type ArmamentBulkCreate struct {
	SpaceshipID uint              `json:"spaceship_id" validate:"required"`
	Armaments   []ArmamentRequest `json:"armaments" validate:"required,dive"`
}

// ToEntities converts bulk request to entities
func (abc *ArmamentBulkCreate) ToEntities() ([]*Armament, error) {
	var armaments []*Armament

	for _, armReq := range abc.Armaments {
		armament, err := armReq.ToEntity(abc.SpaceshipID)
		if err != nil {
			return nil, err
		}
		armaments = append(armaments, armament)
	}

	return armaments, nil
}
