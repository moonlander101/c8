package main

import (
	"c8/modules/auth"
	"c8/modules/chat"
	"net/http"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	println("Starting server")

	// Build auth module
	authService := auth.BuildModule()

	// Build chat module
	chatModule := chat.BuildModule(authService)

	// Build HTTP handler
	mux := http.NewServeMux()
	mux.Handle("/auth/", http.StripPrefix("/auth", auth.BuildRouter(authService)))
	mux.Handle("/chat/", http.StripPrefix("/chat", chat.BuildRouter(chatModule.ChatService, chatModule.AuthService, chatModule.PermissionService)))
	mux.Handle("/ws/", http.StripPrefix("/ws", chat.BuildWSClient(chatModule.ChatService, authService)))

	err := http.ListenAndServe("127.0.0.1:8080", corsMiddleware(mux))
	println("Server Stopped: ", err)
}
