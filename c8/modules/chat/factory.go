package chat

import (
	authPorts "c8/modules/auth/ports"
	"c8/modules/chat/internal/adapters"
	"c8/modules/chat/internal/adapters/db/memory"
	"c8/modules/chat/internal/adapters/web_server"
	"c8/modules/chat/internal/services"
	"c8/modules/chat/ports"
	"net/http"
)

type Module struct {
	ChatService       ports.ChatService
	AuthService       ports.AuthProvider
	PermissionService ports.PermissionService
}

func BuildModule(authClient authPorts.AuthService) Module {
	db := memory.NewInMemoryDB()
	chatPermissions := services.NewPermissionService(db)
	chatService := services.NewChatService(db, chatPermissions)
	authProvider := adapters.NewAuthProvider(authClient)
	return Module{
		ChatService:       chatService,
		AuthService:       authProvider,
		PermissionService: chatPermissions,
	}
}

func BuildRouter(chatService ports.ChatService, authService ports.AuthProvider, permissionService ports.PermissionService) http.Handler {
	mux := http.NewServeMux()

	chatRouteBuilder := web_server.NewRouteBuilder(chatService, authService, permissionService)

	mux.Handle("/", chatRouteBuilder.Build())
	return mux
}

func BuildWSClient(chatService ports.ChatService, authClient authPorts.AuthService) http.Handler {
	authProvider := adapters.NewAuthProvider(authClient)
	return web_server.BuildWSClient(chatService, authProvider)
}
