package ports

import (
	"context"

	"github.com/moonlander101/c8-chat/internal/domain"
)

type ChatRepositoryPort interface {
	GetAllCatagoriesByServerID(ctx context.Context, serverID string) ([]domain.CatagoryWithChannels, error)
	CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	GetChatUserByID(ctx context.Context, userID string) (domain.User, error)
}
