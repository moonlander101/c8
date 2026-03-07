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
		return errors.New("username already exists")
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
		return nil, errors.New("invalid credentials")
	}

	ok := s.passwordHasher.Compare(user.PasswordHash, cmd.Password)
	if !ok {
		fmt.Print("Wrontg passwrod")
		return nil, errors.New("invalid credentials")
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
