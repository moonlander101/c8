package api

import (
	"context"
)

type ChatService interface {
	ListChats(ctx context.Context) ([]ChatChannel, error)
}
