package db

import (
	"fmt"
	"internal_transfer_system/pkg/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Init initializes the database connection.
// In a real-world application, the DSN should be loaded from a config file.
func Init() (*gorm.DB, error) {
	// The user specified 'pg-db' as the container name.
	dsn := "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}

// AutoMigrate runs the database migration.
func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(&models.Account{}, &models.Transaction{})
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	return nil
}
