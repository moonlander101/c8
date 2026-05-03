package web

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/moonlander101/c8-chat/internal/ports"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type WSConnection struct {
	conn       *websocket.Conn
	channelIds []string
}

type message struct {
	Event   string `json:"event"`
	Content any    `json:"content"`
}

type ChatWSClient struct {
	service      ports.ChatServicePort
	authProvider ports.AuthProvider
	subscriber   ports.EventSubscriber
	conns        []*WSConnection
	mu           sync.Mutex
}

func NewWSClient(service ports.ChatServicePort, authProvider ports.AuthProvider, subscriber ports.EventSubscriber) *ChatWSClient {
	client := &ChatWSClient{
		service:      service,
		authProvider: authProvider,
		subscriber:   subscriber,
	}

	client.Start(context.Background())
	return client
}

func (c *ChatWSClient) broadcastMessage(ctx context.Context, evt ports.MessageCreatedEvent) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var responseDTO CreateMessageResponse
	responseDTO.FromResponse(ports.CreateMessageResponse{
		Message: evt.Message,
		User:    evt.User,
	})

	for _, wsConn := range c.conns {
		if slices.Contains(wsConn.channelIds, evt.Message.ChannelID) {
			res, err := json.Marshal(message{
				Event:   "message",
				Content: responseDTO,
			})
			if err != nil {
				continue
			}

			w := wsConn.conn
			if err := w.WriteMessage(websocket.TextMessage, res); err != nil {
				continue
			}
		}
	}

	return nil
}

func (c *ChatWSClient) Start(ctx context.Context) error {
	return c.subscriber.SubscribeMessagePosted(c.broadcastMessage)
}

func (c *ChatWSClient) HandleWSConnection(w http.ResponseWriter, r *http.Request) {
	ticket := r.URL.Query().Get("ticket")
	serverId := r.URL.Query().Get("server_id")
	if ticket == "" {
		log.Println("ticket is required")
		writeJSON(w, "ticket is required", http.StatusBadRequest)
		return
	}
	if serverId == "" {
		log.Println("server_id is required")
		writeJSON(w, "server_id is required", http.StatusBadRequest)
		return
	}

	authDetails, err := c.authProvider.ClaimTicket(ports.ClaimTicketCommand{Ticket: ticket})
	if err != nil {
		log.Println("Error claiming ticket: ", err)
		writeJSON(w, "invalid ticket", http.StatusUnauthorized)
		return
	}

	log.Println("Auth details:", authDetails)

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	wsConn := WSConnection{
		conn:       conn,
		channelIds: []string{},
	}

	c.mu.Lock()
	c.conns = append(c.conns, &wsConn)
	c.mu.Unlock()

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
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				errMsg = "invalid message format"
				break
			}
			var req CreateMessageRequest
			err = json.Unmarshal(contentBytes, &req)
			if err != nil {
				errMsg = "invalid message format"
				break
			}

			if err := req.Validate(); err != nil {
				errMsg = err.Error()
				break
			}

			sendMessageCmd := req.ToCommand(authDetails.IssuedBy)
			if !slices.Contains(wsConn.channelIds, req.ChannelID) {
				wsConn.channelIds = append(wsConn.channelIds, req.ChannelID)
			}

			_, err = c.service.CreateMessage(r.Context(), sendMessageCmd)
			if err != nil {
				log.Fatal("Could not create message: ", err)
				errMsg = err.Error()
				break
			}

			ack, err := json.Marshal(message{
				Event:   "message_ack",
				Content: "Message received",
			})
			if err != nil {
				errMsg = err.Error()
				break
			}
			_, err = w.Write(ack)
			if err != nil {
				errMsg = err.Error()
				break
			}
		} else if msg.Event == "subscribe" {
			// join channel(s)
		}
		if err = w.Close(); err != nil {
			errMsg = err.Error()
			break
		}
	}
	println(errMsg)
	conn.Close()
}
