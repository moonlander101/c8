package mq

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"

	"github.com/moonlander101/c8-chat/internal/ports"
	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
	logger *slog.Logger
}

func NewRedisClient(addr string, logger *slog.Logger) (*RedisClient, error) {
	if logger == nil {
		logger = slog.Default()
	}
	logger = logger.With(slog.String("component", "redis"))

	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	bc := context.Background()
	res, err := client.Ping(bc).Result()
	if err != nil {
		log.Fatalln(err)
		return nil, err
	}
	logger.Info("connected to Redis", slog.String("response", res))
	return &RedisClient{client: client, logger: logger}, nil
}

func (p *RedisClient) PublishMessagePosted(ctx context.Context, evt ports.MessageCreatedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		p.logger.ErrorContext(ctx, "failed to marshal event", slog.Any("err", err))
		return err
	}
	if _, err := p.client.Publish(ctx, "message_posted", data).Result(); err != nil {
		p.logger.ErrorContext(ctx, "failed to publish event", slog.Any("err", err))
		return err
	}
	return nil
}

func (p *RedisClient) SubscribeMessagePosted(handler func(context.Context, ports.MessageCreatedEvent) error) error {
	pubsub := p.client.Subscribe(context.Background(), "message_posted")
	if _, err := pubsub.Receive(context.Background()); err != nil {
		p.logger.Error("failed to subscribe to message_posted", slog.Any("err", err))
		return err
	}

	ch := pubsub.Channel()

	go func() {
		for msg := range ch {
			var evt ports.MessageCreatedEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				p.logger.Error("failed to unmarshal event payload", slog.Any("err", err))
				continue
			}
			if err := handler(context.Background(), evt); err != nil {
				p.logger.Error("event handler failed", slog.Any("err", err), slog.String("event_id", evt.ID))
			}
		}
	}()

	return nil
}

func (p *RedisClient) PublishTyping(ctx context.Context, evt ports.TypingEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		p.logger.ErrorContext(ctx, "failed to marshal typing event", slog.Any("err", err))
		return err
	}
	if _, err := p.client.Publish(ctx, "typing_changed", data).Result(); err != nil {
		p.logger.ErrorContext(ctx, "failed to publish typing event", slog.Any("err", err))
		return err
	}
	return nil
}

func (p *RedisClient) SubscribeTyping(handler func(context.Context, ports.TypingEvent) error) error {
	pubsub := p.client.Subscribe(context.Background(), "typing_changed")
	if _, err := pubsub.Receive(context.Background()); err != nil {
		p.logger.Error("failed to subscribe to typing_changed", slog.Any("err", err))
		return err
	}

	ch := pubsub.Channel()

	go func() {
		for msg := range ch {
			var evt ports.TypingEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				p.logger.Error("failed to unmarshal typing event", slog.Any("err", err))
				continue
			}
			if err := handler(context.Background(), evt); err != nil {
				p.logger.Error("typing event handler failed", slog.Any("err", err), slog.String("event_id", evt.ID))
			}
		}
	}()

	return nil
}

func (p *RedisClient) PublishReactionChanged(ctx context.Context, evt ports.ReactionChangedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		p.logger.ErrorContext(ctx, "failed to marshal reaction event", slog.Any("err", err))
		return err
	}
	if _, err := p.client.Publish(ctx, "reaction_changed", data).Result(); err != nil {
		p.logger.ErrorContext(ctx, "failed to publish reaction event", slog.Any("err", err))
		return err
	}
	return nil
}

func (p *RedisClient) SubscribeReactionChanged(handler func(context.Context, ports.ReactionChangedEvent) error) error {
	pubsub := p.client.Subscribe(context.Background(), "reaction_changed")
	if _, err := pubsub.Receive(context.Background()); err != nil {
		p.logger.Error("failed to subscribe to reaction_changed", slog.Any("err", err))
		return err
	}

	ch := pubsub.Channel()
	go func() {
		for msg := range ch {
			var evt ports.ReactionChangedEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				p.logger.Error("failed to unmarshal reaction event", slog.Any("err", err))
				continue
			}
			if err := handler(context.Background(), evt); err != nil {
				p.logger.Error("reaction event handler failed", slog.Any("err", err), slog.String("event_id", evt.ID))
			}
		}
	}()
	return nil
}

func (p *RedisClient) PublishReactionReplaced(ctx context.Context, evt ports.ReactionReplacedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		p.logger.ErrorContext(ctx, "failed to marshal reaction replacement event", slog.Any("err", err))
		return err
	}
	if _, err := p.client.Publish(ctx, "reaction_replaced", data).Result(); err != nil {
		p.logger.ErrorContext(ctx, "failed to publish reaction replacement event", slog.Any("err", err))
		return err
	}
	return nil
}

func (p *RedisClient) SubscribeReactionReplaced(handler func(context.Context, ports.ReactionReplacedEvent) error) error {
	pubsub := p.client.Subscribe(context.Background(), "reaction_replaced")
	if _, err := pubsub.Receive(context.Background()); err != nil {
		p.logger.Error("failed to subscribe to reaction_replaced", slog.Any("err", err))
		return err
	}

	ch := pubsub.Channel()
	go func() {
		for msg := range ch {
			var evt ports.ReactionReplacedEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				p.logger.Error("failed to unmarshal reaction replacement event", slog.Any("err", err))
				continue
			}
			if err := handler(context.Background(), evt); err != nil {
				p.logger.Error("reaction replacement event handler failed", slog.Any("err", err), slog.String("event_id", evt.ID))
			}
		}
	}()
	return nil
}
