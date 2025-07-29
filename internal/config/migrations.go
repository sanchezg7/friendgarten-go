package config

import (
	"log"

	"gorm.io/gorm"
	"thinking-of-u-go/internal/models"
)

// MigrateDB performs database migrations for all models
func MigrateDB(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// Auto migrate the models
	err := db.AutoMigrate(
		&models.User{},
		&models.Notification{},
	)

	if err != nil {
		log.Printf("Error during migration: %v", err)
		return err
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// InitDB initializes the database connection and runs migrations
func InitDB() (*gorm.DB, error) {
	// Load environment variables
	LoadEnv()

	// Connect to the database
	db, err := ConnectDB()
	if err != nil {
		return nil, err
	}

	// Run migrations
	if err := MigrateDB(db); err != nil {
		return nil, err
	}

	return db, nil
}