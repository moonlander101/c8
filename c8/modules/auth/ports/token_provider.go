package ports

import (
	"context"
)

type TokenProvider interface {
	Generate(ctx context.Context, claims TokenClaims) (Token, error)
	GenerateTicket(ctx context.Context, claims TicketClaims) (Ticket, error)
	VerifyTicket(ctx context.Context, ticketString string, tokenString string) (Ticket, error)
	Verify(ctx context.Context, token string) (Token, error)
}
