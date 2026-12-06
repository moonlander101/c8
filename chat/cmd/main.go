package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/moonlander101/c8-chat/internal/adapters"
	"github.com/moonlander101/c8-chat/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-chat/internal/adapters/mq"
	"github.com/moonlander101/c8-chat/internal/adapters/web"
	"github.com/moonlander101/c8-chat/internal/logging"
	"github.com/moonlander101/c8-chat/internal/service"
	"github.com/moonlander101/c8-common/media"
	workspaceclient "github.com/moonlander101/c8-workspace/pkg/client"
	"github.com/rs/cors"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return
	}

	logger := logging.NewLogger(os.Getenv("STAGE"))

	client, err := mongo.NewClient(logger)
	if err != nil {
		log.Fatal("Error creating MongoDB client: ", err)
		return
	}

	redisClient, err := mq.NewRedisClient(os.Getenv("REDIS_ADDR"), logger)
	if err != nil {
		log.Fatal("Error creating Redis client: ", err)
		return
	}

	authClient := adapters.NewAuthClient(
		os.Getenv("AUTH_URL"),
		os.Getenv("CLIENT_ID"),
		os.Getenv("SECRET"),
		logger,
	)

	workspaceAPI := workspaceclient.New(os.Getenv("WORKSPACE_URL"), authClient.ExecuteWithAuth)
	workspaceClient := adapters.NewWorkspaceClient(workspaceAPI)

	mediaStore := media.NewS3Store(
		os.Getenv("S3_ENDPOINT"),
		os.Getenv("S3_REGION"),
		os.Getenv("S3_ACCESS_KEY"),
		os.Getenv("S3_SECRET_KEY"),
	)

	initTimeout := 30 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), initTimeout)
	err = mediaStore.InitializeBucket(ctx, "chat-media")
	cancel()
	if err != nil {
		log.Fatal("Error initializing media bucket: ", err)
	}

	mediaRepo := mongo.NewMediaRepository(client)

	repo := mongo.NewRepository(client)
	indexCtx, indexCancel := context.WithTimeout(context.Background(), initTimeout)
	err = repo.EnsureIndexes(indexCtx)
	indexCancel()
	if err != nil {
		log.Fatal("Error initializing chat indexes: ", err)
	}
	service := service.NewChatService(repo, mediaRepo, redisClient, authClient, workspaceClient, mediaStore, logger)

	wsClient := web.NewWSClient(service, redisClient, redisClient, logger)
	httpHandler := web.NewHTTPHandler(service, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/", wsClient.HandleWSConnection)
	mux.HandleFunc("GET /categories", httpHandler.ListCategories)
	mux.HandleFunc("POST /categories", httpHandler.CreateCategory)
	mux.HandleFunc("POST /channels", httpHandler.CreateChannel)
	mux.HandleFunc("POST /users", httpHandler.CreateUser)
	mux.HandleFunc("POST /internal/workspaces/{id}/initialize", httpHandler.InitializeWorkspace)
	mux.HandleFunc("GET /messages", httpHandler.ListMessages)
	mux.HandleFunc("GET /messages/{message_id}/reactions/{reaction_id}", httpHandler.ListReactionUsers)
	mux.HandleFunc("POST /messages", httpHandler.CreateMessage)
	mux.HandleFunc("POST /media", httpHandler.UploadMedia)
	mux.HandleFunc("GET /media/{id}", httpHandler.GetMedia)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")},
		AllowCredentials: true,
		AllowedHeaders:   []string{"*"},
		// Debug:            os.Getenv("STAGE") != "production",
	})

	handler := web.LoggingMiddleware(logger, web.RecoverMiddleware(logger, c.Handler(mux)))
	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
