package ports

import "context"

type AuthProvider interface {
	Verify(ctx context.Context, token string) (TokenValue, error)
}

type TokenValue struct {
	ID string
}
