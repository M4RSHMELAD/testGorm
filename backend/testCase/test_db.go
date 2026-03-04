package main

import (
	"backend/config"
	"backend/internal/models"
	"backend/pkg/database"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	// Загрузка .env
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}

	// Проверка DATABASE_URL
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL != "" {
		fmt.Println("✅ DATABASE_URL найден")
		fmt.Printf("📡 Подключение к: %s\n", maskPassword(dbURL))
	}

	// Попытка подключения
	cfg := config.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}

	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("❌ Ошибка подключения к БД: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	fmt.Println("✅ Подключение к БД успешно!")

	createUser(db)
}

func maskPassword(url string) string {
	// Простая маскировка пароля в URL
	start := len("postgresql://postgres:")
	end := start + 10
	if len(url) > end {
		return url[:start] + "***" + url[end:]
	}
	return url
}
func createUser(db *gorm.DB) error {
	userSemen := models.User{
		Email:  "testEmail@gmail.com",
		Name:   "Semen",
		Age:    20,
		Number: 12345,
	}

	semen := db.Create(&userSemen)
	_ = semen.Error

	userDiman := models.User{
		Email:  "testEmail2@gmail.com",
		Name:   "Diman",
		Age:    34,
		Number: 12345,
	}

	diman := db.Create(&userDiman)
	_ = diman.Error

	projectGoogle := models.Project{
		Name:        "Google",
		Description: "Google Project",
		AuthorId:    userSemen.UserId,
		Author:      userSemen,
		Members:     []models.User{userDiman},
	}
	_ = db.Create(&projectGoogle)
	return nil
}
