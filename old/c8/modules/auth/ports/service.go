package ports

import "context"

type AuthService interface {
	Verify(ctx context.Context, req VerifyRequest) (Token, error)
	Login(ctx context.Context, req LoginRequest) (Token, error)
	Register(ctx context.Context, req RegisterRequest) (Token, error)
	GenerateTicket(ctx context.Context, req GenerateTokenCommand) (Ticket, error)
	ClaimTicket(ctx context.Context, req ClaimTicketCommand) error
}
