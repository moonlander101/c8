package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/moonlander101/c8-workspace/internal/adapters"
	"github.com/moonlander101/c8-workspace/internal/adapters/db/mongo"
	media "github.com/moonlander101/c8-workspace/internal/adapters/media_store"
	"github.com/moonlander101/c8-workspace/internal/adapters/web"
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

	client, err := mongo.NewClient()
	if err != nil {
		log.Fatal("Error creating MongoDB client: ", err)
		return
	}

	mediaStore := media.NewS3Store(
		os.Getenv("S3_ENDPOINT"),
		os.Getenv("S3_REGION"),
		os.Getenv("S3_ACCESS_KEY"),
		os.Getenv("S3_SECRET_KEY"),
	)

	repo := mongo.NewRepository(client)
	mediaRepo := mongo.NewMediaRepository(client)

	if err := mediaStore.InitializeBucket(context.Background(), "workspace_metadata"); err != nil {
		log.Fatal("Error initializing media bucket: ", err)
		return
	}

	workspaceService := service.NewWorkspaceService(repo, mediaRepo, mediaStore)
	authClient := adapters.NewAuthClient(os.Getenv("AUTH_SERVICE_URL"))
	httpHandler := web.NewHTTPHandler(workspaceService, authClient)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /workspaces", httpHandler.CreateWorkspace)
	mux.HandleFunc("PUT /workspaces/member", httpHandler.AddMember)
	mux.HandleFunc("GET /workspaces", httpHandler.GetAllPublicWorkspaces)
	mux.HandleFunc("GET /workspaces/user", httpHandler.GetUserWorkspaces)
	mux.HandleFunc("GET /workspaces/{id}", httpHandler.GetWorkspaceByID)
	mux.HandleFunc("GET /workspaces/details/{id}", httpHandler.GetWorkspaceDetails)
	mux.HandleFunc("GET /workspaces/media/{id}", httpHandler.GetMedia)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")},
		AllowCredentials: true,
		AllowedHeaders:   []string{"*"},
		Debug:            true,
	})

	handler := c.Handler(mux)
	err = http.ListenAndServe(":8082", handler)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
