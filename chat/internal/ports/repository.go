package ports

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-chat/internal/domain"
)

var (
	ErrRepository          = errors.New("repository error")
	ErrRepositoryTransient = errors.New("transient repository error")
)

type ChatRepositoryPort interface {
	GetAllCategoriesByServerID(ctx context.Context, serverID string) ([]domain.CategoryWithChannels, error)
	GetMessagesByChannelID(ctx context.Context, workspaceID, channelID, userID string, page int, count int) ([]domain.MessageWithUser, int, error)
	CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	GetMessageByID(ctx context.Context, messageID string) (domain.Message, error)
	ChangeReaction(ctx context.Context, reaction domain.MessageReaction, operation string) (domain.ReactionChange, error)
	GetReactionUsers(ctx context.Context, workspaceID, messageID, reactionID string, limit int, cursor *domain.ReactionCursor) ([]domain.ReactionUser, int, *domain.ReactionCursor, error)
	CreateCategory(ctx context.Context, category domain.Category) error
	EnsureUser(ctx context.Context, user domain.User) (profile domain.User, created bool, err error)
	InitializeWorkspace(ctx context.Context, owner domain.User) (profile domain.User, created bool, err error)
	CreateChannel(ctx context.Context, channel domain.Channel) error
	GetChatUserByID(ctx context.Context, workspaceID, userID string) (domain.User, error)
	GetCategoryServerID(ctx context.Context, categoryID string) (string, error)
	GetChannelServerID(ctx context.Context, channelID string) (string, error)
}
