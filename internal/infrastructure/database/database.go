package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"imperial-fleet-api/internal/domain/entities"
	"imperial-fleet-api/pkg/config"
)

// Database holds the database connection and configuration
type Database struct {
	DB     *gorm.DB
	Config *config.DatabaseConfig
}

// New creates a new database connection
func New(cfg *config.DatabaseConfig) (*Database, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode)

	// Configure GORM logger
	var gormLogger logger.Interface
	if cfg.Host == "localhost" || cfg.Host == "127.0.0.1" {
		// Development mode - more verbose logging
		gormLogger = logger.Default.LogMode(logger.Info)
	} else {
		// Production mode - less verbose logging
		gormLogger = logger.Default.LogMode(logger.Error)
	}

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		DisableForeignKeyConstraintWhenMigrating: false,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying sql.DB to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.MaxLifetime) * time.Second)

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("Successfully connected to database: %s:%d/%s", cfg.Host, cfg.Port, cfg.Name)

	return &Database{
		DB:     db,
		Config: cfg,
	}, nil
}

// AutoMigrate runs database migrations
func (d *Database) AutoMigrate() error {
	log.Println("Running database migrations...")

	// Enable UUID extension if using PostgreSQL
	if err := d.DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		log.Printf("Warning: Could not create UUID extension: %v", err)
	}

	// Run migrations for all entities
	err := d.DB.AutoMigrate(
		&entities.User{},
		&entities.Spaceship{},
		&entities.Armament{},
	)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// CreateIndexes creates additional database indexes for performance
func (d *Database) CreateIndexes() error {
	log.Println("Creating additional database indexes...")

	indexes := []string{
		// Spaceship indexes
		"CREATE INDEX IF NOT EXISTS idx_spaceships_name_gin ON spaceships USING gin(to_tsvector('english', name))",
		"CREATE INDEX IF NOT EXISTS idx_spaceships_class_status ON spaceships(class, status)",
		"CREATE INDEX IF NOT EXISTS idx_spaceships_value ON spaceships(value)",
		"CREATE INDEX IF NOT EXISTS idx_spaceships_crew ON spaceships(crew)",
		"CREATE INDEX IF NOT EXISTS idx_spaceships_created_at ON spaceships(created_at)",

		// User indexes
		"CREATE INDEX IF NOT EXISTS idx_users_name_gin ON users USING gin(to_tsvector('english', name))",
		"CREATE INDEX IF NOT EXISTS idx_users_rank ON users(rank)",
		"CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active)",
		"CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at)",

		// Armament indexes
		"CREATE INDEX IF NOT EXISTS idx_armaments_title_gin ON armaments USING gin(to_tsvector('english', title))",
		"CREATE INDEX IF NOT EXISTS idx_armaments_quantity ON armaments(quantity)",
		"CREATE INDEX IF NOT EXISTS idx_armaments_spaceship_title ON armaments(spaceship_id, title)",
	}

	for _, indexSQL := range indexes {
		if err := d.DB.Exec(indexSQL).Error; err != nil {
			log.Printf("Warning: Could not create index: %v", err)
		}
	}

	log.Println("Database indexes created successfully")
	return nil
}

// Close closes the database connection
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Health checks the database connection health
func (d *Database) Health() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// GetStats returns database connection statistics
func (d *Database) GetStats() map[string]interface{} {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration.String(),
		"max_idle_closed":      stats.MaxIdleClosed,
		"max_idle_time_closed": stats.MaxIdleTimeClosed,
		"max_lifetime_closed":  stats.MaxLifetimeClosed,
	}
}

// SeedData seeds the database with initial data
func (d *Database) SeedData() error {
	log.Println("Seeding database with initial data...")

	// Check if data already exists
	var userCount int64
	if err := d.DB.Model(&entities.User{}).Count(&userCount).Error; err != nil {
		return fmt.Errorf("failed to count users: %w", err)
	}

	if userCount > 0 {
		log.Println("Database already contains data, skipping seed")
		return nil
	}

	// Create default admin user
	adminUser := &entities.User{
		Email:    "vader@empire.com",
		Name:     "Darth Vader",
		Rank:     string(entities.RankDarkLord),
		IsActive: true,
	}
	if err := adminUser.SetPassword("darkside123"); err != nil {
		return fmt.Errorf("failed to set admin password: %w", err)
	}

	if err := d.DB.Create(adminUser).Error; err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	// Create some sample spaceships
	spaceships := []*entities.Spaceship{
		{
			Name:      "Devastator",
			Class:     "Star Destroyer",
			Crew:      35000,
			ImageURL:  "https://example.com/devastator.jpg",
			Value:     1999.99,
			Status:    string(entities.StatusOperational),
			CreatedBy: &adminUser.ID,
		},
		{
			Name:      "Red Five",
			Class:     "X-wing Fighter",
			Crew:      1,
			ImageURL:  "https://example.com/red-five.jpg",
			Value:     150.50,
			Status:    string(entities.StatusDamaged),
			CreatedBy: &adminUser.ID,
		},
		{
			Name:      "Executor",
			Class:     "Super Star Destroyer",
			Crew:      280000,
			ImageURL:  "https://example.com/executor.jpg",
			Value:     9999.99,
			Status:    string(entities.StatusOperational),
			CreatedBy: &adminUser.ID,
		},
	}

	for _, spaceship := range spaceships {
		if err := d.DB.Create(spaceship).Error; err != nil {
			return fmt.Errorf("failed to create spaceship %s: %w", spaceship.Name, err)
		}

		// Add armaments for each spaceship
		var armaments []*entities.Armament
		switch spaceship.Name {
		case "Devastator":
			armaments = []*entities.Armament{
				{SpaceshipID: spaceship.ID, Title: "Turbo Laser", Quantity: 60},
				{SpaceshipID: spaceship.ID, Title: "Ion Cannons", Quantity: 60},
				{SpaceshipID: spaceship.ID, Title: "Tractor Beam", Quantity: 10},
			}
		case "Red Five":
			armaments = []*entities.Armament{
				{SpaceshipID: spaceship.ID, Title: "Laser Cannons", Quantity: 4},
				{SpaceshipID: spaceship.ID, Title: "Proton Torpedoes", Quantity: 6},
			}
		case "Executor":
			armaments = []*entities.Armament{
				{SpaceshipID: spaceship.ID, Title: "Heavy Turbo Laser", Quantity: 250},
				{SpaceshipID: spaceship.ID, Title: "Ion Cannons", Quantity: 250},
				{SpaceshipID: spaceship.ID, Title: "Tractor Beam", Quantity: 40},
				{SpaceshipID: spaceship.ID, Title: "Point Defense", Quantity: 500},
			}
		}

		for _, armament := range armaments {
			if err := d.DB.Create(armament).Error; err != nil {
				return fmt.Errorf("failed to create armament %s for %s: %w", armament.Title, spaceship.Name, err)
			}
		}
	}

	log.Printf("Successfully seeded database with %d spaceships and admin user", len(spaceships))
	return nil
}

// Transaction executes a function within a database transaction
func (d *Database) Transaction(fn func(*gorm.DB) error) error {
	return d.DB.Transaction(fn)
}

// BeginTransaction starts a new database transaction
func (d *Database) BeginTransaction() *gorm.DB {
	return d.DB.Begin()
}
