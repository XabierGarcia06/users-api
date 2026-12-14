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

func (s *UserService) normalizeAndValidate(input models.CreateUserInput) (models.CreateUserInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Surname = strings.TrimSpace(input.Surname)
	input.Email = strings.TrimSpace(input.Email)
	input.Email = strings.ToLower(input.Email)

	if input.Name == "" || input.Surname == "" || input.Email == "" {
		return models.CreateUserInput{}, models.ErrInvalidInput
	}

	return input, nil
}

func (s *UserService) Create(input models.CreateUserInput) (*models.User, error) {
	input, err := s.normalizeAndValidate(input)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(input)
}

func (s *UserService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *UserService) Update(id int, input models.CreateUserInput) (*models.User, error) {
	input, err := s.normalizeAndValidate(input)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(id, input)
}

