package web_server

import (
	"c8/modules/chat/api"
	"encoding/json"
	"net/http"
)

type ChatRouteBuilder struct {
	chatService api.ChatService
}

func (cr ChatRouteBuilder) Build() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", cr.ListChats)
	mux.HandleFunc("POST /message", cr.SendMessage)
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

func (cr ChatRouteBuilder) SendMessage(w http.ResponseWriter, r *http.Request) {
	var body api.SendMessageRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = cr.chatService.SendMessage(r.Context(), body.ChannelID, body.TypeOf, body.Content)
	if err != nil {
		println(err.Error())
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(api.SuccessResponse{
		Message: "Message sent successfully",
	})
	w.Write(res)
}

func NewRouteBuilder(chatService api.ChatService) ChatRouteBuilder {
	return ChatRouteBuilder{
		chatService: chatService,
	}
}
