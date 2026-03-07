package ports

import (
	"context"

	"github.com/moonlander101/c8-auth/internal/domain"
)

type TicketRepository interface {
	Create(ctx context.Context, ticket *domain.Ticket) error
	FindByID(ctx context.Context, id string) (*domain.Ticket, error)
	Update(ctx context.Context, ticket *domain.Ticket) error
}

type ClaimTicketCommand struct {
	Ticket string `json:"ticket"`
}

type TicketService interface {
	IssueTicket(ctx context.Context, token string) (*domain.Ticket, error)
	ClaimTicket(ctx context.Context, cmd ClaimTicketCommand) (*domain.Ticket, error)
}
