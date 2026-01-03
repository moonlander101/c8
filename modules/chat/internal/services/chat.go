package services

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/ports"
	"context"
	"errors"
)

type chatService struct {
	repo ports.ChatRepository
	auth ports.AuthProvider
}

func (cs chatService) ListChats(ctx context.Context) ([]ports.ChatChannel, error) {
	user, err := cs.auth.Verify(ctx, "1234")
	if err != nil {
		return nil, err
	}
	println("Authenticated token: ", user.ID)

	channels, err := cs.repo.ListChats(ctx)
	if err != nil {
		return nil, err
	}

	return channels, nil
}

func (cs chatService) SendMessage(ctx context.Context, channelID string, typeOf string, content string) error {
	user, err := cs.auth.Verify(ctx, "1234")
	if err != nil {
		return err
	}
	println("Authenticated token: ", user.ID)

	_, err = cs.repo.GetChannelByID(ctx, channelID)
	if err != nil {
		return err
	}

	domainMsg, err := domain.NewMessage(user.ID, typeOf, content, channelID)
	if err != nil {
		return err
	}

	portMsg := ports.Message{
		ID:        domainMsg.ID,
		CreatedAt: domainMsg.CreatedAt,
		UserID:    domainMsg.UserID,
		Type:      typeOf,
		Content:   content,
		ChannelID: channelID,
	}

	err = cs.repo.SaveMessage(ctx, channelID, portMsg)
	if err != nil {
		return errors.New("Could not create a new message in the database")
	}
	return nil
}

func NewChatService(repo ports.ChatRepository, auth ports.AuthProvider) ports.ChatService {
	return &chatService{repo: repo, auth: auth}
}
