package ports

import (
	"c8/internal/chat/domain"
	"context"
)

type ChatService interface {
	ListChats(ctx context.Context) ([]domain.ChatChannelSummary, error)
}
