package ports

import (
	"context"

	"github.com/moonlander101/c8-chat/internal/domain"
)

type AuthDetails struct {
	UserID string
}

type ListCategoriesQuery struct {
	ServerID string
	AuthDetails
}

type CreateMessageCommand struct {
	ServerID  string
	ChannelID string
	TypeOf    string
	Content   string
	AuthDetails
}

type CreateMessageResponse struct {
	domain.Message
}

type CreateCategoryCmd struct {
	ServerID string
	Name     string
	Icon     string
	AuthDetails
}

type CreateCategoryRes struct {
	domain.Category
}

type CreateChannelCmd struct {
	ServerID   string
	CategoryID string
	Name       string
	Type       string
	AuthDetails
}

type CreateChannelRes struct {
	domain.Channel
}

type ListMessagesCommand struct {
	ServerID   string
	CategoryID string
	ChannelID  string
	Page       int
	Count      int
	AuthDetails
}

type ListMessagesResponse struct {
	Messages   []domain.MessageWithUser
	TotalCount int
	Page       int
}

type ChatServicePort interface {
	ListCategories(ctx context.Context, req ListCategoriesQuery) ([]domain.CategoryWithChannels, error)
	ListMessages(ctx context.Context, req ListMessagesCommand) (ListMessagesResponse, error)
	CreateMessage(ctx context.Context, req CreateMessageCommand) (CreateMessageResponse, error)
	CanUserJoinChannel(ctx context.Context, userID string, channelID string) error
	AuthorizeConnection(ctx context.Context, ticket, serverID string) (AuthUser, error)
	AuthorizeRequest(ctx context.Context, tokenHeader string) (AuthUser, error)
	CreateCategory(ctx context.Context, req CreateCategoryCmd) (CreateCategoryRes, error)
	CreateChannel(ctx context.Context, req CreateChannelCmd) (CreateChannelRes, error)
	UploadMedia(ctx context.Context, req UploadMediaCommand) (UploadMediaResponse, error)
	GetMediaURL(ctx context.Context, req GetMediaCommand) (string, error)
}
