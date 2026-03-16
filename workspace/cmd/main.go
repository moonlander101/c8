package main

import (
	"log"
	"net/http"

	"github.com/moonlander101/c8-workspace/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-workspace/internal/adapters/web"
	"github.com/moonlander101/c8-workspace/internal/service"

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
	workspaceService := service.NewWorkspaceService(repo)
	httpHandler := web.NewHTTPHandler(workspaceService)

	mux := http.NewServeMux()
	mux.HandleFunc("/workspaces", httpHandler.HandleWorkspaces)

	err = http.ListenAndServe(":8082", mux)
	if err != nil {
		log.Fatal("Server Stopped: ", err)
	}
}
