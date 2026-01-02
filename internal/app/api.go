package app

import (
	"c8/internal/chat/adapters/memory"
	"c8/internal/chat/adapters/web_server"
	"c8/internal/chat/services"
	"net/http"
)

func BuildHandler() http.Handler {
	rootMux := http.NewServeMux()

	db := memory.InMemoryDB{}
	chatService := services.NewChatService(db)
	chatRouteBuilder := web_server.NewRouteBuilder(chatService)

	rootMux.Handle("/chat/", http.StripPrefix("/chat", chatRouteBuilder.Build()))
	return rootMux
}
