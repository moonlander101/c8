package api

import (
	"context"
)

type ChatService interface {
	ListChats(ctx context.Context) ([]ChatChannel, error)
	SendMessage(ctx context.Context, channelID string, typeOf string, content string) error
}
