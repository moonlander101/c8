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

func (cs chatService) ListChats(ctx context.Context, req ports.AuthenticatedCommand) ([]ports.ChatChannel, error) {
	user, err := cs.auth.Verify(ctx, req.Token)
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

func (cs chatService) SendMessage(ctx context.Context, req ports.SendMessageCommand) error {
	user, err := cs.auth.Verify(ctx, req.Token)
	if err != nil {
		return err
	}
	println("Authenticated token: ", user.ID)

	_, err = cs.repo.GetChannelByID(ctx, req.ChannelID)
	if err != nil {
		return err
	}

	domainMsg, err := domain.NewMessage(user.ID, req.TypeOf, req.Content, req.ChannelID)
	if err != nil {
		return err
	}

	portMsg := ports.Message{
		ID:        domainMsg.ID,
		CreatedAt: domainMsg.CreatedAt,
		UserID:    domainMsg.UserID,
		Type:      req.TypeOf,
		Content:   req.Content,
		ChannelID: req.ChannelID,
	}

	err = cs.repo.SaveMessage(ctx, req.ChannelID, portMsg)
	if err != nil {
		return errors.New("Could not create a new message in the database")
	}
	return nil
}

func NewChatService(repo ports.ChatRepository, auth ports.AuthProvider) ports.ChatService {
	return &chatService{repo: repo, auth: auth}
}
