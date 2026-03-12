package mq

import (
	"context"
	"encoding/json"
	"log"

	"github.com/moonlander101/c8-chat/internal/ports"
	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(addr string) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	bc := context.Background()
	res, err := client.Ping(bc).Result()
	if err != nil {
		log.Fatalln(err)
		return nil, err
	}
	log.Println(res)
	return &RedisClient{client: client}, nil
}

func (p *RedisClient) PublishMessagePosted(ctx context.Context, evt ports.MessageCreatedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		log.Println(err)
		return err
	}
	_, err = p.client.Publish(ctx, "message_posted", data).Result()
	if err != nil {
		log.Println(err)
		return err
	}
	return nil
}

func (p *RedisClient) SubscribeMessagePosted(handler func(context.Context, ports.MessageCreatedEvent) error) error {
	pubsub := p.client.Subscribe(context.Background(), "message_posted")
	_, err := pubsub.Receive(context.Background())
	if err != nil {
		log.Println(err)
		return err
	}

	ch := pubsub.Channel()

	go func() {
		for msg := range ch {
			log.Println("Received Message")
			var evt ports.MessageCreatedEvent
			err := json.Unmarshal([]byte(msg.Payload), &evt)
			if err != nil {
				log.Println(err)
				continue
			}
			err = handler(context.Background(), evt)
			if err != nil {
				log.Println(err)
			}
		}
	}()

	return nil
}
