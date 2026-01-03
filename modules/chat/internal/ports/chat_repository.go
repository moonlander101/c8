package ports

import (
	"c8/modules/chat/internal/domain"
	"context"
)

type ChatRepository interface {
	ListChats(ctx context.Context) ([]domain.ChatChannel, error)
	GetChannelByID(ctx context.Context, channelID string) (domain.ChatChannel, error)
	SaveMessage(ctx context.Context, channelID string, message domain.Message) error
}
