package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/moonlander101/c8-common/media"
	"github.com/moonlander101/c8-workspace/internal/adapters"
	"github.com/moonlander101/c8-workspace/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-workspace/internal/adapters/web"
	"github.com/moonlander101/c8-workspace/internal/logging"
	"github.com/moonlander101/c8-workspace/internal/service"
	"github.com/rs/cors"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return
	}

	initTimeout := 30 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), initTimeout)
	client, err := mongo.NewClient(ctx, os.Getenv("MONGODB_URI"))
	cancel()
	if err != nil {
		log.Fatal("Error creating MongoDB client: ", err)
	}

	mediaStore := media.NewS3Store(
		os.Getenv("S3_ENDPOINT"),
		os.Getenv("S3_REGION"),
		os.Getenv("S3_ACCESS_KEY"),
		os.Getenv("S3_SECRET_KEY"),
	)

	ctx, cancel = context.WithTimeout(context.Background(), initTimeout)
	repo, err := mongo.NewRepository(ctx, client)
	cancel()
	if err != nil {
		log.Fatal("Error initializing workspace indexes: ", err)
	}
	mediaRepo := mongo.NewMediaRepository(client)

	ctx, cancel = context.WithTimeout(context.Background(), initTimeout)
	err = mediaStore.InitializeBucket(ctx, "workspace-metadata")
	cancel()
	if err != nil {
		log.Fatal("Error initializing media bucket: ", err)
	}
	logger := logging.NewLogger(os.Getenv("STAGE"))

	authClient := adapters.NewAuthClient(
		os.Getenv("AUTH_SERVICE_URL"),
		os.Getenv("CLIENT_ID"),
		os.Getenv("SECRET"),
	)
	chatClient := adapters.NewChatClient(os.Getenv("CHAT_SERVICE_URL"), authClient.ExecuteWithAuth)
	workspaceService := service.NewWorkspaceService(repo, mediaRepo, adapters.NewMediaStore(mediaStore), authClient, chatClient)
	httpHandler := web.NewHTTPHandler(workspaceService, authClient, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /workspaces", httpHandler.CreateWorkspace)
	// mux.HandleFunc("PUT /workspaces/member", httpHandler.AddMember)
	mux.HandleFunc("GET /workspaces", httpHandler.GetAllPublicWorkspaces)
	mux.HandleFunc("GET /workspaces/user", httpHandler.GetUserWorkspaces)
	mux.HandleFunc("GET /workspaces/{id}", httpHandler.GetWorkspaceByID)
	mux.HandleFunc("GET /workspaces/{id}/membership", httpHandler.CheckMembership)
	mux.HandleFunc("GET /workspaces/{id}/details", httpHandler.GetWorkspaceDetails)
	mux.HandleFunc("POST /workspaces/join/{id}", httpHandler.JoinWorkspace)
	mux.HandleFunc("GET /workspaces/{id}/media", httpHandler.GetMedia)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")},
		AllowCredentials: true,
		AllowedHeaders:   []string{"*"},
		Debug:            os.Getenv("STAGE") != "production",
	})

	handler := c.Handler(web.LoggingMiddleware(logger, mux))
	err = http.ListenAndServe(":8082", handler)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
