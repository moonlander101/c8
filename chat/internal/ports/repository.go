package ports

import (
	"context"

	"github.com/moonlander101/c8-chat/internal/domain"
)

type ChatRepositoryPort interface {
	GetAllCatagoriesByServerID(ctx context.Context, serverID string) ([]domain.Catagory, error)
	GetAllChannelsByCatagoryID(ctx context.Context, serverID, catagoryID string) ([]domain.Channel, error)
	CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	GetChatUserByID(ctx context.Context, userID string) (domain.User, error)
}
