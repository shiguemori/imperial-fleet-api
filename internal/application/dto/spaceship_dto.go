package dto

import (
	"imperial-fleet-api/internal/domain/entities"
)

// SpaceshipCreateRequest represents the request to create a new spaceship
type SpaceshipCreateRequest struct {
	Name     string                     `json:"name" validate:"required,min=1,max=255"`
	Class    string                     `json:"class" validate:"required,min=1,max=100"`
	Crew     int                        `json:"crew" validate:"required,gte=0"`
	Image    string                     `json:"image" validate:"omitempty,url"`
	Value    float64                    `json:"value" validate:"required,gte=0"`
	Status   string                     `json:"status" validate:"required,spaceship_status"`
	Armament []entities.ArmamentRequest `json:"armament" validate:"omitempty,dive"`
}

// ToEntity converts SpaceshipCreateRequest to Spaceship entity
func (req *SpaceshipCreateRequest) ToEntity(createdBy uint) (*entities.Spaceship, error) {
	spaceship := &entities.Spaceship{
		Name:      req.Name,
		Class:     req.Class,
		Crew:      req.Crew,
		ImageURL:  req.Image,
		Value:     req.Value,
		Status:    req.Status,
		CreatedBy: &createdBy,
	}

	// Convert armaments
	if len(req.Armament) > 0 {
		armaments := make([]entities.Armament, 0, len(req.Armament))
		for _, armReq := range req.Armament {
			armament, err := armReq.ToEntity(0) // SpaceshipID will be set after spaceship creation
			if err != nil {
				return nil, err
			}
			armaments = append(armaments, *armament)
		}
		spaceship.Armaments = armaments
	}

	return spaceship, nil
}

// SpaceshipUpdateRequest represents the request to update a spaceship
type SpaceshipUpdateRequest struct {
	Name     *string                    `json:"name" validate:"omitempty,min=1,max=255"`
	Class    *string                    `json:"class" validate:"omitempty,min=1,max=100"`
	Crew     *int                       `json:"crew" validate:"omitempty,gte=0"`
	Image    *string                    `json:"image" validate:"omitempty,url"`
	Value    *float64                   `json:"value" validate:"omitempty,gte=0"`
	Status   *string                    `json:"status" validate:"omitempty,spaceship_status"`
	Armament []entities.ArmamentRequest `json:"armament" validate:"omitempty,dive"`
}

// ApplyToEntity applies the update request to an existing spaceship entity
func (req *SpaceshipUpdateRequest) ApplyToEntity(spaceship *entities.Spaceship, updatedBy uint) error {
	if req.Name != nil {
		spaceship.Name = *req.Name
	}
	if req.Class != nil {
		spaceship.Class = *req.Class
	}
	if req.Crew != nil {
		spaceship.Crew = *req.Crew
	}
	if req.Image != nil {
		spaceship.ImageURL = *req.Image
	}
	if req.Value != nil {
		spaceship.Value = *req.Value
	}
	if req.Status != nil {
		spaceship.Status = *req.Status
	}

	spaceship.UpdatedBy = &updatedBy

	// Update armaments if provided
	if req.Armament != nil {
		armaments := make([]entities.Armament, 0, len(req.Armament))
		for _, armReq := range req.Armament {
			armament, err := armReq.ToEntity(spaceship.ID)
			if err != nil {
				return err
			}
			armaments = append(armaments, *armament)
		}
		spaceship.Armaments = armaments
	}

	return nil
}

// SpaceshipResponse represents the response format for spaceship data
type SpaceshipResponse struct {
	ID        uint                       `json:"id"`
	Name      string                     `json:"name"`
	Class     string                     `json:"class"`
	Crew      int                        `json:"crew"`
	Image     string                     `json:"image"`
	Value     float64                    `json:"value"`
	Status    string                     `json:"status"`
	Armament  []entities.ArmamentRequest `json:"armament,omitempty"`
	CreatedAt string                     `json:"created_at,omitempty"`
	UpdatedAt string                     `json:"updated_at,omitempty"`
	Creator   *UserSummaryResponse       `json:"creator,omitempty"`
	Updater   *UserSummaryResponse       `json:"updater,omitempty"`
}

// FromEntity converts Spaceship entity to SpaceshipResponse
func (resp *SpaceshipResponse) FromEntity(spaceship *entities.Spaceship) {
	resp.ID = spaceship.ID
	resp.Name = spaceship.Name
	resp.Class = spaceship.Class
	resp.Crew = spaceship.Crew
	resp.Image = spaceship.ImageURL
	resp.Value = spaceship.Value
	resp.Status = spaceship.Status
	resp.CreatedAt = spaceship.CreatedAt.Format("2006-01-02T15:04:05Z")
	resp.UpdatedAt = spaceship.UpdatedAt.Format("2006-01-02T15:04:05Z")

	// Convert armaments
	if len(spaceship.Armaments) > 0 {
		resp.Armament = make([]entities.ArmamentRequest, len(spaceship.Armaments))
		for i, armament := range spaceship.Armaments {
			resp.Armament[i] = *armament.ToResponse()
		}
	}

	// Convert creator and updater
	if spaceship.Creator != nil {
		resp.Creator = &UserSummaryResponse{}
		resp.Creator.FromEntity(spaceship.Creator)
	}
	if spaceship.Updater != nil {
		resp.Updater = &UserSummaryResponse{}
		resp.Updater.FromEntity(spaceship.Updater)
	}
}

// SpaceshipSummaryResponse represents a summary response for spaceship listings
type SpaceshipSummaryResponse struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// FromSummaryEntity converts SpaceshipSummary entity to SpaceshipSummaryResponse
func (resp *SpaceshipSummaryResponse) FromSummaryEntity(summary *entities.SpaceshipSummary) {
	resp.ID = summary.ID
	resp.Name = summary.Name
	resp.Status = summary.Status
}

// SpaceshipListResponse represents the response for spaceship listings
type SpaceshipListResponse struct {
	Data       []SpaceshipSummaryResponse `json:"data"`
	Pagination PaginationResponse         `json:"pagination"`
}

// SpaceshipDetailedListResponse represents the response for detailed spaceship listings
type SpaceshipDetailedListResponse struct {
	Data       []SpaceshipResponse `json:"data"`
	Pagination PaginationResponse  `json:"pagination"`
}

// SpaceshipStatsResponse represents spaceship statistics
type SpaceshipStatsResponse struct {
	Total         int64                      `json:"total"`
	ByStatus      map[string]int64           `json:"by_status"`
	ByClass       map[string]int64           `json:"by_class"`
	TotalValue    float64                    `json:"total_value"`
	TotalCrew     int64                      `json:"total_crew"`
	AverageValue  float64                    `json:"average_value"`
	AverageCrew   float64                    `json:"average_crew"`
	MostExpensive *SpaceshipSummaryResponse  `json:"most_expensive,omitempty"`
	LargestCrew   *SpaceshipSummaryResponse  `json:"largest_crew,omitempty"`
	RecentlyAdded []SpaceshipSummaryResponse `json:"recently_added,omitempty"`
}

// SpaceshipStatusUpdateRequest represents a request to update spaceship status
type SpaceshipStatusUpdateRequest struct {
	Status string `json:"status" validate:"required,spaceship_status"`
}

// SpaceshipBulkStatusUpdateRequest represents a request to update multiple spaceship statuses
type SpaceshipBulkStatusUpdateRequest struct {
	IDs    []uint `json:"ids" validate:"required,min=1"`
	Status string `json:"status" validate:"required,spaceship_status"`
}

// SpaceshipFilterRequest represents filtering options for spaceship queries
type SpaceshipFilterRequest struct {
	Name   string `form:"name" json:"name"`
	Class  string `form:"class" json:"class"`
	Status string `form:"status" json:"status"`
	Page   int    `form:"page" json:"page" validate:"min=1"`
	Limit  int    `form:"limit" json:"limit" validate:"min=1,max=100"`
	Sort   string `form:"sort" json:"sort"`
	Order  string `form:"order" json:"order" validate:"oneof=asc desc"`
}

// ToEntity converts SpaceshipFilterRequest to SpaceshipFilter entity
func (req *SpaceshipFilterRequest) ToEntity() *entities.SpaceshipFilter {
	filter := &entities.SpaceshipFilter{
		Name:   req.Name,
		Class:  req.Class,
		Status: req.Status,
		Page:   req.Page,
		Limit:  req.Limit,
		Sort:   req.Sort,
		Order:  req.Order,
	}
	filter.SetDefaults()
	return filter
}
