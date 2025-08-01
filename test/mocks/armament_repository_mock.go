package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/domain/repositories"
)

// MockArmamentRepository is a mock implementation of ArmamentRepository
type MockArmamentRepository struct {
	mock.Mock
}

// NewMockArmamentRepository creates a new mock armament repository
func NewMockArmamentRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *MockArmamentRepository {
	mock := &MockArmamentRepository{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}

// Create mocks the Create method
func (m *MockArmamentRepository) Create(ctx context.Context, armament *entities.Armament) error {
	args := m.Called(ctx, armament)
	return args.Error(0)
}

// CreateBulk mocks the CreateBulk method
func (m *MockArmamentRepository) CreateBulk(ctx context.Context, armaments []*entities.Armament) error {
	args := m.Called(ctx, armaments)
	return args.Error(0)
}

// GetByID mocks the GetByID method
func (m *MockArmamentRepository) GetByID(ctx context.Context, id uint) (*entities.Armament, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Armament), args.Error(1)
}

// GetBySpaceshipID mocks the GetBySpaceshipID method
func (m *MockArmamentRepository) GetBySpaceshipID(ctx context.Context, spaceshipID uint) ([]*entities.Armament, error) {
	args := m.Called(ctx, spaceshipID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Armament), args.Error(1)
}

// List mocks the List method
func (m *MockArmamentRepository) List(ctx context.Context, page, limit int) ([]*entities.Armament, int64, error) {
	args := m.Called(ctx, page, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entities.Armament), args.Get(1).(int64), args.Error(2)
}

// Update mocks the Update method
func (m *MockArmamentRepository) Update(ctx context.Context, armament *entities.Armament) error {
	args := m.Called(ctx, armament)
	return args.Error(0)
}

// Delete mocks the Delete method
func (m *MockArmamentRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// DeleteBySpaceshipID mocks the DeleteBySpaceshipID method
func (m *MockArmamentRepository) DeleteBySpaceshipID(ctx context.Context, spaceshipID uint) error {
	args := m.Called(ctx, spaceshipID)
	return args.Error(0)
}

// Exists mocks the Exists method
func (m *MockArmamentRepository) Exists(ctx context.Context, id uint) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

// GetByTitle mocks the GetByTitle method
func (m *MockArmamentRepository) GetByTitle(ctx context.Context, title string) ([]*entities.Armament, error) {
	args := m.Called(ctx, title)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Armament), args.Error(1)
}

// GetStats mocks the GetStats method
func (m *MockArmamentRepository) GetStats(ctx context.Context) (*repositories.ArmamentStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.ArmamentStats), args.Error(1)
}

// GetMostCommon mocks the GetMostCommon method
func (m *MockArmamentRepository) GetMostCommon(ctx context.Context, limit int) ([]*repositories.ArmamentUsage, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repositories.ArmamentUsage), args.Error(1)
}

// GetBySpaceshipClass mocks the GetBySpaceshipClass method
func (m *MockArmamentRepository) GetBySpaceshipClass(ctx context.Context, class string) ([]*entities.Armament, error) {
	args := m.Called(ctx, class)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Armament), args.Error(1)
}

// UpdateQuantity mocks the UpdateQuantity method
func (m *MockArmamentRepository) UpdateQuantity(ctx context.Context, id uint, quantity int) error {
	args := m.Called(ctx, id, quantity)
	return args.Error(0)
}

// ReplaceSpaceshipArmaments mocks the ReplaceSpaceshipArmaments method
func (m *MockArmamentRepository) ReplaceSpaceshipArmaments(ctx context.Context, spaceshipID uint, armaments []*entities.Armament) error {
	args := m.Called(ctx, spaceshipID, armaments)
	return args.Error(0)
}
