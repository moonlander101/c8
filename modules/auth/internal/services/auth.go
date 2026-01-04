package services

import (
	"c8/modules/auth/config"
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
	"context"
	"errors"

	"golang.org/x/crypto/argon2"
)

type authService struct {
	repo          ports.AuthRepository
	tokenProvider ports.TokenProvider
	config        config.Settings
}

func (as authService) Verify(ctx context.Context, req ports.VerifyRequest) (ports.Token, error) {
	verifiedToken, err := as.tokenProvider.Verify(ctx, req.Token)
	if err != nil {
		return ports.Token{}, err
	}

	return ports.Token{
		Token: domain.Token{
			EncryptedToken: req.Token,
			TokenClaims:    domain.TokenClaims{UserID: verifiedToken.UserID},
		},
	}, nil
}

func (as authService) Login(ctx context.Context, req ports.LoginRequest) (ports.Token, error) {
	username := req.Username
	password := req.Password

	user := as.repo.GetUserByUsername(username)

	hashedPassword := argon2.IDKey([]byte(password), []byte(as.config.Salt), 1, 64*1024, 4, 32)

	if user.Username != username || user.Password != string(hashedPassword) {
		return ports.Token{}, errors.New("Missing Required Fields")
	}
	claims := ports.TokenClaims{
		TokenClaims: domain.TokenClaims{
			UserID: user.ID,
		},
	}

	token, err := as.tokenProvider.Generate(ctx, claims)
	if err != nil {
		return ports.Token{}, err
	}

	return token, nil
}

func (as authService) Register(ctx context.Context, req ports.RegisterRequest) (ports.Token, error) {
	username := req.Username
	password := req.Password

	hashedPassword := argon2.IDKey([]byte(password), []byte(as.config.Salt), 1, 64*1024, 4, 32)

	user := as.repo.GetUserByUsername(username)
	if user.ID != "" {
		return ports.Token{}, nil
	}

	newUser := domain.NewUser(username, string(hashedPassword))

	createdUser := as.repo.CreateUser(ports.User{
		User: domain.User{
			ID:       newUser.ID,
			Username: newUser.Username,
			Password: newUser.Password,
		},
	})

	claims := ports.TokenClaims{
		TokenClaims: domain.TokenClaims{
			UserID: createdUser.ID,
		},
	}

	token, err := as.tokenProvider.Generate(ctx, claims)
	if err != nil {
		return ports.Token{}, err
	}

	return token, nil
}

func NewAuthService(repo ports.AuthRepository, tokenProvider ports.TokenProvider) ports.AuthService {
	return authService{
		repo:          repo,
		tokenProvider: tokenProvider,
	}
}
