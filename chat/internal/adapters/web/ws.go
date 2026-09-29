package web

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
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
	conn            *websocket.Conn
	connID          string
	serverID        string
	userID          string
	username        string
	serverChannels  map[string][]string
	typingLimiter   rateLimiter
	reactionLimiter rateLimiter
	mu              sync.Mutex
}

const (
	typingRatePerSecond   = 2.0
	typingRateBurst       = 4.0
	reactionRatePerSecond = 10.0
	reactionRateBurst     = 20.0
)

type rateLimiter struct {
	tokens float64
	last   time.Time
}

func (l *rateLimiter) allow(now time.Time, ratePerSecond, burst float64) bool {
	if l.last.IsZero() {
		l.tokens = burst
	} else {
		elapsed := now.Sub(l.last).Seconds()
		l.tokens += elapsed * ratePerSecond
		if l.tokens > burst {
			l.tokens = burst
		}
	}
	l.last = now

	if l.tokens >= 1 {
		l.tokens--
		return true
	}
	return false
}

type message struct {
	Event   string `json:"event"`
	Content any    `json:"content"`
}

type ChatWSClient struct {
	service    ports.ChatServicePort
	subscriber ports.EventSubscriber
	publisher  ports.EventPublisher
	conns      []*WSConnection
	mu         sync.Mutex
	logger     *slog.Logger
}

func NewWSClient(service ports.ChatServicePort, publisher ports.EventPublisher, subscriber ports.EventSubscriber, logger *slog.Logger) *ChatWSClient {
	if logger == nil {
		logger = slog.Default()
	}
	client := &ChatWSClient{
		service:    service,
		publisher:  publisher,
		subscriber: subscriber,
		logger:     logger.With(slog.String("component", "ws_client")),
	}

	if err := client.Start(context.Background()); err != nil {
		logger.Error("failed to start ws client subscriptions", slog.Any("err", err))
	}
	return client
}

func newConnectionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (c *WSConnection) writeMessage(messageType int, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.WriteMessage(messageType, data)
}

func (c *WSConnection) writeJSON(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.writeMessage(websocket.TextMessage, data)
}

func (c *WSConnection) writeEventError(code, text string) error {
	return c.writeJSON(message{
		Event: "error",
		Content: map[string]string{
			"code":    code,
			"message": text,
		},
	})
}

func (c *WSConnection) isSubscribedTo(channelID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channelIDs := range c.serverChannels {
		if slices.Contains(channelIDs, channelID) {
			return true
		}
	}

	return false
}

func (c *ChatWSClient) broadcast(ctx context.Context, msg message, filterFunc func(in []*WSConnection) []*WSConnection) error {
	matched, delivered, failed := 0, 0, 0

	c.mu.Lock()
	conns := slices.Clone(c.conns)
	c.mu.Unlock()

	if filterFunc != nil {
		conns = filterFunc(conns)
	}

	data, err := json.Marshal(msg)

	if err != nil {
		c.logger.ErrorContext(ctx, "failed to marshal broadcast payload", slog.Any("err", err))
		return err
	}

	for _, wsConn := range conns {
		matched++
		if err := wsConn.writeMessage(websocket.TextMessage, data); err != nil {
			failed++
			c.logger.ErrorContext(ctx, "ws write failed",
				slog.String("connection_id", wsConn.connID),
				slog.Any("err", err),
			)
		} else {
			delivered++
		}
	}

	c.logger.InfoContext(ctx, "websocket broadcast",
		slog.String("event", msg.Event),
		slog.Int("matched", matched),
		slog.Int("delivered", delivered),
		slog.Int("failed", failed),
	)

	return nil
}

func (c *ChatWSClient) broadcastMessage(ctx context.Context, evt ports.MessageCreatedEvent) error {
	eventCtx := logging.WithEventValue(context.Background(), evt.ID)

	responseDTO := ToMessageResponse(evt.Message)

	err := c.broadcast(eventCtx, message{
		Event:   "message",
		Content: responseDTO,
	}, func(in []*WSConnection) []*WSConnection {
		filtered := make([]*WSConnection, 0, len(in))
		for _, wsConn := range in {
			if wsConn.isSubscribedTo(evt.Message.ChannelID) {
				filtered = append(filtered, wsConn)
			}
		}
		return filtered
	})

	if err != nil {
		c.logger.ErrorContext(eventCtx, "failed to broadcast message", slog.Any("err", err))
		return err
	}

	return nil
}

func (c *ChatWSClient) broadcastTyping(ctx context.Context, evt ports.TypingEvent) error {
	eventCtx := logging.WithEventValue(context.Background(), evt.ID)

	err := c.broadcast(eventCtx, message{
		Event: "typing",
		Content: TypingResponse{
			ServerID:  evt.ServerID,
			ChannelID: evt.ChannelID,
			UserID:    evt.UserID,
			Username:  evt.Username,
			Typing:    evt.Typing,
		},
	}, func(in []*WSConnection) []*WSConnection {
		filtered := make([]*WSConnection, 0, len(in))
		for _, wsConn := range in {
			if wsConn.serverID == evt.ServerID &&
				wsConn.userID != evt.UserID &&
				wsConn.isSubscribedTo(evt.ChannelID) {
				filtered = append(filtered, wsConn)
			}
		}
		return filtered
	})

	if err != nil {
		c.logger.ErrorContext(eventCtx, "failed to broadcast typing event", slog.Any("err", err))
		return err
	}

	return nil
}

func (c *ChatWSClient) broadcastReactionChanged(ctx context.Context, evt ports.ReactionChangedEvent) error {
	eventCtx := logging.WithEventValue(context.Background(), evt.ID)
	err := c.broadcast(eventCtx, message{
		Event: "reaction_changed",
		Content: ReactionChangedResponse{
			MessageID:  evt.MessageID,
			ChannelID:  evt.ChannelID,
			ReactionID: evt.ReactionID,
			UserID:     evt.UserID,
			Operation:  evt.Operation,
			Delta:      evt.Delta,
		},
	}, func(in []*WSConnection) []*WSConnection {
		filtered := make([]*WSConnection, 0, len(in))
		for _, wsConn := range in {
			if wsConn.isSubscribedTo(evt.ChannelID) {
				filtered = append(filtered, wsConn)
			}
		}
		return filtered
	})
	if err != nil {
		c.logger.ErrorContext(eventCtx, "failed to broadcast reaction event", slog.Any("err", err))
		return err
	}
	return nil
}

func (c *ChatWSClient) broadcastReactionReplaced(ctx context.Context, evt ports.ReactionReplacedEvent) error {
	eventCtx := logging.WithEventValue(context.Background(), evt.ID)
	err := c.broadcast(eventCtx, message{
		Event: "reaction_replaced",
		Content: ReactionReplacedResponse{
			MessageID:          evt.MessageID,
			ChannelID:          evt.ChannelID,
			UserID:             evt.UserID,
			PreviousReactionID: evt.PreviousReactionID,
			CurrentReactionID:  evt.CurrentReactionID,
		},
	}, func(in []*WSConnection) []*WSConnection {
		filtered := make([]*WSConnection, 0, len(in))
		for _, wsConn := range in {
			if wsConn.isSubscribedTo(evt.ChannelID) {
				filtered = append(filtered, wsConn)
			}
		}
		return filtered
	})
	if err != nil {
		c.logger.ErrorContext(eventCtx, "failed to broadcast reaction replacement event", slog.Any("err", err))
		return err
	}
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
	if err := c.subscriber.SubscribeMessagePosted(c.broadcastMessage); err != nil {
		return err
	}
	if err := c.subscriber.SubscribeTyping(c.broadcastTyping); err != nil {
		return err
	}
	if err := c.subscriber.SubscribeReactionChanged(c.broadcastReactionChanged); err != nil {
		return err
	}
	return c.subscriber.SubscribeReactionReplaced(c.broadcastReactionReplaced)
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
		serverID:       serverId,
		userID:         principal.ID,
		username:       principal.Username,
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
				websocket.CloseAbnormalClosure,
			) {
				c.logger.WarnContext(connCtx, "ws read failed", slog.Any("err", err))
			} else {
				c.logger.DebugContext(connCtx, "ws closed", slog.Any("err", err))
			}
			break
		}

		if msg.Event == "ping" {
			c.logger.DebugContext(connCtx, "ws ping received")
			if err := wsConn.writeJSON(message{
				Event:   "ping",
				Content: "pong",
			}); err != nil {
				c.logger.WarnContext(connCtx, "ws write failed (ping)", slog.Any("err", err))
				break
			}
		} else if msg.Event == "message" {
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				c.logger.ErrorContext(connCtx, "ws event content re-marshal failed", slog.Any("err", err))
				break
			}
			var req CreateMessageRequest
			err = json.Unmarshal(contentBytes, &req)
			if err != nil {
				c.logger.WarnContext(connCtx, "ws event content rejected: invalid schema", slog.Any("err", err))
				if err := wsConn.writeEventError(
					"INVALID_EVENT_CONTENT",
					"event content could not be parsed.",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					break
				}
				continue
			}

			if err := req.Validate(); err != nil {
				c.logger.WarnContext(connCtx, "ws event rejected: invalid fields",
					slog.String("server_id", req.ServerID),
					slog.String("channel_id", req.ChannelID),
					slog.Any("err", err),
				)
				if err := wsConn.writeEventError(
					"INVALID_EVENT_FIELDS",
					"event fields are invalid.",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					break
				}
				continue
			}

			sendMessageCmd := req.ToCommand(principal.ID)
			if err := c.service.CanUserJoinChannel(connCtx, wsConn.userID, req.ChannelID); err != nil {
				c.logger.WarnContext(connCtx, "ws message rejected: cannot join channel",
					slog.String("server_id", sendMessageCmd.ServerID),
					slog.String("channel_id", sendMessageCmd.ChannelID),
					slog.Any("err", err),
				)
				if err := wsConn.writeEventError(
					"MESSAGE_FAILED",
					"cannot send message in this channel",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					break
				}
				continue
			}
			subscribeChannel(&wsConn, sendMessageCmd.ServerID, sendMessageCmd.ChannelID)

			if _, err := c.service.CreateMessage(connCtx, sendMessageCmd); err != nil {
				c.logger.ErrorContext(connCtx, "create message failed",
					slog.String("server_id", sendMessageCmd.ServerID),
					slog.String("channel_id", sendMessageCmd.ChannelID),
					slog.Any("err", err),
				)
				if err := wsConn.writeEventError(
					"MESSAGE_FAILED",
					"message could not be delivered",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
				}
				break
			}

			if err := wsConn.writeJSON(message{
				Event: "message_ack",
				Content: map[string]string{
					"message": "success",
				},
			}); err != nil {
				c.logger.WarnContext(connCtx, "ws write failed (ack)", slog.Any("err", err))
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
				c.logger.WarnContext(connCtx, "ws join_channel rejected: invalid schema", slog.Any("err", err))
				if err := wsConn.writeEventError(
					"INVALID_EVENT_FIELDS",
					"event fields are invalid.",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					break
				}
				continue
			}

			if err := c.service.CanUserJoinChannel(connCtx, wsConn.userID, req.ChannelID); err != nil {
				c.logger.WarnContext(connCtx, "ws join_channel rejected",
					slog.String("server_id", req.ServerID),
					slog.String("channel_id", req.ChannelID),
					slog.Any("err", err),
				)
				if err := wsConn.writeEventError(
					"MESSAGE_FAILED",
					"cannot send message in this channel",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					break
				}
				continue
			}
			subscribeChannel(&wsConn, req.ServerID, req.ChannelID)
		} else if msg.Event == "reaction" {
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				c.logger.ErrorContext(connCtx, "ws reaction content re-marshal failed", slog.Any("err", err))
				break
			}
			var req ReactionRequest
			if err := json.Unmarshal(contentBytes, &req); err != nil {
				c.logger.WarnContext(connCtx, "ws reaction rejected: invalid schema", slog.Any("err", err))
				if err := wsConn.writeEventError("INVALID_EVENT_CONTENT", "reaction content could not be parsed"); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (reaction rejection)", slog.Any("err", err))
					break
				}
				continue
			}
			if err := req.Validate(); err != nil {
				c.logger.WarnContext(connCtx, "ws reaction rejected: invalid fields", slog.Any("err", err))
				if err := wsConn.writeEventError("INVALID_EVENT_FIELDS", "reaction fields are invalid"); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (reaction rejection)", slog.Any("err", err))
					break
				}
				continue
			}
			if !wsConn.reactionLimiter.allow(time.Now(), reactionRatePerSecond, reactionRateBurst) {
				if err := wsConn.writeEventError("REACTION_RATE_LIMITED", "too many reaction changes"); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (reaction rate limit)", slog.Any("err", err))
					break
				}
				continue
			}

			result, err := c.service.ChangeReaction(connCtx, req.ToCommand(wsConn.serverID, wsConn.userID))
			if err != nil {
				c.logger.WarnContext(connCtx, "ws reaction failed",
					slog.String("message_id", req.MessageID),
					slog.String("channel_id", req.ChannelID),
					slog.Any("err", err),
				)
				if err := wsConn.writeEventError("REACTION_FAILED", "reaction could not be changed"); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (reaction failure)", slog.Any("err", err))
					break
				}
				continue
			}

			if err := wsConn.writeJSON(message{
				Event:   "reaction_ack",
				Content: reactionAckResponse(result),
			}); err != nil {
				c.logger.WarnContext(connCtx, "ws write failed (reaction ack)", slog.Any("err", err))
				break
			}
		} else if msg.Event == "typing" {
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				c.logger.ErrorContext(connCtx, "ws event content re-marshal failed", slog.Any("err", err))
				break
			}
			var req TypingRequest
			if err := json.Unmarshal(contentBytes, &req); err != nil {
				c.logger.WarnContext(connCtx, "ws typing rejected: invalid schema", slog.Any("err", err))
				if err := wsConn.writeEventError(
					"INVALID_EVENT_CONTENT",
					"event content could not be parsed.",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					break
				}
				continue
			}

			if err := req.Validate(); err != nil {
				c.logger.WarnContext(connCtx, "ws typing rejected: invalid fields",
					slog.String("server_id", req.ServerID),
					slog.String("channel_id", req.ChannelID),
					slog.Any("err", err),
				)
				if err := wsConn.writeEventError(
					"INVALID_EVENT_FIELDS",
					"event fields are invalid.",
				); err != nil {
					c.logger.WarnContext(connCtx, "ws write failed (rejection)", slog.Any("err", err))
					break
				}
				continue
			}

			if req.ServerID != wsConn.serverID || !wsConn.isSubscribedTo(req.ChannelID) {
				c.logger.WarnContext(connCtx, "ws typing rejected: channel not joined",
					slog.String("server_id", req.ServerID),
					slog.String("channel_id", req.ChannelID),
				)
				continue
			}

			if !wsConn.typingLimiter.allow(time.Now(), typingRatePerSecond, typingRateBurst) {
				c.logger.WarnContext(connCtx, "ws typing rate limited",
					slog.String("connection_id", connID),
					slog.String("channel_id", req.ChannelID),
				)
				continue
			}

			typingEvt := ports.TypingEvent{
				Event:     ports.Event{ID: uuid.NewString()},
				ServerID:  req.ServerID,
				ChannelID: req.ChannelID,
				UserID:    wsConn.userID,
				Username:  wsConn.username,
				Typing:    req.Typing,
			}
			if err := c.publisher.PublishTyping(connCtx, typingEvt); err != nil {
				c.logger.ErrorContext(connCtx, "failed to publish typing event",
					slog.String("channel_id", req.ChannelID),
					slog.Any("err", err),
				)
			}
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

func reactionAckResponse(result ports.ChangeReactionResponse) ReactionAckResponse {
	var currentReactionID *string
	if result.CurrentReactionID != "" {
		current := result.CurrentReactionID
		currentReactionID = &current
	}
	return ReactionAckResponse{
		MessageID:         result.MessageID,
		ReactionID:        result.ReactionID,
		CurrentReactionID: currentReactionID,
		Reacted:           result.Reacted,
		Changed:           result.Changed,
	}
}
