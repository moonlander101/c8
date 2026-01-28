package web_server

import (
	"c8/modules/chat/ports"
	"context"
	"encoding/json"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type ConState struct {
	ports.AuthenticatedCommand
}

func (client *ChatWSClient) handler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, w.Header())
	if err != nil {
		println(err.Error())
		return
	}
	connCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn.SetCloseHandler(func(code int, text string) error {
		cancel()
		return nil
	})

	state := ConState{
		ports.AuthenticatedCommand{
			Token: normalizeAuthorizationToken(r.Header.Get("Authorization")),
		},
	}

	client.handleWSLifecycle(connCtx, conn, state)
}

type message struct {
	Event   string `json:"event"`
	Content any    `json:"content"`
}

type ChatWSClient struct {
	chatService ports.ChatService
}

func (client *ChatWSClient) handleWSLifecycle(ctx context.Context, conn *websocket.Conn, state ConState) {
	errMsg := ""
	for {
		msg := message{}
		err := conn.ReadJSON(&msg)
		if err != nil {
			errMsg = err.Error()
			break
		}

		w, err := conn.NextWriter(websocket.TextMessage)
		if err != nil {
			errMsg = err.Error()
			break
		}
		if msg.Event == "ping" {
			res, err := json.Marshal(message{
				Event:   "ping",
				Content: "pong",
			})
			if err != nil {
				errMsg = err.Error()
				break
			}
			_, err = w.Write(res)
			if err != nil {
				errMsg = err.Error()
				break
			}
		} else if msg.Event == "message" {
			content, ok := msg.Content.(SendMessageRequest)
			if !ok {
				// something supposed to happen
			}
			command := ports.SendMessageCommand{
				ChannelID:            content.ChannelID,
				Content:              content.Content,
				CatagoryID:           content.CatagoryID,
				TypeOf:               content.TypeOf,
				AuthenticatedCommand: state.AuthenticatedCommand,
			}
			serviceError := client.chatService.SendMessage(ctx, command)
			if serviceError != nil {
				res, err := json.Marshal(SuccessResponse{
					Message: serviceError.Error(),
				})
				if err != nil {
					errMsg = err.Error()
					break
				}
				_, err = w.Write(res)
				if err != nil {
					errMsg = err.Error()
					break
				}
				return
			} else {
				res, err := json.Marshal(SuccessResponse{
					Message: "Message sent successfully",
				})
				if err != nil {
					errMsg = err.Error()
					break
				}
				_, err = w.Write(res)
				if err != nil {
					errMsg = err.Error()
					break
				}
			}
		}
		if err = w.Close(); err != nil {
			errMsg = err.Error()
			break
		}
	}
	println(errMsg)
	conn.Close()
}

func BuildWSClient(chatService ports.ChatService) http.Handler {
	client := ChatWSClient{
		chatService: chatService,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", client.handler)
	return mux
}
