package ports

import "context"

type AuthService interface {
	Verify(ctx context.Context, token string) (Token, error)
}
