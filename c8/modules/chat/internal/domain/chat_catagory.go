package domain

import (
	"time"

	"github.com/google/uuid"
)

type ChatCatagory struct {
	ID        string
	Name      string
	CreatedAt time.Time
	ServerID  string
}

func LoadChatCatagory(id, name, serverID string, createdAt time.Time) *ChatCatagory {
	return &ChatCatagory{
		ID:        id,
		Name:      name,
		CreatedAt: createdAt,
		ServerID:  serverID,
	}
}

func NewChatCatagory(name string, serverID string) *ChatCatagory {
	return &ChatCatagory{
		ID:        uuid.NewString(),
		Name:      name,
		CreatedAt: time.Now().Local(),
		ServerID:  serverID,
	}
}
