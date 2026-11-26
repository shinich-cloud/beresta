package service

import (
	"errors"

	"beresta/internal/auth"
	"beresta/internal/model"
	"beresta/internal/repository"
)

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Register(username, email, password string) error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	user := model.User{
		Username: username,
		Email:    email,
		Password: hash,
	}

	return s.repo.Create(user)
}

func (s *AuthService) Login(email, password string) (string, int64, error) {
	user, err := s.repo.GetByEmail(email)
	if err != nil {
		return "", 0, err
	}

	if !auth.CheckPassword(user.Password, password) {
		return "", 0, errors.New("invalid credentials")
	}

	token, err := auth.GenerateJWT(user.ID)
	if err != nil {
		return "", 0, err
	}

	return token, user.ID, nil
}
