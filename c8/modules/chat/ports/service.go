package ports

import "context"

type ChatService interface {
	ListCatagories(ctx context.Context, req ListCatagoriesCommand) ([]ChatCatagory, error)
	ListCatagoryChannels(ctx context.Context, req ListCatagoryChannelsCommand) ([]ChatChannel, error)
	SendMessage(ctx context.Context, req SendMessageCommand) error
}
