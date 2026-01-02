package services

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/internal/ports"
	"context"
)

type chatService struct {
	repo ports.ChatRepository
	auth ports.AuthProvider
}

func (cs chatService) ListChats(ctx context.Context) ([]domain.ChatChannel, error) {
	user, err := cs.auth.Verify(ctx, "1234")
	if err != nil {
		return nil, err
	}
	println("Authenticated token: ", user.ID)
	res, err := cs.repo.ListChats(ctx)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func NewChatService(repo ports.ChatRepository, auth ports.AuthProvider) ports.ChatService {
	return &chatService{repo: repo, auth: auth}
}
