package ports

import (
	"context"

	"github.com/moonlander101/c8-chat/internal/domain"
)

type AuthDetails struct {
	UserID string
}

type ListCatagoriesQuery struct {
	ServerID string
	AuthDetails
}

type ListCatagoryChannelsQuery struct {
	ServerID   string
	CatagoryID string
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
	ListCatagories(ctx context.Context, req ListCatagoriesQuery) ([]domain.Catagory, error)
	ListCatagoryChannels(ctx context.Context, req ListCatagoryChannelsQuery) ([]domain.Channel, error)
	CreateMessage(ctx context.Context, req CreateMessageCommand) (CreateMessageResponse, error)
}
