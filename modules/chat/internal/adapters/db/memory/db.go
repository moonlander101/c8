package memory

import (
	"c8/modules/chat/internal/domain"
	"context"
	"errors"
	"fmt"
)

type InMemoryDB struct {
	channels []domain.ChatChannel
	messages []domain.Message
}

func (db *InMemoryDB) ListChats(ctx context.Context) ([]domain.ChatChannel, error) {
	return db.channels, nil
}

func (db *InMemoryDB) GetChannelByID(ctx context.Context, channelID string) (domain.ChatChannel, error) {
	for _, ch := range db.channels {
		if ch.ID == channelID {
			return ch, nil
		}
	}
	return domain.ChatChannel{}, errors.New("Channel not found")
}

func (db *InMemoryDB) SaveMessage(ctx context.Context, channelID string, message domain.Message) error {
	fmt.Printf("Current Messages: %v", db.messages)
	db.messages = append(db.messages, message)
	println("Message saved to channel:", channelID, "Message ID:", message.ID)
	return nil
}

func NewInMemoryDB() *InMemoryDB {
	return &InMemoryDB{
		channels: []domain.ChatChannel{
			{ID: "channel1", Name: "General"},
			{ID: "channel2", Name: "Random"},
		},
		messages: []domain.Message{},
	}
}
