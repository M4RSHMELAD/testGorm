package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"errors"
	"regexp"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{userRepo: users}
}

func (s *UserService) Createuser(user *models.User) error {
	if err := s.validateUser(user); err != nil {
		return err
	}
	email := user.Email
	existingUser, err := s.userRepo.GetByEmail(email)
	if err == nil && existingUser != nil {
		return errors.New("email already exists")
	}
	return s.userRepo.Create(user)
}

func (s *UserService) UpdateUser(id string, updates *models.User) (*models.User, error) {
	// Получаем существующего пользователя
	existingUser, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Если email меняется - проверяем уникальность
	if updates.Email != "" && updates.Email != existingUser.Email {
		userWithSameEmail, _ := s.userRepo.GetByEmail(updates.Email)
		if userWithSameEmail != nil && userWithSameEmail.UserId.String() != id {
			return nil, errors.New("email already taken by another user")
		}
	}

	// Валидация остальных полей
	if err := s.validateUser(updates); err != nil {
		return nil, err
	}

	return s.userRepo.Update(id, updates)
}

// GetAllUsers - получение всех пользователей
func (s *UserService) GetAllUsers() ([]models.User, error) {
	// Можно добавить бизнес-логику перед получением
	// Например, проверку прав доступа, фильтрацию и т.д.

	users, err := s.userRepo.GetAll()
	if err != nil {
		return nil, errors.New("failed to fetch users")
	}

	// Можно обработать пустой список
	if len(users) == 0 {
		return []models.User{}, nil // Возвращаем пустой массив, а не nil
	}

	return users, nil
}

func (s *UserService) validateUser(user *models.User) error {
	if user.Age <= 0 {
		return errors.New("user must be 18 or older")
	}
	if user.Name == "" {
		return errors.New("name is required")
	}
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
	if !emailRegex.MatchString(user.Email) {
		return errors.New("invalid email format")
	}
	return nil
}
