package ports

import "c8/modules/auth/internal/domain"

type Token struct {
	domain.Token
}

type TokenClaims struct {
	domain.TokenClaims
}

type Ticket struct {
	domain.Ticket
}

type TicketClaims struct {
	domain.TicketClaims
}

type User struct {
	domain.User
}

type LoginRequest struct {
	Username string
	Password string
}

type RegisterRequest struct {
	Username string
	Password string
}

type VerifyRequest struct {
	EncryptedTokenToken string
}

type AuthenticatedCommand struct {
	Token Token
}

type GenerateTokenCommand struct {
	AuthenticatedCommand AuthenticatedCommand
}

type ClaimTicketCommand struct {
	Ticket               Ticket
	AuthenticatedCommand AuthenticatedCommand
}
