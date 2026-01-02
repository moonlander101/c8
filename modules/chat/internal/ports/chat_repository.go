package ports

import (
	"c8/modules/chat/internal/domain"
	"context"
)

type ChatRepository interface {
	ListChats(ctx context.Context) ([]domain.ChatChannel, error)
}
