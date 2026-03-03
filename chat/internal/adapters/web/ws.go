package web

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/moonlander101/c8-chat/internal/ports"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type message struct {
	Event   string `json:"event"`
	Content any    `json:"content"`
}

type ChatWSClient struct {
	service ports.ChatServicePort
}

func (c *ChatWSClient) HandleWSConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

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
			log.Println("Received message:", msg.Content)
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				errMsg = "invalid message format"
				break
			}
			var sendMessageCmd ports.CreateMessageCommand
			err = json.Unmarshal(contentBytes, &sendMessageCmd)
			if err != nil {
				errMsg = "invalid message format"
				break
			}
			createdMessage, err := c.service.CreateMessage(r.Context(), sendMessageCmd)
			if err != nil {
				log.Fatal("Could not create message: ", err)
				errMsg = err.Error()
				break
			}
			res, err := json.Marshal(message{
				Event:   "message",
				Content: createdMessage,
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
		if err = w.Close(); err != nil {
			errMsg = err.Error()
			break
		}
	}
	println(errMsg)
	conn.Close()
}

func NewWSClient(service ports.ChatServicePort) *ChatWSClient {
	return &ChatWSClient{service: service}
}
