package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

const maxChannelNameLength = 32

type ChatService struct {
	repo              ports.ChatRepositoryPort
	mediaRepo         ports.MediaRepository
	mediaStore        ports.MediaStore
	publisher         ports.EventPublisher
	authProvider      ports.AuthProvider
	workspaceProvider ports.WorkspaceProvider
	logger            *slog.Logger
}

func NewChatService(repo ports.ChatRepositoryPort, mediaRepo ports.MediaRepository, publisher ports.EventPublisher, authProvider ports.AuthProvider, workspaceProvider ports.WorkspaceProvider, mediaStore ports.MediaStore, logger *slog.Logger) *ChatService {
	if logger == nil {
		logger = slog.Default()
	}
	return &ChatService{
		repo:              repo,
		mediaRepo:         mediaRepo,
		mediaStore:        mediaStore,
		publisher:         publisher,
		authProvider:      authProvider,
		workspaceProvider: workspaceProvider,
		logger:            logger.With(slog.String("component", "chat_service")),
	}
}

func (s *ChatService) ListCategories(ctx context.Context, req ports.ListCategoriesQuery) ([]domain.CategoryWithChannels, error) {
	if err := s.requireWorkspaceMembership(ctx, req.UserID, req.ServerID); err != nil {
		return nil, err
	}
	return s.repo.GetAllCategoriesByServerID(ctx, req.ServerID)
}

func (s *ChatService) ListMessages(ctx context.Context, req ports.ListMessagesCommand) (ports.ListMessagesResponse, error) {
	if err := s.authorizeChannelAccess(ctx, req.UserID, req.ChannelID, req.ServerID); err != nil {
		return ports.ListMessagesResponse{}, err
	}
	messages, totalCount, err := s.repo.GetMessagesByChannelID(ctx, req.ServerID, req.ChannelID, req.UserID, req.Page, req.Count)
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
	if err := s.authorizeChannelAccess(ctx, req.UserID, req.ChannelID, req.ServerID); err != nil {
		return ports.CreateMessageResponse{}, err
	}
	if req.TypeOf == domain.MessageTypeImage {
		mediaFile, err := s.mediaRepo.FindByID(ctx, req.Content)
		if err != nil {
			return ports.CreateMessageResponse{}, err
		}
		if mediaFile == nil ||
			mediaFile.SenderID != req.UserID ||
			mediaFile.ServerID != req.ServerID ||
			mediaFile.ChannelID != req.ChannelID {
			return ports.CreateMessageResponse{}, domain.ErrInvalidMedia
		}
	}

	user, err := s.repo.GetChatUserByID(ctx, req.ServerID, req.UserID)
	if err != nil {
		return ports.CreateMessageResponse{}, err
	}

	newMessage := domain.Message{
		ID:        uuid.New().String(),
		CreatedAt: time.Now(),
		UserID:    req.UserID,
		TypeOf:    req.TypeOf,
		Content:   req.Content,
		ChannelID: req.ChannelID,
		Reactions: map[string]int{},
	}

	message, err := s.repo.CreateMessage(ctx, newMessage)
	if err != nil {
		return ports.CreateMessageResponse{}, err
	}

	err = s.publisher.PublishMessagePosted(ctx, ports.MessageCreatedEvent{
		Event: ports.Event{ID: uuid.New().String()},
		Message: domain.MessageWithUser{
			Message: message,
			User:    user,
		},
	})
	if err != nil {
		return ports.CreateMessageResponse{}, err
	}

	return ports.CreateMessageResponse{
		Message: message,
	}, nil
}

func (s *ChatService) ChangeReaction(ctx context.Context, req ports.ChangeReactionCommand) (ports.ChangeReactionResponse, error) {
	if !domain.AllowedReactions[req.ReactionID] {
		return ports.ChangeReactionResponse{}, fmt.Errorf("%w: unsupported reaction", domain.ErrInvalidInput)
	}
	if req.Operation != domain.ReactionOperationAdd && req.Operation != domain.ReactionOperationRemove {
		return ports.ChangeReactionResponse{}, fmt.Errorf("%w: unsupported reaction operation", domain.ErrInvalidInput)
	}

	message, serverID, err := s.authorizeMessageAccess(ctx, req.UserID, req.MessageID)
	if err != nil {
		return ports.ChangeReactionResponse{}, err
	}
	if message.ChannelID != req.ChannelID {
		return ports.ChangeReactionResponse{}, domain.ErrMessageNotInChannel
	}
	if serverID != req.ServerID {
		return ports.ChangeReactionResponse{}, domain.ErrChannelNotInServer
	}

	change, err := s.repo.ChangeReaction(ctx, domain.MessageReaction{
		ID:         uuid.NewString(),
		MessageID:  req.MessageID,
		ChannelID:  req.ChannelID,
		UserID:     req.UserID,
		ReactionID: req.ReactionID,
		CreatedAt:  time.Now().UTC(),
	}, req.Operation)
	if err != nil {
		return ports.ChangeReactionResponse{}, err
	}

	if change.Changed && change.PreviousReactionID != "" && change.CurrentReactionID != "" {
		if err := s.publisher.PublishReactionReplaced(ctx, ports.ReactionReplacedEvent{
			Event:              ports.Event{ID: uuid.NewString()},
			MessageID:          req.MessageID,
			ChannelID:          req.ChannelID,
			UserID:             req.UserID,
			PreviousReactionID: change.PreviousReactionID,
			CurrentReactionID:  change.CurrentReactionID,
		}); err != nil {
			return ports.ChangeReactionResponse{}, err
		}
	} else if change.Changed && change.PreviousReactionID != "" {
		if err := s.publisher.PublishReactionChanged(ctx, ports.ReactionChangedEvent{
			Event:      ports.Event{ID: uuid.NewString()},
			MessageID:  req.MessageID,
			ChannelID:  req.ChannelID,
			ReactionID: change.PreviousReactionID,
			UserID:     req.UserID,
			Operation:  domain.ReactionOperationRemove,
			Delta:      -1,
		}); err != nil {
			return ports.ChangeReactionResponse{}, err
		}
	} else if change.Changed && change.CurrentReactionID != "" {
		if err := s.publisher.PublishReactionChanged(ctx, ports.ReactionChangedEvent{
			Event:      ports.Event{ID: uuid.NewString()},
			MessageID:  req.MessageID,
			ChannelID:  req.ChannelID,
			ReactionID: change.CurrentReactionID,
			UserID:     req.UserID,
			Operation:  domain.ReactionOperationAdd,
			Delta:      1,
		}); err != nil {
			return ports.ChangeReactionResponse{}, err
		}
	}

	return ports.ChangeReactionResponse{
		MessageID:         req.MessageID,
		ReactionID:        req.ReactionID,
		CurrentReactionID: change.CurrentReactionID,
		Reacted:           change.CurrentReactionID == req.ReactionID,
		Changed:           change.Changed,
	}, nil
}

func (s *ChatService) ListReactionUsers(ctx context.Context, req ports.ListReactionUsersCommand) (ports.ListReactionUsersResponse, error) {
	if !domain.AllowedReactions[req.ReactionID] {
		return ports.ListReactionUsersResponse{}, fmt.Errorf("%w: unsupported reaction", domain.ErrInvalidInput)
	}
	if req.Limit < 1 || req.Limit > 50 {
		return ports.ListReactionUsersResponse{}, fmt.Errorf("%w: limit must be between 1 and 50", domain.ErrInvalidInput)
	}
	_, workspaceID, err := s.authorizeMessageAccess(ctx, req.UserID, req.MessageID)
	if err != nil {
		return ports.ListReactionUsersResponse{}, err
	}

	var cursor *domain.ReactionCursor
	if req.Cursor != "" {
		decoded, err := decodeReactionCursor(req.Cursor)
		if err != nil {
			return ports.ListReactionUsersResponse{}, fmt.Errorf("%w: invalid cursor", domain.ErrInvalidInput)
		}
		cursor = decoded
	}

	reactors, totalCount, nextCursor, err := s.repo.GetReactionUsers(ctx, workspaceID, req.MessageID, req.ReactionID, req.Limit, cursor)
	if err != nil {
		return ports.ListReactionUsersResponse{}, err
	}
	users := make([]domain.User, len(reactors))
	for i, reactor := range reactors {
		users[i] = reactor.User
	}

	next := ""
	if nextCursor != nil {
		next, err = encodeReactionCursor(nextCursor)
		if err != nil {
			return ports.ListReactionUsersResponse{}, err
		}
	}

	return ports.ListReactionUsersResponse{
		Users:      users,
		TotalCount: totalCount,
		NextCursor: next,
	}, nil
}

func (s *ChatService) authorizeChannelAccess(ctx context.Context, userID, channelID, workspaceID string) error {
	actualWorkspaceID, err := s.repo.GetChannelServerID(ctx, channelID)
	if err != nil {
		return err
	}
	if actualWorkspaceID == "" {
		return domain.ErrChannelNotFound
	}
	if actualWorkspaceID != workspaceID {
		return domain.ErrChannelNotInServer
	}
	return s.requireWorkspaceMembership(ctx, userID, actualWorkspaceID)
}

func (s *ChatService) requireWorkspaceMembership(ctx context.Context, userID, workspaceID string) error {
	isMember, err := s.workspaceProvider.IsUserInServer(ctx, userID, workspaceID)
	if err != nil {
		return err
	}
	if !isMember {
		return domain.ErrNotMember
	}
	return nil
}

func (s *ChatService) authorizeMessageAccess(ctx context.Context, userID, messageID string) (domain.Message, string, error) {
	message, err := s.repo.GetMessageByID(ctx, messageID)
	if err != nil {
		return domain.Message{}, "", err
	}
	serverID, err := s.repo.GetChannelServerID(ctx, message.ChannelID)
	if err != nil {
		return domain.Message{}, "", err
	}
	if serverID == "" {
		return domain.Message{}, "", domain.ErrChannelNotFound
	}
	isMember, err := s.workspaceProvider.IsUserInServer(ctx, userID, serverID)
	if err != nil {
		return domain.Message{}, "", err
	}
	if !isMember {
		return domain.Message{}, "", domain.ErrNotMember
	}
	return message, serverID, nil
}

func encodeReactionCursor(cursor *domain.ReactionCursor) (string, error) {
	payload, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func decodeReactionCursor(encoded string) (*domain.ReactionCursor, error) {
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	var cursor domain.ReactionCursor
	if err := json.Unmarshal(payload, &cursor); err != nil {
		return nil, err
	}
	if cursor.ID == "" || cursor.CreatedAt.IsZero() {
		return nil, fmt.Errorf("cursor is incomplete")
	}
	return &cursor, nil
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

func (s *ChatService) CreateChannel(ctx context.Context, req ports.CreateChannelCmd) (ports.CreateChannelRes, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return ports.CreateChannelRes{}, fmt.Errorf("%w: channel name is required", domain.ErrInvalidInput)
	}
	if utf8.RuneCountInString(name) > maxChannelNameLength {
		return ports.CreateChannelRes{}, fmt.Errorf("%w: channel name must be at most %d characters", domain.ErrInvalidInput, maxChannelNameLength)
	}
	if req.Type != domain.ChannelTypeText && req.Type != domain.ChannelTypeVoice {
		return ports.CreateChannelRes{}, fmt.Errorf("%w: unsupported channel type", domain.ErrInvalidInput)
	}

	isMember, err := s.workspaceProvider.IsUserInServer(ctx, req.UserID, req.ServerID)
	if err != nil {
		return ports.CreateChannelRes{}, err
	}
	if !isMember {
		return ports.CreateChannelRes{}, domain.ErrNotMember
	}

	categoryServerID, err := s.repo.GetCategoryServerID(ctx, req.CategoryID)
	if err != nil {
		return ports.CreateChannelRes{}, err
	}
	if categoryServerID == "" {
		return ports.CreateChannelRes{}, domain.ErrCategoryNotFound
	}
	if categoryServerID != req.ServerID {
		return ports.CreateChannelRes{}, domain.ErrCategoryNotInServer
	}

	channel := domain.Channel{
		ID:         uuid.NewString(),
		CategoryID: req.CategoryID,
		Name:       name,
		Type:       req.Type,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.CreateChannel(ctx, channel); err != nil {
		return ports.CreateChannelRes{}, err
	}

	return ports.CreateChannelRes{
		Channel: channel,
	}, nil
}

func (s *ChatService) CreateUser(ctx context.Context, req ports.CreateUserCommand) (ports.CreateUserResponse, error) {
	user, created, err := provisionProfile(ctx, domain.User{
		ID:          req.AuthUserID,
		WorkspaceID: req.WorkspaceID,
		Username:    req.Username,
	}, s.repo.EnsureUser)
	return ports.CreateUserResponse{User: user, Created: created}, err
}

func (s *ChatService) InitializeWorkspace(ctx context.Context, req ports.InitializeWorkspaceCommand) (domain.User, error) {
	owner, _, err := provisionProfile(ctx, domain.User{
		ID:          req.OwnerUserID,
		WorkspaceID: req.WorkspaceID,
		Username:    req.OwnerUsername,
	}, s.repo.InitializeWorkspace)
	return owner, err
}

func provisionProfile(ctx context.Context, profile domain.User,
	persist func(context.Context, domain.User) (domain.User, bool, error),
) (domain.User, bool, error) {
	if strings.TrimSpace(profile.Username) == "" {
		return domain.User{}, false, fmt.Errorf("%w: username is required", domain.ErrInvalidInput)
	}
	if strings.TrimSpace(profile.ID) == "" {
		return domain.User{}, false, fmt.Errorf("%w: auth_user_id is required", domain.ErrInvalidInput)
	}
	if strings.TrimSpace(profile.WorkspaceID) == "" {
		return domain.User{}, false, fmt.Errorf("%w: workspace_id is required", domain.ErrInvalidInput)
	}

	username := profile.Username
	const maxSuffixAttempts = 3
	for attempt := 0; attempt <= maxSuffixAttempts; attempt++ {
		if attempt > 0 {
			profile.Username = username + "_" + uuid.NewString()[:8]
		}
		user, created, err := persist(ctx, profile)
		if errors.Is(err, domain.ErrUsernameTaken) {
			continue
		}
		return user, created, err
	}
	return domain.User{}, false, domain.ErrUsernameTaken
}

func (s *ChatService) CanUserJoinChannel(ctx context.Context, userID string, channelID string) error {
	workspaceID, err := s.repo.GetChannelServerID(ctx, channelID)
	if err != nil {
		return err
	}
	if workspaceID == "" {
		return domain.ErrChannelNotFound
	}
	return s.requireWorkspaceMembership(ctx, userID, workspaceID)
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
	user, err := s.repo.GetChatUserByID(ctx, serverID, t.IssuedBy)
	if err != nil {
		return ports.AuthUser{}, err
	}
	return ports.AuthUser{ID: t.IssuedBy, Username: user.Username}, nil
}

func (s *ChatService) AuthorizeRequest(ctx context.Context, tokenHeader string) (ports.AuthPrincipal, error) {
	return s.authProvider.VerifyToken(ctx, ports.VerifyTokenCmd{TokenHeader: tokenHeader})
}
