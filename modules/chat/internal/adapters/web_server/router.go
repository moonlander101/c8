package web_server

import (
	"c8/modules/chat/internal/ports"
	"encoding/json"
	"net/http"
)

type ChatRouteBuilder struct {
	chatService ports.ChatService
}

func (cr ChatRouteBuilder) Build() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", cr.ListChats)
	return mux
}

func (cr ChatRouteBuilder) ListChats(w http.ResponseWriter, r *http.Request) {
	res, err := cr.chatService.ListChats(r.Context())
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	b, err := json.Marshal(res)
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

func NewRouteBuilder(chatService ports.ChatService) ChatRouteBuilder {
	return ChatRouteBuilder{
		chatService: chatService,
	}
}
