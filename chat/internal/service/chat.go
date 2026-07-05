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

func (s *ChatService) ListCategories(ctx context.Context, req ports.ListCategoriesQuery) ([]domain.CategoryWithChannels, error) {
	return s.repo.GetAllCategoriesByServerID(ctx, req.ServerID)
}

func (s *ChatService) ListMessages(ctx context.Context, req ports.ListMessagesCommand) (ports.ListMessagesResponse, error) {
	messages, totalCount, err := s.repo.GetMessagesByChannelID(ctx, req.ChannelID, req.Page, req.Count)
	if err != nil {
		return ports.ListMessagesResponse{}, err
	}

	return ports.ListMessagesResponse{
		Messages:   messages,
		TotalCount: totalCount,
		Page:       req.Page,
	}, nil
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

func (s *ChatService) CanUserJoinChannel(ctx context.Context, userID string, channelID string) (bool, error) {
	// TODO: implement authorization checks
	return true, nil
}
