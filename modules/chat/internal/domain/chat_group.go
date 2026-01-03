package domain

import (
	"time"

	"github.com/google/uuid"
)

type ChatGroup struct {
	ID        string
	Name      string
	CreatedAt time.Time
	ServerID  string
}

func LoadChatGroup(id, name, serverID string, createdAt time.Time) *ChatGroup {
	return &ChatGroup{
		ID:        id,
		Name:      name,
		CreatedAt: createdAt,
		ServerID:  serverID,
	}
}

func NewChatGroup(name string, serverID string) *ChatGroup {
	return &ChatGroup{
		ID:        uuid.NewString(),
		Name:      name,
		CreatedAt: time.Now().Local(),
		ServerID:  serverID,
	}
}
