package chat

import (
	"c8/modules/auth"
	"c8/modules/chat/internal/adapters"
	"c8/modules/chat/internal/adapters/db/memory"
	"c8/modules/chat/internal/adapters/web_server"
	"c8/modules/chat/internal/services"
	"c8/modules/chat/ports"
	"net/http"
)

func BuildModule() ports.ChatService {
	db := memory.NewInMemoryDB()
	authClient := auth.BuildModule()
	authProvider := adapters.NewAuthProvider(authClient)
	chatPermissions := services.NewPermissionService(db)
	chatService := services.NewChatService(db, authProvider, chatPermissions)
	return chatService
}

func BuildRouter(chatService ports.ChatService) http.Handler {
	mux := http.NewServeMux()

	chatRouteBuilder := web_server.NewRouteBuilder(chatService)

	mux.Handle("/", chatRouteBuilder.Build())
	return mux
}

func BuildWSClient(chatService ports.ChatService) http.Handler {
	return web_server.BuildWSClient(chatService)
}
