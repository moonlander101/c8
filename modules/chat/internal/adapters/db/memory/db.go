package memory

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/ports"
	"context"
	"errors"
	"fmt"
)

type InMemoryDB struct {
	channels []domain.ChatChannel
	messages []domain.Message
}

func (db *InMemoryDB) ListChats(ctx context.Context) ([]ports.ChatChannel, error) {
	// Translate domain to port DTOs
	portChannels := make([]ports.ChatChannel, len(db.channels))
	for i, ch := range db.channels {
		portChannels[i] = ports.ChatChannel{
			ID:        ch.ID,
			Name:      ch.Name,
			Type:      ch.Type,
			CreatedAt: ch.CreatedAt,
		}
	}
	return portChannels, nil
}

func (db *InMemoryDB) GetChannelByID(ctx context.Context, channelID string) (ports.ChatChannel, error) {
	for _, ch := range db.channels {
		if ch.ID == channelID {
			// Translate domain to port DTO
			return ports.ChatChannel{
				ID:        ch.ID,
				Name:      ch.Name,
				Type:      ch.Type,
				CreatedAt: ch.CreatedAt,
			}, nil
		}
	}
	return ports.ChatChannel{}, errors.New("Channel not found")
}

func (db *InMemoryDB) SaveMessage(ctx context.Context, channelID string, message ports.Message) error {
	// Translate port DTO to domain
	domainMsg := domain.Message{
		ID:        message.ID,
		CreatedAt: message.CreatedAt,
		UserID:    message.UserID,
	}

	fmt.Printf("Current Messages: %v", db.messages)
	db.messages = append(db.messages, domainMsg)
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
