package memory

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/ports"
	"context"
	"errors"
	"fmt"
)

type InMemoryDB struct {
	channels   []domain.ChatChannel
	messages   []domain.Message
	catagories []domain.ChatCatagory
}

func (db *InMemoryDB) GetAllChannelsByCatagoryID(ctx context.Context, catagoryID string) ([]ports.ChatChannel, error) {
	// Translate domain to port DTOs
	portChannels := []ports.ChatChannel{}
	for _, ch := range db.channels {
		if ch.CatagoryID != catagoryID {
			continue
		}
		portChannels = append(portChannels, ports.ChatChannel{
			ID:         ch.ID,
			Name:       ch.Name,
			Type:       ch.Type,
			CreatedAt:  ch.CreatedAt,
			CatagoryID: ch.CatagoryID,
		})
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

func (db *InMemoryDB) GetUserChannelPermissions(ctx context.Context, userID string, channelID string) ([]domain.ChannelPermission, error) {
	return []domain.ChannelPermission{
		{
			UserID:     userID,
			ChannelID:  channelID,
			Permission: "channel:view",
		},
	}, nil
}

func (db *InMemoryDB) GetUserCatagoryPermissions(ctx context.Context, userID string, catagoryID string) ([]domain.CatagoryPermission, error) {
	return []domain.CatagoryPermission{
		{
			UserID:     "1",
			CatagoryID: "catagory1",
			Permission: "catagory:view",
		},
	}, nil
}

func NewInMemoryDB() *InMemoryDB {
	return &InMemoryDB{
		channels: []domain.ChatChannel{
			{ID: "channel1", Name: "General", Type: "text", CatagoryID: "1"},
			{ID: "channel2", Name: "Random", Type: "text", CatagoryID: "1"},
			{ID: "channel3", Name: "Announcements", Type: "text", CatagoryID: "2"},
		},
		messages: []domain.Message{},
		catagories: []domain.ChatCatagory{
			{ID: "1", Name: "Category One"},
			{ID: "2", Name: "Category Two"},
		},
	}
}
