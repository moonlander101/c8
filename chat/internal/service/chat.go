package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type ChatService struct {
	repo      ports.ChatRepositoryPort
	publisher ports.EventPublisher
}

func NewChatService(repo ports.ChatRepositoryPort, publisher ports.EventPublisher) *ChatService {
	return &ChatService{repo: repo, publisher: publisher}
}

func (s *ChatService) ListCatagories(ctx context.Context, req ports.ListCatagoriesQuery) ([]domain.Catagory, error) {
	return s.repo.GetAllCatagoriesByServerID(ctx, req.ServerID)
}

func (s *ChatService) ListCatagoryChannels(ctx context.Context, req ports.ListCatagoryChannelsQuery) ([]domain.Channel, error) {
	return s.repo.GetAllChannelsByCatagoryID(ctx, req.ServerID, req.CatagoryID)
}

func (s *ChatService) CreateMessage(ctx context.Context, req ports.CreateMessageCommand) (ports.CreateMessageResponse, error) {
	user, err := s.repo.GetChatUserByID(ctx, req.UserID)

	newMessage := domain.Message{
		ID:        uuid.New().String(),
		CreatedAt: time.Now(),
		UserID:    req.UserID,
		TypeOf:    req.TypeOf,
		Content:   req.Content,
		ChannelID: req.ChannelID,
	}

	message, err := s.repo.CreateMessage(ctx, newMessage)
	if err != nil {
		return ports.CreateMessageResponse{}, err
	}

	err = s.publisher.PublishMessagePosted(ctx, ports.MessageCreatedEvent{Message: message, User: user})
	if err != nil {
		return ports.CreateMessageResponse{}, err
	}

	return ports.CreateMessageResponse{
		Message: message,
		User:    user,
	}, nil
}
