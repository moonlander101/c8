package web

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/moonlander101/c8-chat/internal/logging"
	"github.com/moonlander101/c8-chat/internal/ports"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		allowedOrigin := strings.TrimRight(os.Getenv("FRONTEND_URL"), "/")
		requestOrigin := strings.TrimRight(r.Header.Get("Origin"), "/")
		return allowedOrigin != "" && requestOrigin == allowedOrigin
	},
}

type WSConnection struct {
	conn           *websocket.Conn
	connID         string
	serverChannels map[string][]string
	userId         string
	mu             sync.Mutex
}

type message struct {
	Event   string `json:"event"`
	Content any    `json:"content"`
}

type ChatWSClient struct {
	service    ports.ChatServicePort
	subscriber ports.EventSubscriber
	conns      []*WSConnection
	mu         sync.Mutex
	logger     *slog.Logger
}

func NewWSClient(service ports.ChatServicePort, subscriber ports.EventSubscriber, logger *slog.Logger) *ChatWSClient {
	if logger == nil {
		logger = slog.Default()
	}
	client := &ChatWSClient{
		service:    service,
		subscriber: subscriber,
		logger:     logger.With(slog.String("component", "ws_client")),
	}

	client.Start(context.Background())
	return client
}

func newConnectionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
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

	eventCtx := logging.WithEventValue(context.Background(), evt.ID)

	var responseDTO CreateMessageResponse
	responseDTO.FromServiceResponse(ports.CreateMessageResponse{
		Message: evt.Message,
	})

	data, err := json.Marshal(message{
		Event:   "message",
		Content: responseDTO,
	})
	if err != nil {
		c.logger.ErrorContext(eventCtx, "failed to marshal broadcast payload", slog.Any("err", err))
		return err
	}

	matched, delivered, failed := 0, 0, 0

	for _, wsConn := range c.conns {
		for _, channelIds := range wsConn.serverChannels {
			if slices.Contains(channelIds, evt.Message.ChannelID) {
				matched++
				if err := wsConn.conn.WriteMessage(websocket.TextMessage, data); err != nil {
					failed++
					c.logger.ErrorContext(eventCtx, "ws write failed",
						slog.String("connection_id", wsConn.connID),
						slog.Any("err", err),
					)
				} else {
					delivered++
				}
				break
			}
		}
	}

	c.logger.InfoContext(eventCtx, "message broadcast",
		slog.Int("matched", matched),
		slog.Int("delivered", delivered),
		slog.Int("failed", failed),
	)

	return nil
}

// subscribeChannel records the channel subscription on the connection's
// in-memory bookkeeping map. This is the only genuine adapter responsibility
// in the join flow — the policy decision (can the user join?) lives in the
// service and has already been made by the time this is called.
func subscribeChannel(conn *WSConnection, serverID, channelID string) {
	conn.mu.Lock()
	defer conn.mu.Unlock()

	channelIds, ok := conn.serverChannels[serverID]
	if !ok {
		conn.serverChannels[serverID] = []string{channelID}
		return
	}
	for _, cId := range channelIds {
		if strings.Compare(cId, channelID) == 0 {
			return
		}
	}
	conn.serverChannels[serverID] = append(conn.serverChannels[serverID], channelID)
}

func (c *ChatWSClient) Start(ctx context.Context) error {
	return c.subscriber.SubscribeMessagePosted(c.broadcastMessage)
}

func (c *ChatWSClient) HandleWSConnection(w http.ResponseWriter, r *http.Request) {
	ticket := r.URL.Query().Get("ticket")
	serverId := r.URL.Query().Get("server_id")
	if ticket == "" {
		c.logger.WarnContext(r.Context(), "ws connect rejected: missing ticket")
		writeJSON(w, "ticket is required", http.StatusBadRequest)
		return
	}
	if serverId == "" {
		c.logger.WarnContext(r.Context(), "ws connect rejected: missing server_id")
		writeJSON(w, "server_id is required", http.StatusBadRequest)
		return
	}

	principal, err := c.service.AuthorizeConnection(r.Context(), ticket, serverId)
	if err != nil {
		c.logger.WarnContext(r.Context(), "ws connect rejected",
			slog.String("server_id", serverId),
			slog.Any("err", err),
		)
		writeError(w, err)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		c.logger.ErrorContext(r.Context(), "ws upgrade failed", slog.Any("err", err))
		return
	}

	connID := newConnectionID()
	connCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	connCtx = logging.WithConnectionValue(connCtx, connID)
	if reqID, ok := logging.RequestIDFromContext(r.Context()); ok {
		connCtx = logging.WithRequestValue(connCtx, reqID)
	}

	wsConn := WSConnection{
		conn:           conn,
		connID:         connID,
		userId:         principal.ID,
		serverChannels: map[string][]string{},
	}

	c.mu.Lock()
	c.conns = append(c.conns, &wsConn)
	c.mu.Unlock()

	c.logger.InfoContext(connCtx, "ws connected",
		slog.String("user_id", principal.ID),
		slog.String("server_id", serverId),
	)
	defer c.logger.InfoContext(connCtx, "ws disconnected")

	for {
		msg := message{}
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
				websocket.CloseNoStatusReceived,
			) {
				c.logger.WarnContext(connCtx, "ws read failed", slog.Any("err", err))
			} else {
				c.logger.DebugContext(connCtx, "ws closed", slog.Any("err", err))
			}
			break
		}

		if msg.Event == "ping" {
			w, err := conn.NextWriter(websocket.TextMessage)
			if err != nil {
				c.logger.WarnContext(connCtx, "ws next writer failed", slog.Any("err", err))
				break
			}

			c.logger.DebugContext(connCtx, "ws ping received")
			err = c.WriteJSONtoSocket(message{
				Event:   "ping",
				Content: "pong",
			}, w)
			if err != nil {
				c.logger.WarnContext(connCtx, "ws write failed (ping)", slog.Any("err", err))
				w.Close()
				break
			}
		} else if msg.Event == "message" {
			w, err := conn.NextWriter(websocket.TextMessage)
			if err != nil {
				c.logger.WarnContext(connCtx, "ws next writer failed", slog.Any("err", err))
				break
			}

			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				c.logger.ErrorContext(connCtx, "ws event content re-marshal failed", slog.Any("err", err))
				w.Close()
				break
			}
			var req CreateMessageRequest
			err = json.Unmarshal(contentBytes, &req)
			if err != nil {
				c.logger.WarnContext(connCtx, "ws event content rejected: invalid schema", slog.Any("err", err))
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "INVALID_EVENT_CONTENT",
					"message": "event content could not be parsed.",
				}, w); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					w.Close()
					break
				}
				w.Close()
				continue
			}

			if err := req.Validate(); err != nil {
				c.logger.WarnContext(connCtx, "ws event rejected: invalid fields",
					slog.String("server_id", req.ServerID),
					slog.String("channel_id", req.ChannelID),
					slog.Any("err", err),
				)
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "INVALID_EVENT_FIELDS",
					"message": "event fields are invalid.",
				}, w); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					w.Close()
					break
				}
				w.Close()
				continue
			}

			sendMessageCmd := req.ToCommand(principal.ID)
			if err := c.service.CanUserJoinChannel(connCtx, wsConn.userId, req.ChannelID); err != nil {
				c.logger.WarnContext(connCtx, "ws message rejected: cannot join channel",
					slog.String("server_id", sendMessageCmd.ServerID),
					slog.String("channel_id", sendMessageCmd.ChannelID),
					slog.Any("err", err),
				)
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "MESSAGE_FAILED",
					"message": "cannot send message in this channel",
				}, w); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					w.Close()
					break
				}
				w.Close()
				continue
			}
			subscribeChannel(&wsConn, sendMessageCmd.ServerID, sendMessageCmd.ChannelID)

			if _, err := c.service.CreateMessage(connCtx, sendMessageCmd); err != nil {
				c.logger.ErrorContext(connCtx, "create message failed",
					slog.String("server_id", sendMessageCmd.ServerID),
					slog.String("channel_id", sendMessageCmd.ChannelID),
					slog.Any("err", err),
				)
				w.Close()
				break
			}

			if err := c.WriteJSONtoSocket(message{
				Event: "message_ack",
				Content: map[string]string{
					"message": "success",
				},
			}, w); err != nil {
				c.logger.WarnContext(connCtx, "ws write failed (ack)", slog.Any("err", err))
				w.Close()
				break
			}
		} else if msg.Event == "join_channel" {
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				c.logger.ErrorContext(connCtx, "ws event content re-marshal failed", slog.Any("err", err))
				break
			}
			var req SubscribeRequest
			err = json.Unmarshal(contentBytes, &req)
			if err != nil {
				w, err := conn.NextWriter(websocket.TextMessage)
				if err != nil {
					c.logger.WarnContext(connCtx, "ws next writer failed", slog.Any("err", err))
					break
				}

				c.logger.WarnContext(connCtx, "ws join_channel rejected: invalid schema", slog.Any("err", err))
				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "INVALID_EVENT_FIELDS",
					"message": "event fields are invalid.",
				}, w); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					w.Close()
					break
				}
				w.Close()
				continue
			}

			if err := c.service.CanUserJoinChannel(connCtx, wsConn.userId, req.ChannelID); err != nil {
				c.logger.WarnContext(connCtx, "ws join_channel rejected",
					slog.String("server_id", req.ServerID),
					slog.String("channel_id", req.ChannelID),
					slog.Any("err", err),
				)
				w, err := conn.NextWriter(websocket.TextMessage)
				if err != nil {
					c.logger.WarnContext(connCtx, "ws next writer failed", slog.Any("err", err))
					break
				}

				if err := c.WriteJSONtoSocket(map[string]string{
					"code":    "MESSAGE_FAILED",
					"message": "cannot send message in this channel",
				}, w); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					w.Close()
					break
				}
				w.Close()
				continue
			}
			subscribeChannel(&wsConn, req.ServerID, req.ChannelID)
		}
	}
	conn.Close()

	c.mu.Lock()
	for i, wsConn := range c.conns {
		if wsConn.connID == connID {
			c.conns = append(c.conns[:i], c.conns[i+1:]...)
			break
		}
	}
	c.mu.Unlock()
}
