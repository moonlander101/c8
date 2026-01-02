package services

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/internal/ports"
	"context"
)

type chatService struct {
	repo ports.ChatRepository
}

func (cs chatService) ListChats(ctx context.Context) ([]domain.ChatChannelSummary, error) {
	res, err := cs.repo.ListChats(ctx)
	if err != nil {
		return nil, err
	}
	chatSummary := []domain.ChatChannelSummary{}
	for _, cc := range res {
		chatSummary = append(chatSummary, domain.ChatChannelSummary{
			Name: cc.Name,
			ID:   cc.ID,
		})
	}
	return chatSummary, nil
}

func NewChatService(repo ports.ChatRepository) ports.ChatService {
	return &chatService{repo: repo}
}
