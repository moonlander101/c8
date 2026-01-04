package ports

import "context"

type AuthService interface {
	Verify(ctx context.Context, token string) (TokenClaims, error)
	Login(ctx context.Context, req LoginRequest) (string, error)
}
