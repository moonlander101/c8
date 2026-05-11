package main

import (
	"log"
	"net/http"
	"os"

	"github.com/moonlander101/c8-auth/internal/adapters"
	"github.com/moonlander101/c8-auth/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-auth/internal/adapters/tokens"
	"github.com/moonlander101/c8-auth/internal/adapters/web"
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
	mux.HandleFunc("POST /register", httpHandler.Register)
	mux.HandleFunc("POST /login", httpHandler.Login)
	mux.HandleFunc("POST /login/service", httpHandler.LoginServiceAccount)
	mux.HandleFunc("GET /verify", httpHandler.VerifyToken)
	mux.HandleFunc("POST /tickets/issue", httpHandler.IssueTicket)
	mux.HandleFunc("POST /tickets/claim", httpHandler.ClaimTicket)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")},
		AllowCredentials: true,
		AllowedHeaders:   []string{"*"},
		Debug:            os.Getenv("STAGE") != "production",
	})

	handler := c.Handler(mux)
	err = http.ListenAndServe(":8081", handler)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
