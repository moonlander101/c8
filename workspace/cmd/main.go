package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

	logger := logging.NewLogger(os.Getenv("STAGE"))
	initTimeout := 30 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), initTimeout)
	client, err := mongo.NewClient(ctx, os.Getenv("MONGODB_URI"), logger)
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
	mux.HandleFunc("PATCH /workspaces/{id}/settings", httpHandler.UpdateWorkspaceSettings)
	mux.HandleFunc("GET /workspaces/{id}/provisioning", httpHandler.GetProvisioningStatus)
	mux.HandleFunc("GET /workspaces/{id}/membership", httpHandler.CheckMembership)
	mux.HandleFunc("GET /workspaces/{id}/details", httpHandler.GetWorkspaceDetails)
	mux.HandleFunc("POST /workspaces/join/{id}", httpHandler.JoinWorkspace)
	mux.HandleFunc("GET /workspaces/{id}/media", httpHandler.GetMedia)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")},
		AllowedMethods:   []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPatch},
		AllowCredentials: true,
		AllowedHeaders:   []string{"*"},
		Debug:            os.Getenv("DEBUG_CORS") == "true",
	})

	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for runCtx.Err() == nil {
			if err := workspaceService.ProvisionNextWorkspace(runCtx); err != nil && runCtx.Err() == nil {
				logger.ErrorContext(runCtx, "workspace provisioning attempt failed", "err", err)
			}
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
			}
		}
	}()

	handler := c.Handler(web.LoggingMiddleware(logger, web.RecoverMiddleware(logger, mux)))
	server := &http.Server{Addr: ":8082", Handler: handler}
	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Server Stopped: ", err)
		}
	case <-runCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("workspace server shutdown failed", "err", err)
		}
	}
}
