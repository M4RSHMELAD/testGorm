package repository

import (
	"backend/internal/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// GetByEmail - получение пользователя по email
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Пользователь не найден - это не ошибка
		}
		return nil, err
	}
	return &user, nil
}

// Create - создание пользователя
func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

// Update - обновление пользователя
func (r *UserRepository) Update(id string, user *models.User) (*models.User, error) {
	err := r.db.Model(&models.User{}).Where("user_id = ?", id).Updates(user).Error
	return user, err
}

func (r *UserRepository) GetAll() ([]models.User, error) {
	var users []models.User
	err := r.db.Find(&users).Error
	return users, err
}

// GetByID - получение по ID
func (r *UserRepository) GetByID(id string) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, "user_id = ?", id).Error
	return &user, err
}
