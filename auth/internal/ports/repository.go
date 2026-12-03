package ports

import (
	"context"

	"github.com/moonlander101/c8-auth/internal/domain"
)

type AuthRepository interface {
	Create(ctx context.Context, auth *domain.AuthUser) error
	FindByUsername(ctx context.Context, username string) (*domain.AuthUser, error)
	FindUsernameByID(ctx context.Context, userID string) (string, error)
	FindByClientID(ctx context.Context, clientID string) (*domain.ServiceAccount, error)
	CreateServiceAccount(ctx context.Context, serviceAccount *domain.ServiceAccount) error
}
