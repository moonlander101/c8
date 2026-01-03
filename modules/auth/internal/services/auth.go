package services

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
	"context"
)

type authService struct {
	repo ports.AuthRepository
}

func (as authService) Verify(ctx context.Context, token string) (ports.Token, error) {
	domainToken := domain.Token{
		UserID: "1",
	}

	return ports.Token{
		UserID: domainToken.UserID,
	}, nil
}

func NewAuthService(repo ports.AuthRepository) ports.AuthService {
	return authService{
		repo: repo,
	}
}
