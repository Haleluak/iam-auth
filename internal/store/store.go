package store

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"iam-auth/internal/features/organization"
)

func ConnectDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Dynamic migration: In a true "core", this would be handled by a migration manager
	if err := db.AutoMigrate(&organization.Organization{}); err != nil {
		return nil, fmt.Errorf("migration failed: %w", err)
	}

	log.Println("Database migration completed")
	return db, nil
}
