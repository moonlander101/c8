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
	User domain.User
}

type ChatServicePort interface {
	ListCategories(ctx context.Context, req ListCategoriesQuery) ([]domain.CategoryWithChannels, error)
	CreateMessage(ctx context.Context, req CreateMessageCommand) (CreateMessageResponse, error)
}
