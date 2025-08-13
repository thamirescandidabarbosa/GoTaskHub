package service

import (
	"errors"
	"github.com/example/gotaskhub/internal/domain"
	"github.com/example/gotaskhub/internal/repository"
)

type AuthService struct {
	repo repository.UserRepository
}

func NewAuthService(r repository.UserRepository) *AuthService {
	return &AuthService{repo: r}
}

func (s *AuthService) Signup(email, password string) error {
	if email == "" || password == "" {
		return errors.New("email and password required")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	user := &domain.User{Email: email, Password: hash}
	return s.repo.Create(user)
}

func (s *AuthService) Login(email, password string) (string, uint, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return "", 0, errors.New("invalid credentials")
	}
	if err := CheckPassword(user.Password, password); err != nil {
		return "", 0, errors.New("invalid credentials")
	}
	token, err := GenerateJWT(user.ID)
	if err != nil {
		return "", 0, err
	}
	return token, user.ID, nil
}
