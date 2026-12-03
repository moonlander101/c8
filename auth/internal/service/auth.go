package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
)

type AuthService struct {
	repo              ports.AuthRepository
	authTokenProvider ports.AuthTokenProvider
	passwordHasher    ports.PasswordHasher
	logger            *slog.Logger
}

func NewAuthService(repo ports.AuthRepository, authTokenProvider ports.AuthTokenProvider, passwordHasher ports.PasswordHasher, logger *slog.Logger) ports.AuthService {
	if logger == nil {
		logger = slog.Default()
	}
	return &AuthService{
		repo:              repo,
		authTokenProvider: authTokenProvider,
		passwordHasher:    passwordHasher,
		logger:            logger.With(slog.String("component", "auth_service")),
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

	err = s.repo.Create(ctx, &domain.AuthUser{
		ID:           uuid.New().String(),
		Username:     cmd.Username,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return err
	}

	s.logger.DebugContext(ctx, "user registered", slog.String("username", cmd.Username))
	return nil
}

func (s *AuthService) GetUsername(ctx context.Context, userID string) (string, error) {
	if userID == "" {
		return "", domain.ErrInvalidInput
	}
	return s.repo.FindUsernameByID(ctx, userID)
}

func (s *AuthService) Login(ctx context.Context, cmd ports.LoginCommand) (*ports.LoginResult, error) {
	user, err := s.repo.FindByUsername(ctx, cmd.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		s.logger.WarnContext(ctx, "failed login: unknown user", slog.String("username", cmd.Username))
		return nil, domain.ErrInvalidCredentials
	}

	ok := s.passwordHasher.Compare(user.PasswordHash, cmd.Password)
	if !ok {
		s.logger.WarnContext(ctx, "failed login: bad password", slog.String("username", cmd.Username))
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

	s.logger.DebugContext(ctx, "login successful", slog.String("user_id", user.ID))
	return &ports.LoginResult{
		UserID:      user.ID,
		AccessToken: token,
	}, nil
}

func (s *AuthService) LoginServiceAccount(ctx context.Context, cmd ports.LoginServiceAccountCommand) (*ports.LoginServiceAccountResult, error) {
	account, err := s.repo.FindByClientID(ctx, cmd.ClientID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		s.logger.WarnContext(ctx, "failed service account login: unknown client id", slog.String("client_id", cmd.ClientID))
		return nil, domain.ErrInvalidCredentials
	}

	correctSecret := s.passwordHasher.Compare(account.Secret, cmd.Secret)
	if !correctSecret {
		s.logger.WarnContext(ctx, "failed service account login: bad secret", slog.String("client_id", cmd.ClientID))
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

	s.logger.DebugContext(ctx, "service account login successful", slog.String("client_id", account.ID))
	res := &ports.LoginServiceAccountResult{
		ClientID:    account.ID,
		AccessToken: accessToken,
	}

	return res, nil
}
