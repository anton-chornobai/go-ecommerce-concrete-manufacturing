package application

import (
	"fmt"

	"github.com/anton-chornobai/beton.git/internal/modules/user/domain"
	jwtmanager "github.com/anton-chornobai/beton.git/internal/modules/auth/infra/jwt"
)

type UserService struct {
	repo domain.Repository
}

func NewUserService(repo domain.Repository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByPhone(number string) (*domain.User, error) {
	return s.repo.GetByPhone(number)
}

func (s *UserService) GetByID(token string) (*domain.User, error) {
	claims, err := jwtmanager.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("couldnt parse claims: %w", err)
	}

	id, ok := claims["sub"].(string)
	if !ok || id == "" {
		return nil, fmt.Errorf("sub claim missing or invalid")
	}

	return s.repo.GetByID(id)
}
