package ports

import (
	"c8/modules/chat/internal/domain"
	"context"
)

type ChatService interface {
	ListChats(ctx context.Context) ([]domain.ChatChannel, error)
	SendMessage(ctx context.Context, channelID string, typeOf string, content string) error
}
