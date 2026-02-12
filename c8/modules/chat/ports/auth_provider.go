package ports

import (
	"context"
)

type AuthProvider interface {
	Verify(ctx context.Context, token string) (Principal, error)
	ClaimTicket(ctx context.Context, ticket string, token string) error
}
