package database

import (
	"backend/internal/models"
	"log"

	"gorm.io/gorm"
)

func AutoMigrate(ddb *gorm.DB) error {
	log.Println("🔄 Running database migrations...")
	err := ddb.AutoMigrate(
		&models.Project{},
		&models.User{})
	if err != nil {
		return err
	}
	log.Println("✅ Database migrations completed")
	return nil
}
