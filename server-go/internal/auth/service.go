package auth

import (
	"fmt"

	"github.com/xinchao/server-go/internal/user"
	"github.com/xinchao/server-go/pkg/jwt"
)

type Service struct {
	userRepo       *user.Repository
	jwtSecret      string
	googleClientID string
}

func NewService(userRepo *user.Repository, jwtSecret, googleClientID string) *Service {
	return &Service{
		userRepo:       userRepo,
		jwtSecret:      jwtSecret,
		googleClientID: googleClientID,
	}
}

func (s *Service) LoginOrCreateByEmail(email string) (string, *user.User, error) {
	u, err := s.userRepo.GetByEmail(email)
	if err == nil {
		token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
		if err != nil {
			return "", nil, fmt.Errorf("generate token: %w", err)
		}
		return token, u, nil
	}
	u, err = s.userRepo.CreateByEmail(email)
	if err != nil {
		return "", nil, fmt.Errorf("create user: %w", err)
	}
	token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	return token, u, nil
}

func (s *Service) LoginByGoogle(googleID, email string) (string, *user.User, error) {
	u, err := s.userRepo.GetByGoogleID(googleID)
	if err == nil {
		token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
		if err != nil {
			return "", nil, fmt.Errorf("generate token: %w", err)
		}
		return token, u, nil
	}
	u, err = s.userRepo.CreateByGoogle(googleID, email)
	if err != nil {
		return "", nil, fmt.Errorf("create user: %w", err)
	}
	token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	return token, u, nil
}