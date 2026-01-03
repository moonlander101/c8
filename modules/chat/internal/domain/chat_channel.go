package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	ChannelTypeText  = "text"
	ChannelTypeVoice = "voice"
)

type ChatChannel struct {
	ID        string
	Name      string
	Type      string
	CreatedAt time.Time
}

func LoadChatChannel(id, name, channelType string, createdAt time.Time) *ChatChannel {
	return &ChatChannel{
		ID:        id,
		Name:      name,
		Type:      channelType,
		CreatedAt: createdAt,
	}
}

func NewChatChannel(name, channelType string) *ChatChannel {
	if channelType != ChannelTypeText && channelType != ChannelTypeVoice {
		return nil
	}
	if name == "" {
		return nil
	}
	return &ChatChannel{
		ID:        uuid.NewString(),
		Name:      name,
		Type:      channelType,
		CreatedAt: time.Now().Local(),
	}
}
