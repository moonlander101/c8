package main

import (
	"crypto/ed25519"
	"log"
	"net/http"
	"os"

	"github.com/moonlander101/c8-auth/internal/adapters"
	"github.com/moonlander101/c8-auth/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-auth/internal/adapters/tokens"
	"github.com/moonlander101/c8-auth/internal/adapters/web"
	"github.com/moonlander101/c8-auth/internal/logging"
	"github.com/moonlander101/c8-auth/internal/service"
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

	privateKey, keyID, err := loadKeyPair()
	if err != nil {
		log.Fatal("Error loading Ed25519 key pair: ", err)
		return
	}
	publicKey := privateKey.Public().(ed25519.PublicKey)
	logger.Info("Ed25519 key pair loaded", "kid", keyID)

	repo := mongo.NewRepository(client)
	ticketRepo := mongo.NewTicketRepository(client)
	hasher := adapters.NewPasswordHasher(adapters.DefaultParams)
	authTokenProvider := tokens.NewJWTProvider(os.Getenv("SECRET_KEY"), privateKey, publicKey, keyID)
	authService := service.NewAuthService(repo, authTokenProvider, hasher, logger)
	ticketService := service.NewTicketService(ticketRepo, authTokenProvider, logger)
	httpHandler := web.NewHTTPHandler(authService, ticketService, authTokenProvider, logger)
	jwksHandler := web.NewJWKSHandler(authTokenProvider)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", httpHandler.Register)
	mux.HandleFunc("POST /login", httpHandler.Login)
	mux.HandleFunc("POST /login/service", httpHandler.LoginServiceAccount)
	mux.HandleFunc("GET /verify", httpHandler.VerifyToken)
	mux.HandleFunc("GET /users/{user_id}/username", httpHandler.GetUsername)
	mux.HandleFunc("POST /tickets/issue", httpHandler.IssueTicket)
	mux.HandleFunc("POST /tickets/claim", httpHandler.ClaimTicket)
	mux.Handle("GET /.well-known/jwks.json", jwksHandler)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")},
		AllowCredentials: true,
		AllowedHeaders:   []string{"*"},
		Debug:            false,
	})

	handler := c.Handler(web.LoggingMiddleware(logger, web.RecoverMiddleware(logger, mux)))
	err = http.ListenAndServe(":8081", handler)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
