package main

import (
	"log"
	"net/http"
	"os"

	"github.com/moonlander101/c8-chat/internal/adapters"
	"github.com/moonlander101/c8-chat/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-chat/internal/adapters/mq"
	"github.com/moonlander101/c8-chat/internal/adapters/web"
	"github.com/moonlander101/c8-chat/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return
	}

	client, err := mongo.NewClient()
	if err != nil {
		log.Fatal("Error creating MongoDB client: ", err)
		return
	}

	redisClient, err := mq.NewRedisClient(os.Getenv("REDIS_ADDR"))
	if err != nil {
		log.Fatal("Error creating Redis client: ", err)
		return
	}

	repo := mongo.NewRepository(client)
	service := service.NewChatService(repo, redisClient)
	wsClient := web.NewWSClient(service, adapters.NewAuthClient(os.Getenv("AUTH_URL")), redisClient)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/", wsClient.HandleWSConnection)

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
