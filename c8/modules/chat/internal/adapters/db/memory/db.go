package memory

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/ports"
	"context"
	"errors"
	"fmt"
	"slices"
)

type InMemoryDB struct {
	channels            []domain.ChatChannel
	messages            []domain.Message
	catagories          []domain.ChatCatagory
	channelPermissions  []domain.ChannelPermission
	catagoryPermissions []domain.CatagoryPermission
}

func (db *InMemoryDB) GetAllCatagoriesByServerID(ctx context.Context, serverID string) ([]ports.ChatCatagory, error) {
	// Translate domain to port DTOs
	portCatagories := []ports.ChatCatagory{}
	for _, cat := range db.catagories {
		if cat.ServerID != serverID {
			continue
		}
		portCatagories = append(portCatagories, ports.ChatCatagory{
			ID:        cat.ID,
			ServerID:  cat.ServerID,
			Name:      cat.Name,
			CreatedAt: cat.CreatedAt,
		})
	}
	return portCatagories, nil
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
				ID:         ch.ID,
				Name:       ch.Name,
				Type:       ch.Type,
				CreatedAt:  ch.CreatedAt,
				CatagoryID: ch.CatagoryID,
			}, nil
		}
	}
	return ports.ChatChannel{}, errors.New("Channel not found")
}

func (db *InMemoryDB) SaveMessage(ctx context.Context, channelID string, message ports.Message) error {
	// Translate port DTO to domain
	domainMsg := domain.LoadMessage(
		message.ID,
		message.UserID,
		message.Type,
		message.Content,
		message.CreatedAt,
		message.ChannelID,
	)

	fmt.Printf("Current Messages: %v", db.messages)
	db.messages = append(db.messages, *domainMsg)
	println("Message saved to channel:", channelID, "Message ID:", message.ID)
	return nil
}

func (db *InMemoryDB) GetUserChannelPermissions(ctx context.Context, userID string, channelID string) ([]domain.ChannelPermission, error) {
	if channelID != "channel1" {
		return []domain.ChannelPermission{}, nil
	}

	return []domain.ChannelPermission{
		{
			ID:         "1",
			UserID:     userID,
			ChannelID:  "channel1",
			Permission: "channel:view",
			RoleID:     "1",
		},
	}, nil
}

func (db *InMemoryDB) GetUserCatagoryPermissions(ctx context.Context, userID string, catagoryID string) ([]domain.CatagoryPermission, error) {
	return []domain.CatagoryPermission{
		{
			ID:         "1",
			UserID:     "1",
			CatagoryID: "catagory1",
			Permission: "catagory:view",
		},
	}, nil
}

func (db *InMemoryDB) GrantChannelPermission(ctx context.Context, permission domain.ChannelPermission) error {
	if slices.Contains(db.channelPermissions, permission) {
		return nil
	}
	db.channelPermissions = append(db.channelPermissions, permission)
	return nil
}

func (db *InMemoryDB) GrantCategoryPermission(ctx context.Context, permission domain.CatagoryPermission) error {
	if slices.Contains(db.catagoryPermissions, permission) {
		return nil
	}
	db.catagoryPermissions = append(db.catagoryPermissions, permission)
	return nil
}

func (db *InMemoryDB) RevokeCategoryPermission(ctx context.Context, permission domain.CatagoryPermission) error {
	for i, perm := range db.catagoryPermissions {
		if perm == permission {
			db.catagoryPermissions = append(db.catagoryPermissions[:i], db.catagoryPermissions[i+1:]...)
			return nil
		}
	}
	return nil
}

func (db *InMemoryDB) RevokeChannelPermission(ctx context.Context, permission domain.ChannelPermission) error {
	for i, perm := range db.channelPermissions {
		if perm == permission {
			db.channelPermissions = append(db.channelPermissions[:i], db.channelPermissions[i+1:]...)
			return nil
		}
	}
	return nil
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
			{ID: "1", Name: "Category One", ServerID: "1"},
			{ID: "2", Name: "Category Two", ServerID: "1"},
		},
	}
}
