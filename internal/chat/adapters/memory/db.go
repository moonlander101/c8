package memory

import (
	"c8/internal/chat/domain"
	"context"
)

type InMemoryDB struct{}

func (db InMemoryDB) ListChats(ctx context.Context) ([]domain.ChatChannel, error) {
	dummy := []domain.ChatChannel{
		{
			ID:   "1",
			Name: "General",
		},
		{
			ID:   "2",
			Name: "Ze Boty Chat",
		},
	}
	return dummy, nil
}
