package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	MessageTypeText  = "text"
	MessageTypeImage = "image"
)

type Message struct {
	ID        string
	CreatedAt time.Time
	UserID    string
	typeOf    string
	content   string
	channelID string
}

func LoadMessage(id, userID, typeOf, content string, createdAt time.Time, channelID string) *Message {
	return &Message{
		ID:        id,
		CreatedAt: createdAt,
		UserID:    userID,
		typeOf:    typeOf,
		content:   content,
		channelID: channelID,
	}
}

func NewMessage(userID string, typeOf string, content string, channelID string) (*Message, error) {
	if typeOf == "" || content == "" || userID == "" || channelID == "" {
		return nil, errors.New(ErrMessageMissingField)
	}

	if typeOf != MessageTypeText && typeOf != MessageTypeImage {
		return nil, errors.New(ErrMessageTypeNotSupported)
	}

	return &Message{
		ID:        uuid.NewString(),
		CreatedAt: time.Now().Local(),
		UserID:    userID,
		typeOf:    typeOf,
		content:   content,
		channelID: channelID,
	}, nil
}
