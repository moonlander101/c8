package ports

import (
	"context"

	"github.com/moonlander101/c8-chat/internal/domain"
)

type ChatRepositoryPort interface {
	GetAllCategoriesByServerID(ctx context.Context, serverID string) ([]domain.CategoryWithChannels, error)
	GetMessagesByChannelID(ctx context.Context, channelID string, page int, count int) ([]domain.MessageWithUser, int, error)
	CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	GetChatUserByID(ctx context.Context, userID string) (domain.User, error)
}
