package ports

import "context"

type TokenProvider interface {
	Generate(ctx context.Context, claims TokenClaims) (string, error)
	Verify(ctx context.Context, token string) (TokenClaims, error)
}
