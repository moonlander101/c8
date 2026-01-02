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
	handler := chat.BuildHandler(chatService)

	err := http.ListenAndServe(":8080", handler)
	println("Server Stopped: ", err)
}
