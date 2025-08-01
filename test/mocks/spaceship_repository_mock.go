package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/domain/repositories"
)

// MockSpaceshipRepository is a mock implementation of SpaceshipRepository
type MockSpaceshipRepository struct {
	mock.Mock
}

// NewMockSpaceshipRepository creates a new mock spaceship repository
func NewMockSpaceshipRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *MockSpaceshipRepository {
	mock := &MockSpaceshipRepository{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}

// Create mocks the Create method
func (m *MockSpaceshipRepository) Create(ctx context.Context, spaceship *entities.Spaceship) error {
	args := m.Called(ctx, spaceship)
	return args.Error(0)
}

// GetByID mocks the GetByID method
func (m *MockSpaceshipRepository) GetByID(ctx context.Context, id uint) (*entities.Spaceship, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Spaceship), args.Error(1)
}

// GetByName mocks the GetByName method
func (m *MockSpaceshipRepository) GetByName(ctx context.Context, name string) (*entities.Spaceship, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Spaceship), args.Error(1)
}

// List mocks the List method
func (m *MockSpaceshipRepository) List(ctx context.Context, filter *entities.SpaceshipFilter) ([]*entities.SpaceshipSummary, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.SpaceshipSummary), args.Get(1).(int64), args.Error(2)
}

// ListDetailed mocks the ListDetailed method
func (m *MockSpaceshipRepository) ListDetailed(ctx context.Context, filter *entities.SpaceshipFilter) ([]*entities.Spaceship, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Spaceship), args.Get(1).(int64), args.Error(2)
}

// Update mocks the Update method
func (m *MockSpaceshipRepository) Update(ctx context.Context, spaceship *entities.Spaceship) error {
	args := m.Called(ctx, spaceship)
	return args.Error(0)
}

// Delete mocks the Delete method
func (m *MockSpaceshipRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Exists mocks the Exists method
func (m *MockSpaceshipRepository) Exists(ctx context.Context, id uint) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

// ExistsByName mocks the ExistsByName method
func (m *MockSpaceshipRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	args := m.Called(ctx, name)
	return args.Bool(0), args.Error(1)
}

// ExistsByNameExcludingID mocks the ExistsByNameExcludingID method
func (m *MockSpaceshipRepository) ExistsByNameExcludingID(ctx context.Context, name string, excludeID uint) (bool, error) {
	args := m.Called(ctx, name, excludeID)
	return args.Bool(0), args.Error(1)
}

// GetStats mocks the GetStats method
func (m *MockSpaceshipRepository) GetStats(ctx context.Context) (*repositories.SpaceshipStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.SpaceshipStats), args.Error(1)
}

// GetByStatus mocks the GetByStatus method
func (m *MockSpaceshipRepository) GetByStatus(ctx context.Context, status string) ([]*entities.Spaceship, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Spaceship), args.Error(1)
}

// GetByClass mocks the GetByClass method
func (m *MockSpaceshipRepository) GetByClass(ctx context.Context, class string) ([]*entities.Spaceship, error) {
	args := m.Called(ctx, class)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Spaceship), args.Error(1)
}

// UpdateStatus mocks the UpdateStatus method
func (m *MockSpaceshipRepository) UpdateStatus(ctx context.Context, id uint, status string, updatedBy uint) error {
	args := m.Called(ctx, id, status, updatedBy)
	return args.Error(0)
}

// BulkUpdateStatus mocks the BulkUpdateStatus method
func (m *MockSpaceshipRepository) BulkUpdateStatus(ctx context.Context, ids []uint, status string, updatedBy uint) error {
	args := m.Called(ctx, ids, status, updatedBy)
	return args.Error(0)
}

// GetCreatedByUser mocks the GetCreatedByUser method
func (m *MockSpaceshipRepository) GetCreatedByUser(ctx context.Context, userID uint, filter *entities.SpaceshipFilter) ([]*entities.Spaceship, int64, error) {
	args := m.Called(ctx, userID, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Spaceship), args.Get(1).(int64), args.Error(2)
}
