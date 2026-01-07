package ports

import "context"

type ChatService interface {
	ListCatagoryChannels(ctx context.Context, req ListCatagoryChannelsCommand) ([]ChatChannel, error)
	SendMessage(ctx context.Context, req SendMessageCommand) error
}
