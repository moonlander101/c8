package ports

import "context"

type ChatService interface {
	ListChats(ctx context.Context, req AuthenticatedCommand) ([]ChatChannel, error)
	SendMessage(ctx context.Context, req SendMessageCommand) error
}
