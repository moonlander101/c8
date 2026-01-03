package ports

import "context"

type ChatRepository interface {
	ListChats(ctx context.Context) ([]ChatChannel, error)
	GetChannelByID(ctx context.Context, channelID string) (ChatChannel, error)
	SaveMessage(ctx context.Context, channelID string, message Message) error
}
