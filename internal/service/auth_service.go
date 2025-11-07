package service

import (
	"errors"
	"time"

	"backend-api-erp/internal/config"
	"backend-api-erp/internal/repository"
	"backend-api-erp/internal/utils"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(email, password string) (token string, user struct {
		ID         uint64
		Name, Role string
	}, err error)
}

type authSvc struct {
	users repository.UserRepository
	cfg   config.Config
}

func NewAuthService(users repository.UserRepository, cfg config.Config) AuthService {
	return &authSvc{users: users, cfg: cfg}
}

func (s *authSvc) Login(email, password string) (string, struct {
	ID         uint64
	Name, Role string
}, error) {
	u, err := s.users.FindByEmailActive(email)
	if err != nil {
		return "", struct {
			ID         uint64
			Name, Role string
		}{}, errors.New("invalid credentials")
	}
	// VERIFY bcrypt
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", struct {
			ID         uint64
			Name, Role string
		}{}, errors.New("invalid credentials")
	}
	tok, err := utils.Sign(s.cfg.JWTSecret, u.ID, u.Role, u.CompanyID, 8*time.Hour)
	if err != nil {
		return "", struct {
			ID         uint64
			Name, Role string
		}{}, err
	}
	return tok, struct {
		ID         uint64
		Name, Role string
	}{ID: u.ID, Name: u.Name, Role: u.Role}, nil
}
