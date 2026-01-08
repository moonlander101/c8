package web_server

import (
	"c8/modules/chat/ports"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

type ChatRouteBuilder struct {
	chatService ports.ChatService
}

func (cr ChatRouteBuilder) Build() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /catagory", cr.ListServerCatagories)
	mux.HandleFunc("GET /channel", cr.ListCatagoryChannels)
	mux.HandleFunc("POST /message", cr.SendMessage)
	return mux
}

func (cr ChatRouteBuilder) ListServerCatagories(w http.ResponseWriter, r *http.Request) {
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ServerID := params.Get("server_id")
	if ServerID == "" {
		http.Error(w, "Missing parameters", http.StatusBadRequest)
		return
	}

	res, err := cr.chatService.ListCatagories(r.Context(), ports.ListCatagoriesCommand{
		ServerID: ServerID,
		AuthenticatedCommand: ports.AuthenticatedCommand{
			Token: normalizeAuthorizationToken(r.Header.Get("Authorization")),
		},
	})

	if err != nil {
		println(err.Error())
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

func (cr ChatRouteBuilder) ListCatagoryChannels(w http.ResponseWriter, r *http.Request) {
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	CatagoryID := params.Get("catagory_id")
	if CatagoryID == "" {
		http.Error(w, "Missing parameters", http.StatusBadRequest)
		return
	}

	res, err := cr.chatService.ListCatagoryChannels(r.Context(), ports.ListCatagoryChannelsCommand{
		CatagoryID: CatagoryID,
		AuthenticatedCommand: ports.AuthenticatedCommand{
			Token: normalizeAuthorizationToken(r.Header.Get("Authorization")),
		},
	})

	if err != nil {
		println(err.Error())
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
	var body SendMessageRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = cr.chatService.SendMessage(r.Context(), ports.SendMessageCommand{
		ChannelID: body.ChannelID,
		TypeOf:    body.TypeOf,
		Content:   body.Content,
		AuthenticatedCommand: ports.AuthenticatedCommand{
			Token: normalizeAuthorizationToken(r.Header.Get("Authorization")),
		},
	})

	if err != nil {
		println(err.Error())
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(SuccessResponse{
		Message: "Message sent successfully",
	})
	w.Write(res)
}

func NewRouteBuilder(chatService ports.ChatService) ChatRouteBuilder {
	return ChatRouteBuilder{
		chatService: chatService,
	}
}

func normalizeAuthorizationToken(authorizationHeader string) string {
	authorizationHeader = strings.TrimSpace(authorizationHeader)
	if authorizationHeader == "" {
		return ""
	}

	parts := strings.Fields(authorizationHeader)
	if len(parts) >= 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.Trim(parts[1], "\"")
	}

	return strings.Trim(authorizationHeader, "\"")
}
