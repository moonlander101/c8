package ports

import (
	"context"

	"github.com/moonlander101/c8-chat/internal/domain"
)

// Event is the base struct for all events published to the message bus.
// Its ID survives serialization across the Redis hop and is the only
// correlation handle available to subscribers, since their handler runs on a
// separate goroutine with no inherited context.
type Event struct {
	ID string
}

type MessageCreatedEvent struct {
	Event
	Message domain.MessageWithUser
}

type TypingEvent struct {
	Event
	ServerID  string
	ChannelID string
	UserID    string
	Username  string
	Typing    bool
}

type ReactionChangedEvent struct {
	Event
	MessageID  string
	ChannelID  string
	ReactionID string
	UserID     string
	Operation  string
	Delta      int
}

type ReactionReplacedEvent struct {
	Event
	MessageID          string
	ChannelID          string
	UserID             string
	PreviousReactionID string
	CurrentReactionID  string
}

type EventPublisher interface {
	PublishMessagePosted(ctx context.Context, evt MessageCreatedEvent) error
	PublishTyping(ctx context.Context, evt TypingEvent) error
	PublishReactionChanged(ctx context.Context, evt ReactionChangedEvent) error
	PublishReactionReplaced(ctx context.Context, evt ReactionReplacedEvent) error
}

type EventSubscriber interface {
	SubscribeMessagePosted(handler func(context.Context, MessageCreatedEvent) error) error
	SubscribeTyping(handler func(context.Context, TypingEvent) error) error
	SubscribeReactionChanged(handler func(context.Context, ReactionChangedEvent) error) error
	SubscribeReactionReplaced(handler func(context.Context, ReactionReplacedEvent) error) error
}
