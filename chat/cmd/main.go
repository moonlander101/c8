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
	"github.com/rs/cors"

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

	authClient := adapters.NewAuthClientWithCredentials(
		os.Getenv("AUTH_URL"),
		os.Getenv("CLIENT_ID"),
		os.Getenv("SECRET"),
	)

	workspaceClient := adapters.NewWorkspaceClient(os.Getenv("WORKSPACE_URL"), authClient)

	wsClient := web.NewWSClient(service, authClient, redisClient, workspaceClient)
	httpHandler := web.NewHTTPHandler(service, authClient)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/", wsClient.HandleWSConnection)
	mux.HandleFunc("GET /categories", httpHandler.ListCategories)
	mux.HandleFunc("GET /messages", httpHandler.ListMessages)
	mux.HandleFunc("POST /messages", httpHandler.CreateMessage)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")},
		AllowCredentials: true,
		AllowedHeaders:   []string{"*"},
		Debug:            os.Getenv("STAGE") != "production",
	})

	handler := c.Handler(mux)
	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
