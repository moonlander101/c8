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
	token, err := as.tokenProvider.Verify(ctx, req.EncryptedTokenToken)
	if err != nil {
		return ports.Token{}, err
	}

	return token, nil
}

func (as authService) Login(ctx context.Context, req ports.LoginRequest) (ports.Token, error) {
	username := req.Username
	password := req.Password

	user := as.repo.GetUserByUsername(username)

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

func (as authService) GenerateTicket(ctx context.Context, req ports.GenerateTokenCommand) (ports.Ticket, error) {
	ticket, err := as.tokenProvider.GenerateTicket(ctx, ports.TicketClaims{
		TicketClaims: domain.TicketClaims{
			UserID: req.AuthenticatedCommand.Token.UserID,
		},
	})
	if err != nil {
		return ports.Ticket{}, err
	}

	err = as.repo.CreateTicket(ticket)
	if err != nil {
		return ports.Ticket{}, err
	}

	return ticket, nil
}

func (as authService) ClaimTicket(ctx context.Context, req ports.ClaimTicketCommand) error {
	claims, err := as.tokenProvider.Verify(ctx, req.AuthenticatedCommand.Token.EncryptedToken)
	if err != nil {
		return err
	}

	verifiedTicket, err := as.tokenProvider.VerifyTicket(ctx, req.Ticket.SignedTicket)
	if err != nil {
		return err
	}

	if claims.UserID != verifiedTicket.Claims.UserID {
		return errors.New("Ticket does not belong to the user")
	}

	ticket, err := as.repo.GetTicketByID(verifiedTicket.ID)
	if err != nil {
		return err
	}

	if ticket.Claimed {
		return errors.New("Ticket has already been claimed")
	}

	_, err = as.repo.ClaimTicket(verifiedTicket.ID)
	if err != nil {
		return err
	}

	return nil
}

func NewAuthService(repo ports.AuthRepository, tokenProvider ports.TokenProvider, passwordProvider ports.PasswordProvider) ports.AuthService {
	return authService{
		repo:             repo,
		tokenProvider:    tokenProvider,
		passwordProvider: passwordProvider,
	}
}
