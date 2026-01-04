package services

import (
	"c8/modules/auth/config"
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
	"context"
	"errors"
)

type authService struct {
	repo             ports.AuthRepository
	tokenProvider    ports.TokenProvider
	config           config.Settings
	passwordProvider ports.PasswordProvider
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

	hashedPassword, err := as.passwordProvider.HashPassword(password)
	if err != nil {
		return ports.Token{}, err
	}

	println("hasedh pass : ", hashedPassword)
	println("Stored pass : ", user.Password)
	if user.Username != username {
		return ports.Token{}, errors.New("Invalid Credentials")
	}

	isValid, err := as.passwordProvider.VerifyPassword(password, user.Password)
	if err != nil {
		return ports.Token{}, err
	}
	if !isValid {
		return ports.Token{}, errors.New("Invalid Credentials")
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

	user := as.repo.GetUserByUsername(username)
	if user.ID != "" {
		return ports.Token{}, errors.New("User Already Registered")
	}

	hashedPassword, err := as.passwordProvider.HashPassword(password)
	if err != nil {
		return ports.Token{}, err
	}

	newUser := domain.NewUser(username, hashedPassword)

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

func NewAuthService(repo ports.AuthRepository, tokenProvider ports.TokenProvider, passwordProvider ports.PasswordProvider) ports.AuthService {
	return authService{
		repo:             repo,
		tokenProvider:    tokenProvider,
		passwordProvider: passwordProvider,
	}
}
