package web

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type WSConnection struct {
	conn           *websocket.Conn
	serverChannels map[string][]string
	userId         string
	mu             sync.Mutex
}

type message struct {
	Event   string `json:"event"`
	Content any    `json:"content"`
}

type ChatWSClient struct {
	service           ports.ChatServicePort
	authProvider      ports.AuthProvider
	subscriber        ports.EventSubscriber
	workspaceProvider ports.WorkspaceProvider
	conns             []*WSConnection
	mu                sync.Mutex
}

func NewWSClient(service ports.ChatServicePort, authProvider ports.AuthProvider, subscriber ports.EventSubscriber, workspaceProvider ports.WorkspaceProvider) *ChatWSClient {
	client := &ChatWSClient{
		service:           service,
		authProvider:      authProvider,
		subscriber:        subscriber,
		workspaceProvider: workspaceProvider,
	}

	client.Start(context.Background())
	return client
}

func (c *ChatWSClient) WriteJSONtoSocket(data any, w io.WriteCloser) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = w.Write(jsonData)
	if err != nil {
		return err
	}
	return nil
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
		for _, channelIds := range wsConn.serverChannels { // could be optimized if msg event has the server data
			if slices.Contains(channelIds, evt.Message.ChannelID) {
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
	}

	return nil
}

func (c *ChatWSClient) handleJoinChannel(ctx context.Context, conn *WSConnection, req SubscribeRequest) (bool, error) {
	canJoin, err := c.service.CanUserJoinChannel(ctx, conn.userId, req.ChannelID)
	if err != nil {
		return false, err
	}
	if !canJoin {
		return false, domain.ErrUserCannotJoinChannel
	}

	conn.mu.Lock()
	defer conn.mu.Unlock()

	channelIds, ok := conn.serverChannels[req.ServerID]
	if !ok {
		conn.serverChannels[req.ServerID] = []string{req.ChannelID}
		return true, nil
	}
	for _, cId := range channelIds {
		if strings.Compare(cId, req.ChannelID) == 0 {
			return true, nil
		}
	}
	conn.serverChannels[req.ServerID] = append(conn.serverChannels[req.ServerID], req.ChannelID)

	log.Default().Println(conn)
	return true, nil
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

	authDetails, err := c.authProvider.ClaimTicket(r.Context(), ports.ClaimTicketCommand{Ticket: ticket})
	if err != nil {
		log.Println("Error claiming ticket: ", err)
		writeJSON(w, "invalid ticket", http.StatusUnauthorized)
		return
	}

	log.Println("Auth details:", authDetails)

	isMember, err := c.workspaceProvider.IsUserInServer(r.Context(), authDetails.IssuedBy, serverId)
	if err != nil {
		log.Println("Error checking workspace membership: ", err)
		writeJSON(w, "could not verify workspace membership", http.StatusForbidden)
		return
	}
	if !isMember {
		writeJSON(w, "not a member of this server", http.StatusForbidden)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	wsConn := WSConnection{
		conn:           conn,
		userId:         authDetails.IssuedBy,
		serverChannels: map[string][]string{},
	}

	c.mu.Lock()
	c.conns = append(c.conns, &wsConn)
	c.mu.Unlock()

	for {
		msg := message{}
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Println(err)
			break
		}

		w, err := conn.NextWriter(websocket.TextMessage)
		if err != nil {
			log.Println(err)
			break
		}

		if msg.Event == "ping" {
			err := c.WriteJSONtoSocket(message{
				Event:   "ping",
				Content: "pong",
			}, w)
			if err != nil {
				log.Println(err)
				w.Close()
				break
			}
		} else if msg.Event == "message" {
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				log.Println("event content is not valid json: ", err)
				w.Close()
				break
			}
			var req CreateMessageRequest
			err = json.Unmarshal(contentBytes, &req)
			if err != nil {
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "INVALID_EVENT_CONTENT",
					"message": "event content could not be parsed.",
				}, w); err != nil {
					log.Println(err)
					w.Close()
					break
				}
				w.Close()
				continue
			}

			if err := req.Validate(); err != nil {
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "INVALID_EVENT_FIELDS",
					"message": "event fields are invalid.",
				}, w); err != nil {
					log.Println(err)
					w.Close()
					break
				}
				w.Close()
				continue
			}

			sendMessageCmd := req.ToCommand(authDetails.IssuedBy)
			joined, err := c.handleJoinChannel(r.Context(), &wsConn, SubscribeRequest{
				ServerID:  sendMessageCmd.ServerID,
				ChannelID: sendMessageCmd.ChannelID,
			})
			if err != nil || !joined {
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "MESSAGE_FAILED",
					"message": "cannot send message in this channel",
				}, w); err != nil {
					log.Println(err)
					w.Close()
					break
				}
				w.Close()
				continue
			}

			if _, err := c.service.CreateMessage(r.Context(), sendMessageCmd); err != nil {
				log.Println("Could not create message: ", err)
				w.Close()
				break
			}

			if err := c.WriteJSONtoSocket(message{
				Event: "message_ack",
				Content: map[string]string{
					"message": "success",
				},
			}, w); err != nil {
				log.Println(err)
				w.Close()
				break
			}
		} else if msg.Event == "join_channel" {
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				log.Println("event content is not valid json: ", err)
				w.Close()
				break
			}
			var req SubscribeRequest
			err = json.Unmarshal(contentBytes, &req)
			if err != nil {
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "INVALID_EVENT_FIELDS",
					"message": "event fields are invalid.",
				}, w); err != nil {
					log.Println(err)
					w.Close()
					break
				}
				w.Close()
				continue
			}

			joined, err := c.handleJoinChannel(r.Context(), &wsConn, req)
			if err != nil || !joined {
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "MESSAGE_FAILED",
					"message": "cannot send message in this channel",
				}, w); err != nil {
					log.Println(err)
					w.Close()
					break
				}
				w.Close()
				continue
			}
		}
		if err = w.Close(); err != nil {
			log.Println(err)
			break
		}
	}
	conn.Close()
}
