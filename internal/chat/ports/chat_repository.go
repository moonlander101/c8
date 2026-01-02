package ports

import (
	"c8/internal/chat/domain"
	"context"
)

type ChatRepository interface {
	ListChats(ctx context.Context) ([]domain.ChatChannel, error)
}
