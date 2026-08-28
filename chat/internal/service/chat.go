package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type ChatService struct {
	repo              ports.ChatRepositoryPort
	publisher         ports.EventPublisher
	authProvider      ports.AuthProvider
	workspaceProvider ports.WorkspaceProvider
	logger            *slog.Logger
}

func NewChatService(repo ports.ChatRepositoryPort, publisher ports.EventPublisher, authProvider ports.AuthProvider, workspaceProvider ports.WorkspaceProvider, logger *slog.Logger) *ChatService {
	if logger == nil {
		logger = slog.Default()
	}
	return &ChatService{
		repo:              repo,
		publisher:         publisher,
		authProvider:      authProvider,
		workspaceProvider: workspaceProvider,
		logger:            logger.With(slog.String("component", "chat_service")),
	}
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

	err = s.publisher.PublishMessagePosted(ctx, ports.MessageCreatedEvent{
		Event:   ports.Event{ID: uuid.New().String()},
		Message: message,
	})
	if err != nil {
		return ports.CreateMessageResponse{}, err
	}

	return ports.CreateMessageResponse{
		Message: message,
	}, nil
}

func (s *ChatService) CreateCategory(ctx context.Context, req ports.CreateCategoryCmd) (ports.CreateCategoryRes, error) {
	isMember, err := s.workspaceProvider.IsUserInServer(ctx, req.UserID, req.ServerID)
	if err != nil {
		return ports.CreateCategoryRes{}, err
	}
	if !isMember {
		return ports.CreateCategoryRes{}, domain.ErrNotMember
	}

	category := domain.Category{
		ID:        uuid.NewString(),
		ServerID:  req.ServerID,
		Name:      req.Name,
		Icon:      req.Icon,
		CreatedAt: time.Now(),
	}
	err = s.repo.CreateCategory(ctx, category)

	if err != nil {
		return ports.CreateCategoryRes{}, err
	}

	return ports.CreateCategoryRes{
		Category: category,
	}, nil
}

func (s *ChatService) CanUserJoinChannel(ctx context.Context, userID string, channelID string) error {
	// TODO: implement authorization checks once the permission system is in place.
	return nil
}

func (s *ChatService) AuthorizeConnection(ctx context.Context, ticket, serverID string) (ports.AuthUser, error) {
	t, err := s.authProvider.ClaimTicket(ctx, ports.ClaimTicketCommand{Ticket: ticket})
	if err != nil {
		return ports.AuthUser{}, err
	}
	isMember, err := s.workspaceProvider.IsUserInServer(ctx, t.IssuedBy, serverID)
	if err != nil {
		return ports.AuthUser{}, err
	}
	if !isMember {
		return ports.AuthUser{}, domain.ErrNotMember
	}
	return ports.AuthUser{ID: t.IssuedBy}, nil
}

func (s *ChatService) AuthorizeRequest(ctx context.Context, tokenHeader string) (ports.AuthUser, error) {
	return s.authProvider.VerifyToken(ctx, ports.VerifyTokenCmd{TokenHeader: tokenHeader})
}
