package ports

import (
	"c8/modules/chat/internal/domain"
	"context"
)

type ChatRepository interface {
	GetAllCatagoriesByServerID(ctx context.Context, serverID string) ([]ChatCatagory, error)
	GetAllChannelsByCatagoryID(ctx context.Context, catagoryID string) ([]ChatChannel, error)
	GetChannelByID(ctx context.Context, channelID string) (ChatChannel, error)
	SaveMessage(ctx context.Context, channelID string, message Message) error
	GetUserChannelPermissions(ctx context.Context, userID string, channelID string) ([]domain.ChannelPermission, error)
	GetUserCatagoryPermissions(ctx context.Context, userID string, catagoryID string) ([]domain.CatagoryPermission, error)
}
