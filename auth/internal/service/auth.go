package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
)

type AuthService struct {
	repo              ports.AuthRepository
	authTokenProvider ports.AuthTokenProvider
	passwordHasher    ports.PasswordHasher
}

func NewAuthService(repo ports.AuthRepository, authTokenProvider ports.AuthTokenProvider, passwordHasher ports.PasswordHasher) ports.AuthService {
	return &AuthService{
		repo:              repo,
		authTokenProvider: authTokenProvider,
		passwordHasher:    passwordHasher,
	}
}

func (s *AuthService) Register(ctx context.Context, cmd ports.RegisterCommand) error {
	user, err := s.repo.FindByUsername(ctx, cmd.Username)
	if err != nil {
		return err
	}
	if user != nil {
		return domain.ErrUsernameExists
	}

	passwordHash, err := s.passwordHasher.Hash(cmd.Password)
	if err != nil {
		return err
	}

	return s.repo.Create(ctx, &domain.AuthUser{
		ID:           uuid.New().String(),
		Username:     cmd.Username,
		PasswordHash: passwordHash,
	})
}

func (s *AuthService) Login(ctx context.Context, cmd ports.LoginCommand) (*ports.LoginResult, error) {
	user, err := s.repo.FindByUsername(ctx, cmd.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		fmt.Println("No user")
		return nil, domain.ErrInvalidCredentials
	}

	ok := s.passwordHasher.Compare(user.PasswordHash, cmd.Password)
	if !ok {
		fmt.Print("Wrontg passwrod")
		return nil, domain.ErrInvalidCredentials
	}

	now := time.Now().Unix()

	token, err := s.authTokenProvider.GenerateToken(domain.AuthToken{
		Subject:   user.ID,
		CreatedAt: now,
		ExpiresAt: now + 3600,
	})

	if err != nil {
		return nil, err
	}

	return &ports.LoginResult{
		UserID:      user.ID,
		AccessToken: token,
	}, nil
}

func (s *AuthService) LoginServiceAccount(ctx context.Context, cmd ports.LoginServiceAccountCommand) (*ports.LoginServiceAccountResult, error) {
	account, err := s.repo.FindByClientID(ctx, cmd.ClientID)
	if errors.Is(err, domain.ErrServiceAccNotFound) {
		return nil, err
	} else if err != nil {
		return nil, err
	}

	correctSecret := s.passwordHasher.Compare(account.Secret, cmd.Secret)
	if !correctSecret {
		return nil, domain.ErrInvalidCredentials
	}

	now := time.Now().Unix()
	accessToken, err := s.authTokenProvider.GenerateServiceAccountToken(domain.ServiceAccountToken{
		AuthToken: domain.AuthToken{
			Subject:   account.ID,
			CreatedAt: now,
			ExpiresAt: now + 3600*24,
		},
		Scopes: account.Scopes,
	})
	if err != nil {
		return nil, err
	}

	res := &ports.LoginServiceAccountResult{
		ClientID:    account.ID,
		AccessToken: accessToken,
	}

	return res, nil
}
