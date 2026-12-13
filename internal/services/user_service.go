package services

import (
	"strings"

	"usersApi/internal/models"
	"usersApi/internal/repositories"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetAll() ([]models.User, error) {
	return s.repo.GetAll()
}

func (s *UserService) GetByID(id int) (*models.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) Create(input models.CreateUserInput) (*models.User, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Surname = strings.TrimSpace(input.Surname)
	input.Email = strings.TrimSpace(input.Email)
	input.Email = strings.ToLower(input.Email)

	if input.Name == "" || input.Surname == "" || input.Email == "" {
		return nil, models.ErrInvalidInput
	}

	return s.repo.Create(input)
}