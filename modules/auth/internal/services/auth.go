package services

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
	"context"
)

type authService struct {
	repo          ports.AuthRepository
	tokenProvider ports.TokenProvider
}

func (as authService) Verify(ctx context.Context, token string) (ports.TokenClaims, error) {
	verifiedToken, err := as.tokenProvider.Verify(ctx, token)
	if err != nil {
		return ports.TokenClaims{}, err
	}

	domainToken := domain.TokenClaims{
		UserID: verifiedToken.UserID,
	}

	return ports.TokenClaims{
		UserID: domainToken.UserID,
	}, nil
}

func (as authService) Login(ctx context.Context, req ports.LoginRequest) (string, error) {
	return "123", nil
}

func NewAuthService(repo ports.AuthRepository, tokenProvider ports.TokenProvider) ports.AuthService {
	return authService{
		repo:          repo,
		tokenProvider: tokenProvider,
	}
}
