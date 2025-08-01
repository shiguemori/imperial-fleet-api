package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"imperial-fleet-api/internal/application/dto"
	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/domain/repositories"
	"imperial-fleet-api/pkg/errors"
	"imperial-fleet-api/pkg/utils"
)

// SpaceshipHandler handles HTTP requests for spaceships
type SpaceshipHandler struct {
	spaceshipRepo repositories.SpaceshipRepository
	armamentRepo  repositories.ArmamentRepository
}

// NewSpaceshipHandler creates a new spaceship handler
func NewSpaceshipHandler(spaceshipRepo repositories.SpaceshipRepository, armamentRepo repositories.ArmamentRepository) *SpaceshipHandler {
	return &SpaceshipHandler{
		spaceshipRepo: spaceshipRepo,
		armamentRepo:  armamentRepo,
	}
}

// ListSpaceships godoc
// @Summary List spaceships
// @Description Get a list of spaceships with optional filtering
// @Tags spaceships
// @Accept json
// @Produce json
// @Param name query string false "Filter by name"
// @Param class query string false "Filter by class"
// @Param status query string false "Filter by status"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param sort query string false "Sort field" default(name)
// @Param order query string false "Sort order (asc/desc)" default(asc)
// @Success 200 {object} dto.SpaceshipListResponse
// @Failure 400 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Router /api/v1/spaceships [get]
func (h *SpaceshipHandler) ListSpaceships(c *gin.Context) {
	var filter dto.SpaceshipFilterRequest
	if err := c.ShouldBindQuery(&filter); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid query parameters"))
		return
	}

	// Validate filter
	if err := utils.ValidateStruct(&filter); err != nil {
		utils.SendError(c, err)
		return
	}

	// Convert to entity filter
	entityFilter := filter.ToEntity()

	// Get spaceships
	spaceships, total, err := h.spaceshipRepo.List(c.Request.Context(), entityFilter)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to retrieve spaceships"))
		return
	}

	// Convert to response
	response := dto.SpaceshipListResponse{
		Data: make([]dto.SpaceshipSummaryResponse, len(spaceships)),
	}

	for i, spaceship := range spaceships {
		response.Data[i].FromSummaryEntity(spaceship)
	}

	// Set pagination
	pagination := utils.CalculatePagination(entityFilter.Page, entityFilter.Limit, total)
	response.Pagination.FromPagination(pagination)

	utils.SendSuccess(c, response)
}

// GetSpaceship godoc
// @Summary Get spaceship details
// @Description Get detailed information about a specific spaceship
// @Tags spaceships
// @Accept json
// @Produce json
// @Param id path int true "Spaceship ID"
// @Success 200 {object} dto.SpaceshipResponse
// @Failure 400 {object} errors.AppError
// @Failure 404 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Router /api/v1/spaceships/{id} [get]
func (h *SpaceshipHandler) GetSpaceship(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid spaceship ID"))
		return
	}

	spaceship, err := h.spaceshipRepo.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		utils.SendError(c, errors.NewNotFoundError("spaceship"))
		return
	}

	var response dto.SpaceshipResponse
	response.FromEntity(spaceship)

	utils.SendSuccess(c, response)
}

// CreateSpaceship godoc
// @Summary Create a new spaceship
// @Description Create a new spaceship in the Imperial Fleet
// @Tags spaceships
// @Accept json
// @Produce json
// @Param spaceship body dto.SpaceshipCreateRequest true "Spaceship data"
// @Success 201 {object} dto.SpaceshipResponse
// @Failure 400 {object} errors.AppError
// @Failure 401 {object} errors.AppError
// @Failure 409 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/spaceships [post]
func (h *SpaceshipHandler) CreateSpaceship(c *gin.Context) {
	var request dto.SpaceshipCreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid request body"))
		return
	}

	// Validate request
	if err := utils.ValidateStruct(&request); err != nil {
		utils.SendError(c, err)
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		utils.SendError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	// Check if spaceship name already exists
	exists, err := h.spaceshipRepo.ExistsByName(c.Request.Context(), request.Name)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to check spaceship name"))
		return
	}
	if exists {
		utils.SendError(c, errors.NewConflictError("spaceship", "name already exists"))
		return
	}

	// Convert to entity
	spaceship, err := request.ToEntity(userID.(uint))
	if err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid spaceship data"))
		return
	}

	// Create spaceship
	if err := h.spaceshipRepo.Create(c.Request.Context(), spaceship); err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to create spaceship"))
		return
	}

	// Get the created spaceship with relationships
	createdSpaceship, err := h.spaceshipRepo.GetByID(c.Request.Context(), spaceship.ID)
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to retrieve created spaceship"))
		return
	}

	var response dto.SpaceshipResponse
	response.FromEntity(createdSpaceship)

	utils.SendCreated(c, response)
}

// UpdateSpaceship godoc
// @Summary Update a spaceship
// @Description Update an existing spaceship in the Imperial Fleet
// @Tags spaceships
// @Accept json
// @Produce json
// @Param id path int true "Spaceship ID"
// @Param spaceship body dto.SpaceshipUpdateRequest true "Updated spaceship data"
// @Success 200 {object} dto.SpaceshipResponse
// @Failure 400 {object} errors.AppError
// @Failure 401 {object} errors.AppError
// @Failure 404 {object} errors.AppError
// @Failure 409 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/spaceships/{id} [put]
func (h *SpaceshipHandler) UpdateSpaceship(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid spaceship ID"))
		return
	}

	var request dto.SpaceshipUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid request body"))
		return
	}

	// Validate request
	if err := utils.ValidateStruct(&request); err != nil {
		utils.SendError(c, err)
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.SendError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	// Get existing spaceship
	spaceship, err := h.spaceshipRepo.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		utils.SendError(c, errors.NewNotFoundError("spaceship"))
		return
	}

	// Check if name is being changed and if it conflicts
	if request.Name != nil && *request.Name != spaceship.Name {
		exists, err := h.spaceshipRepo.ExistsByNameExcludingID(c.Request.Context(), *request.Name, uint(id))
		if err != nil {
			utils.SendError(c, errors.NewInternalError("Failed to check spaceship name"))
			return
		}
		if exists {
			utils.SendError(c, errors.NewConflictError("spaceship", "name already exists"))
			return
		}
	}

	// Apply updates
	if err := request.ApplyToEntity(spaceship, userID.(uint)); err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid update data"))
		return
	}

	// Update spaceship
	if err := h.spaceshipRepo.Update(c.Request.Context(), spaceship); err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to update spaceship"))
		return
	}

	// Update armaments if provided
	if request.Armament != nil {
		armaments := make([]*entities.Armament, len(request.Armament))
		for i, armReq := range request.Armament {
			armament, err := armReq.ToEntity(spaceship.ID)
			if err != nil {
				utils.SendError(c, errors.NewBadRequestError("Invalid armament data"))
				return
			}
			armaments[i] = armament
		}
		if err := h.armamentRepo.ReplaceSpaceshipArmaments(c.Request.Context(), spaceship.ID, armaments); err != nil {
			utils.SendError(c, errors.NewInternalError("Failed to update armaments"))
			return
		}
	}

	// Get updated spaceship
	updatedSpaceship, err := h.spaceshipRepo.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to retrieve updated spaceship"))
		return
	}

	var response dto.SpaceshipResponse
	response.FromEntity(updatedSpaceship)

	utils.SendSuccess(c, response)
}

// DeleteSpaceship godoc
// @Summary Delete a spaceship
// @Description Delete a spaceship from the Imperial Fleet
// @Tags spaceships
// @Accept json
// @Produce json
// @Param id path int true "Spaceship ID"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} errors.AppError
// @Failure 401 {object} errors.AppError
// @Failure 403 {object} errors.AppError
// @Failure 404 {object} errors.AppError
// @Failure 500 {object} errors.AppError
// @Security BearerAuth
// @Router /api/v1/spaceships/{id} [delete]
func (h *SpaceshipHandler) DeleteSpaceship(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.SendError(c, errors.NewBadRequestError("Invalid spaceship ID"))
		return
	}

	// Check if spaceship exists
	exists, err := h.spaceshipRepo.Exists(c.Request.Context(), uint(id))
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to check spaceship existence"))
		return
	}
	if !exists {
		utils.SendError(c, errors.NewNotFoundError("spaceship"))
		return
	}

	// Delete spaceship (armaments will be deleted by cascade)
	if err := h.spaceshipRepo.Delete(c.Request.Context(), uint(id)); err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to delete spaceship"))
		return
	}

	utils.SendNoContent(c)
}

// GetSpaceshipStats godoc
// @Summary Get spaceship statistics
// @Description Get statistical information about the Imperial Fleet
// @Tags spaceships
// @Accept json
// @Produce json
// @Success 200 {object} dto.SpaceshipStatsResponse
// @Failure 500 {object} errors.AppError
// @Router /api/v1/spaceships/stats [get]
func (h *SpaceshipHandler) GetSpaceshipStats(c *gin.Context) {
	stats, err := h.spaceshipRepo.GetStats(c.Request.Context())
	if err != nil {
		utils.SendError(c, errors.NewInternalError("Failed to retrieve spaceship statistics"))
		return
	}

	response := dto.SpaceshipStatsResponse{
		Total:        stats.Total,
		ByStatus:     stats.ByStatus,
		ByClass:      stats.ByClass,
		TotalValue:   stats.TotalValue,
		TotalCrew:    stats.TotalCrew,
		AverageValue: stats.AverageValue,
		AverageCrew:  stats.AverageCrew,
	}

	if stats.MostExpensive != nil {
		response.MostExpensive = &dto.SpaceshipSummaryResponse{}
		response.MostExpensive.FromSummaryEntity(stats.MostExpensive.ToSummary())
	}

	if stats.LargestCrew != nil {
		response.LargestCrew = &dto.SpaceshipSummaryResponse{}
		response.LargestCrew.FromSummaryEntity(stats.LargestCrew.ToSummary())
	}

	if len(stats.RecentlyAdded) > 0 {
		response.RecentlyAdded = make([]dto.SpaceshipSummaryResponse, len(stats.RecentlyAdded))
		for i, spaceship := range stats.RecentlyAdded {
			response.RecentlyAdded[i].FromSummaryEntity(spaceship.ToSummary())
		}
	}

	utils.SendSuccess(c, response)
}
