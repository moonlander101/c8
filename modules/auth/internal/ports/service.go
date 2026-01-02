package ports

import (
	"c8/modules/auth/internal/domain"
	"context"
)

type AuthService interface {
	Verify(ctx context.Context, token string) (domain.Token, error)
}
