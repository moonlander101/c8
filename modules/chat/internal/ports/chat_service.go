package ports

import (
	"c8/modules/chat/internal/domain"
	"context"
)

type ChatService interface {
	ListChats(ctx context.Context) ([]domain.ChatChannelSummary, error)
}
