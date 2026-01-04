package main

import (
	"c8/modules/auth"
	"c8/modules/chat"
	"net/http"
)

func main() {
	println("Starting server")

	// Build auth module
	authService := auth.BuildModule()

	// Build chat module
	chatService := chat.BuildModule()

	// Build HTTP handler
	mux := http.NewServeMux()
	mux.Handle("/auth/", http.StripPrefix("/auth", auth.BuildRouter(authService)))
	mux.Handle("/chat/", http.StripPrefix("/chat", chat.BuildRouter(chatService)))

	err := http.ListenAndServe("127.0.0.1:8080", mux)
	println("Server Stopped: ", err)
}
