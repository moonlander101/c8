package main

import (
	"c8/modules/chat"
	"net/http"
)

func main() {
	println("Starting server")

	// Build chat module
	chatService := chat.BuildModule()

	// Build HTTP handler
	mux := http.NewServeMux()
	mux.Handle("/chat/", http.StripPrefix("/chat", chat.BuildHandler(chatService)))

	err := http.ListenAndServe(":8080", mux)
	println("Server Stopped: ", err)
}
