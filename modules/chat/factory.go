package chat

import (
	"c8/modules/auth"
	"c8/modules/chat/api"
	"c8/modules/chat/internal/adapters"
	"c8/modules/chat/internal/adapters/db/memory"
	"c8/modules/chat/internal/adapters/web_server"
	"c8/modules/chat/internal/services"
	"net/http"
)

func BuildModule() api.ChatService {
	db := memory.NewInMemoryDB()
	authClient := auth.BuildModule()
	authProvider := adapters.NewAuthProvider(authClient)
	internalService := services.NewChatService(db, authProvider)
	publicService := adapters.NewPublicChatService(internalService)
	return publicService
}

func BuildHandler(publicService api.ChatService) http.Handler {
	mux := http.NewServeMux()

	chatRouteBuilder := web_server.NewRouteBuilder(publicService)

	mux.Handle("/", chatRouteBuilder.Build())
	return mux
}
