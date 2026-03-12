package ports

import (
	"context"

	"github.com/moonlander101/c8-chat/internal/domain"
)

type MessageCreatedEvent struct {
	domain.Message
	User domain.User
}

type EventPublisher interface {
	PublishMessagePosted(ctx context.Context, evt MessageCreatedEvent) error
}

type EventSubscriber interface {
	SubscribeMessagePosted(handler func(context.Context, MessageCreatedEvent) error) error
}
