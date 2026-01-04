package ports

import (
	"context"
)

type TokenProvider interface {
	Generate(ctx context.Context, claims TokenClaims) (Token, error)
	Verify(ctx context.Context, token string) (TokenClaims, error)
}
