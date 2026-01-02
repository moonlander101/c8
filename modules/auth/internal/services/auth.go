package services

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/internal/ports"
	"context"
)

type authService struct {
	repo ports.AuthRepository
}

func (as authService) Verify(ctx context.Context, token string) (domain.Token, error) {
	return domain.Token{
		UserID: "1",
	}, nil
}

func NewAuthService(repo ports.AuthRepository) ports.AuthService {
	return authService{
		repo: repo,
	}
}
