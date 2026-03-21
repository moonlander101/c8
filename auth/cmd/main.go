package main

import (
	"log"
	"net/http"

	"github.com/moonlander101/c8-auth/internal/adapters"
	"github.com/moonlander101/c8-auth/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-auth/internal/adapters/tokens"
	"github.com/moonlander101/c8-auth/internal/adapters/web"
	"github.com/moonlander101/c8-auth/internal/service"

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

	repo := mongo.NewRepository(client)
	ticketRepo := mongo.NewTicketRepository(client)
	hasher := adapters.NewPasswordHasher(adapters.DefaultParams)
	authTokenProvider := tokens.NewJWTProvider("Super Secret Stuff")
	authService := service.NewAuthService(repo, authTokenProvider, hasher)
	ticketService := service.NewTicketService(ticketRepo, authTokenProvider)
	httpHandler := web.NewHTTPHandler(authService, ticketService, authTokenProvider)

	mux := http.NewServeMux()
	mux.HandleFunc("/register", httpHandler.Register)
	mux.HandleFunc("/login", httpHandler.Login)
	mux.HandleFunc("/verify", httpHandler.VerifyToken)
	mux.HandleFunc("/tickets/issue", httpHandler.IssueTicket)
	mux.HandleFunc("/tickets/claim", httpHandler.ClaimTicket)

	err = http.ListenAndServe(":8081", mux)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
