package repositories_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/internal/infrastructure/database"
)

type SpaceshipRepositoryTestSuite struct {
	suite.Suite
	db            *gorm.DB
	repo          *database.SpaceshipRepositoryImpl
	ctx           context.Context
	testUser      *entities.User
	testSpaceship *entities.Spaceship
}

func (suite *SpaceshipRepositoryTestSuite) SetupSuite() {
	// Setup in-memory SQLite database for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(suite.T(), err)

	// Auto migrate
	err = db.AutoMigrate(&entities.User{}, &entities.Spaceship{}, &entities.Armament{})
	require.NoError(suite.T(), err)

	suite.db = db
	suite.repo = database.NewSpaceshipRepository(db).(*database.SpaceshipRepositoryImpl)
	suite.ctx = context.Background()
}

func (suite *SpaceshipRepositoryTestSuite) SetupTest() {
	// Create test user
	suite.testUser = &entities.User{
		Email:        "test@empire.com",
		Name:         "Test User",
		Rank:         string(entities.RankCaptain),
		PasswordHash: "hashedpassword",
		IsActive:     true,
	}
	err := suite.db.Create(suite.testUser).Error
	require.NoError(suite.T(), err)

	// Create test spaceship
	suite.testSpaceship = &entities.Spaceship{
		Name:      "Test Destroyer",
		Class:     "Star Destroyer",
		Crew:      1000,
		ImageURL:  "https://example.com/destroyer.jpg",
		Value:     1000000.0,
		Status:    string(entities.StatusOperational),
		CreatedBy: &suite.testUser.ID,
	}
}

func (suite *SpaceshipRepositoryTestSuite) TearDownTest() {
	// Clean up test data
	suite.db.Exec("DELETE FROM armaments")
	suite.db.Exec("DELETE FROM spaceships")
	suite.db.Exec("DELETE FROM users")
}

func (suite *SpaceshipRepositoryTestSuite) TestCreate() {
	// Test successful creation
	err := suite.repo.Create(suite.ctx, suite.testSpaceship)
	assert.NoError(suite.T(), err)
	assert.NotZero(suite.T(), suite.testSpaceship.ID)
	assert.NotZero(suite.T(), suite.testSpaceship.CreatedAt)
	assert.NotZero(suite.T(), suite.testSpaceship.UpdatedAt)

	// Test duplicate name error
	duplicateSpaceship := &entities.Spaceship{
		Name:      "Test Destroyer", // Same name
		Class:     "Cruiser",
		Crew:      500,
		Value:     500000.0,
		Status:    string(entities.StatusOperational),
		CreatedBy: &suite.testUser.ID,
	}
	err = suite.repo.Create(suite.ctx, duplicateSpaceship)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "already exists")
}

func (suite *SpaceshipRepositoryTestSuite) TestGetByID() {
	// Create spaceship first
	err := suite.repo.Create(suite.ctx, suite.testSpaceship)
	require.NoError(suite.T(), err)

	// Test successful retrieval
	retrieved, err := suite.repo.GetByID(suite.ctx, suite.testSpaceship.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.testSpaceship.Name, retrieved.Name)
	assert.Equal(suite.T(), suite.testSpaceship.Class, retrieved.Class)
	assert.Equal(suite.T(), suite.testSpaceship.Crew, retrieved.Crew)

	// Test not found
	_, err = suite.repo.GetByID(suite.ctx, 99999)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "not found")
}

func (suite *SpaceshipRepositoryTestSuite) TestGetByName() {
	// Create spaceship first
	err := suite.repo.Create(suite.ctx, suite.testSpaceship)
	require.NoError(suite.T(), err)

	// Test successful retrieval
	retrieved, err := suite.repo.GetByName(suite.ctx, suite.testSpaceship.Name)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.testSpaceship.ID, retrieved.ID)
	assert.Equal(suite.T(), suite.testSpaceship.Class, retrieved.Class)

	// Test not found
	_, err = suite.repo.GetByName(suite.ctx, "Non-existent Ship")
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "not found")
}

func (suite *SpaceshipRepositoryTestSuite) TestList() {
	// Create multiple spaceships
	spaceships := []*entities.Spaceship{
		{
			Name:      "Destroyer Alpha",
			Class:     "Star Destroyer",
			Crew:      1000,
			Value:     1000000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
		{
			Name:      "Cruiser Beta",
			Class:     "Heavy Cruiser",
			Crew:      500,
			Value:     500000.0,
			Status:    string(entities.StatusMaintenance),
			CreatedBy: &suite.testUser.ID,
		},
		{
			Name:      "Fighter Gamma",
			Class:     "TIE Fighter",
			Crew:      1,
			Value:     50000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
	}

	for _, spaceship := range spaceships {
		err := suite.repo.Create(suite.ctx, spaceship)
		require.NoError(suite.T(), err)
	}

	// Test list all
	filter := &entities.SpaceshipFilter{
		Page:  1,
		Limit: 10,
		Sort:  "name",
		Order: "asc",
	}
	results, total, err := suite.repo.List(suite.ctx, filter)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(3), total)
	assert.Len(suite.T(), results, 3)

	// Test filtering by status
	filter.Status = string(entities.StatusOperational)
	results, total, err = suite.repo.List(suite.ctx, filter)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(2), total)
	assert.Len(suite.T(), results, 2)

	// Test filtering by class
	filter = &entities.SpaceshipFilter{
		Class: "Star Destroyer",
		Page:  1,
		Limit: 10,
	}
	results, total, err = suite.repo.List(suite.ctx, filter)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), total)
	assert.Len(suite.T(), results, 1)
	assert.Equal(suite.T(), "Destroyer Alpha", results[0].Name)

	// Test pagination
	filter = &entities.SpaceshipFilter{
		Page:  1,
		Limit: 2,
		Sort:  "name",
		Order: "asc",
	}
	results, total, err = suite.repo.List(suite.ctx, filter)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(3), total)
	assert.Len(suite.T(), results, 2)
}

func (suite *SpaceshipRepositoryTestSuite) TestUpdate() {
	// Create spaceship first
	err := suite.repo.Create(suite.ctx, suite.testSpaceship)
	require.NoError(suite.T(), err)

	// Update spaceship
	suite.testSpaceship.Name = "Updated Destroyer"
	suite.testSpaceship.Crew = 1500
	suite.testSpaceship.Status = string(entities.StatusMaintenance)
	suite.testSpaceship.UpdatedBy = &suite.testUser.ID

	err = suite.repo.Update(suite.ctx, suite.testSpaceship)
	assert.NoError(suite.T(), err)

	// Verify update
	retrieved, err := suite.repo.GetByID(suite.ctx, suite.testSpaceship.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated Destroyer", retrieved.Name)
	assert.Equal(suite.T(), 1500, retrieved.Crew)
	assert.Equal(suite.T(), string(entities.StatusMaintenance), retrieved.Status)
}

func (suite *SpaceshipRepositoryTestSuite) TestDelete() {
	// Create spaceship first
	err := suite.repo.Create(suite.ctx, suite.testSpaceship)
	require.NoError(suite.T(), err)
	spaceshipID := suite.testSpaceship.ID

	// Delete spaceship
	err = suite.repo.Delete(suite.ctx, spaceshipID)
	assert.NoError(suite.T(), err)

	// Verify deletion
	_, err = suite.repo.GetByID(suite.ctx, spaceshipID)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "not found")

	// Test delete non-existent
	err = suite.repo.Delete(suite.ctx, 99999)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "not found")
}

func (suite *SpaceshipRepositoryTestSuite) TestExists() {
	// Test non-existent
	exists, err := suite.repo.Exists(suite.ctx, 99999)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), exists)

	// Create spaceship
	err = suite.repo.Create(suite.ctx, suite.testSpaceship)
	require.NoError(suite.T(), err)

	// Test existing
	exists, err = suite.repo.Exists(suite.ctx, suite.testSpaceship.ID)
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), exists)
}

func (suite *SpaceshipRepositoryTestSuite) TestExistsByName() {
	// Test non-existent
	exists, err := suite.repo.ExistsByName(suite.ctx, "Non-existent Ship")
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), exists)

	// Create spaceship
	err = suite.repo.Create(suite.ctx, suite.testSpaceship)
	require.NoError(suite.T(), err)

	// Test existing
	exists, err = suite.repo.ExistsByName(suite.ctx, suite.testSpaceship.Name)
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), exists)
}

func (suite *SpaceshipRepositoryTestSuite) TestGetStats() {
	// Create multiple spaceships with different statuses and classes
	spaceships := []*entities.Spaceship{
		{
			Name:      "Destroyer 1",
			Class:     "Star Destroyer",
			Crew:      1000,
			Value:     1000000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
		{
			Name:      "Destroyer 2",
			Class:     "Star Destroyer",
			Crew:      1200,
			Value:     1200000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
		{
			Name:      "Cruiser 1",
			Class:     "Heavy Cruiser",
			Crew:      500,
			Value:     500000.0,
			Status:    string(entities.StatusMaintenance),
			CreatedBy: &suite.testUser.ID,
		},
	}

	for _, spaceship := range spaceships {
		err := suite.repo.Create(suite.ctx, spaceship)
		require.NoError(suite.T(), err)
	}

	// Get stats
	stats, err := suite.repo.GetStats(suite.ctx)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(3), stats.Total)
	assert.Equal(suite.T(), 2700000.0, stats.TotalValue)
	assert.Equal(suite.T(), int64(2700), stats.TotalCrew)
	assert.Equal(suite.T(), 900000.0, stats.AverageValue)
	assert.Equal(suite.T(), 900.0, stats.AverageCrew)

	// Check status distribution
	assert.Equal(suite.T(), int64(2), stats.ByStatus[string(entities.StatusOperational)])
	assert.Equal(suite.T(), int64(1), stats.ByStatus[string(entities.StatusMaintenance)])

	// Check class distribution
	assert.Equal(suite.T(), int64(2), stats.ByClass["Star Destroyer"])
	assert.Equal(suite.T(), int64(1), stats.ByClass["Heavy Cruiser"])
}

func (suite *SpaceshipRepositoryTestSuite) TestUpdateStatus() {
	// Create spaceship first
	err := suite.repo.Create(suite.ctx, suite.testSpaceship)
	require.NoError(suite.T(), err)

	// Update status
	newStatus := string(entities.StatusDamaged)
	err = suite.repo.UpdateStatus(suite.ctx, suite.testSpaceship.ID, newStatus, suite.testUser.ID)
	assert.NoError(suite.T(), err)

	// Verify update
	retrieved, err := suite.repo.GetByID(suite.ctx, suite.testSpaceship.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), newStatus, retrieved.Status)
	assert.Equal(suite.T(), suite.testUser.ID, *retrieved.UpdatedBy)

	// Test update non-existent
	err = suite.repo.UpdateStatus(suite.ctx, 99999, newStatus, suite.testUser.ID)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "not found")
}

func (suite *SpaceshipRepositoryTestSuite) TestBulkUpdateStatus() {
	// Create multiple spaceships
	spaceships := []*entities.Spaceship{
		{
			Name:      "Ship 1",
			Class:     "Destroyer",
			Crew:      1000,
			Value:     1000000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
		{
			Name:      "Ship 2",
			Class:     "Cruiser",
			Crew:      500,
			Value:     500000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
	}

	var ids []uint
	for _, spaceship := range spaceships {
		err := suite.repo.Create(suite.ctx, spaceship)
		require.NoError(suite.T(), err)
		ids = append(ids, spaceship.ID)
	}

	// Bulk update status
	newStatus := string(entities.StatusMaintenance)
	err := suite.repo.BulkUpdateStatus(suite.ctx, ids, newStatus, suite.testUser.ID)
	assert.NoError(suite.T(), err)

	// Verify updates
	for _, id := range ids {
		retrieved, err := suite.repo.GetByID(suite.ctx, id)
		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), newStatus, retrieved.Status)
	}
}

func (suite *SpaceshipRepositoryTestSuite) TestGetCreatedByUser() {
	// Create another user
	anotherUser := &entities.User{
		Email:        "another@empire.com",
		Name:         "Another User",
		Rank:         string(entities.RankLieutenant),
		PasswordHash: "hashedpassword",
		IsActive:     true,
	}
	err := suite.db.Create(anotherUser).Error
	require.NoError(suite.T(), err)

	// Create spaceships for different users
	userSpaceships := []*entities.Spaceship{
		{
			Name:      "User Ship 1",
			Class:     "Destroyer",
			Crew:      1000,
			Value:     1000000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
		{
			Name:      "User Ship 2",
			Class:     "Cruiser",
			Crew:      500,
			Value:     500000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &suite.testUser.ID,
		},
	}

	anotherUserSpaceship := &entities.Spaceship{
		Name:      "Another User Ship",
		Class:     "Fighter",
		Crew:      1,
		Value:     50000.0,
		Status:    string(entities.StatusOperational),
		CreatedBy: &anotherUser.ID,
	}

	for _, spaceship := range userSpaceships {
		err := suite.repo.Create(suite.ctx, spaceship)
		require.NoError(suite.T(), err)
	}
	err = suite.repo.Create(suite.ctx, anotherUserSpaceship)
	require.NoError(suite.T(), err)

	// Get spaceships created by test user
	filter := &entities.SpaceshipFilter{
		Page:  1,
		Limit: 10,
		Sort:  "name",
		Order: "asc",
	}
	results, total, err := suite.repo.GetCreatedByUser(suite.ctx, suite.testUser.ID, filter)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(2), total)
	assert.Len(suite.T(), results, 2)

	// Verify all results belong to the test user
	for _, spaceship := range results {
		assert.Equal(suite.T(), suite.testUser.ID, *spaceship.CreatedBy)
	}

	// Get spaceships created by another user
	results, total, err = suite.repo.GetCreatedByUser(suite.ctx, anotherUser.ID, filter)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), total)
	assert.Len(suite.T(), results, 1)
	assert.Equal(suite.T(), "Another User Ship", results[0].Name)
}

func TestSpaceshipRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(SpaceshipRepositoryTestSuite))
}

// Benchmark tests
func BenchmarkSpaceshipRepository_Create(b *testing.B) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	err := db.AutoMigrate(&entities.User{}, &entities.Spaceship{}, &entities.Armament{})
	if err != nil {
		b.Fatalf("Failed to migrate database: %v", err)
		return
	}

	repo := database.NewSpaceshipRepository(db).(*database.SpaceshipRepositoryImpl)
	ctx := context.Background()

	// Create test user
	user := &entities.User{
		Email:        "bench@empire.com",
		Name:         "Bench User",
		Rank:         string(entities.RankCaptain),
		PasswordHash: "hashedpassword",
		IsActive:     true,
	}
	db.Create(user)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		spaceship := &entities.Spaceship{
			Name:      fmt.Sprintf("Bench Ship %d", i),
			Class:     "Destroyer",
			Crew:      1000,
			Value:     1000000.0,
			Status:    string(entities.StatusOperational),
			CreatedBy: &user.ID,
		}
		err := repo.Create(ctx, spaceship)
		if err != nil {
			b.Errorf("Failed to create spaceship: %v", err)
			return
		}
	}
}

func BenchmarkSpaceshipRepository_GetByID(b *testing.B) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	err := db.AutoMigrate(&entities.User{}, &entities.Spaceship{}, &entities.Armament{})
	if err != nil {
		b.Fatalf("Failed to migrate database: %v", err)
		return
	}

	repo := database.NewSpaceshipRepository(db).(*database.SpaceshipRepositoryImpl)
	ctx := context.Background()

	// Create test user and spaceship
	user := &entities.User{
		Email:        "bench@empire.com",
		Name:         "Bench User",
		Rank:         string(entities.RankCaptain),
		PasswordHash: "hashedpassword",
		IsActive:     true,
	}
	db.Create(user)

	spaceship := &entities.Spaceship{
		Name:      "Bench Ship",
		Class:     "Destroyer",
		Crew:      1000,
		Value:     1000000.0,
		Status:    string(entities.StatusOperational),
		CreatedBy: &user.ID,
	}
	err = repo.Create(ctx, spaceship)
	if err != nil {
		b.Fatalf("Failed to create spaceship: %v", err)
		return
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.GetByID(ctx, spaceship.ID)
		if err != nil {
			b.Errorf("Failed to get spaceship by ID: %v", err)
			return
		}
	}
}
