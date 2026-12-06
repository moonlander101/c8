package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type SubscribeRequest struct {
	ServerID  string `json:"server_id"`
	ChannelID string `json:"channel_id"`
}

type TypingRequest struct {
	ServerID  string `json:"server_id"`
	ChannelID string `json:"channel_id"`
	Typing    bool   `json:"typing"`
}

func (r *TypingRequest) Validate() error {
	if r.ServerID == "" {
		return fmt.Errorf("%w : server_id is required", ErrInvalidEventJSON)
	}
	if r.ChannelID == "" {
		return fmt.Errorf("%w : channel_id is required", ErrInvalidEventJSON)
	}
	return nil
}

type TypingResponse struct {
	ServerID  string `json:"server_id"`
	ChannelID string `json:"channel_id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Typing    bool   `json:"typing"`
}

type ReactionRequest struct {
	MessageID  string `json:"message_id"`
	ChannelID  string `json:"channel_id"`
	ReactionID string `json:"reaction_id"`
	Operation  string `json:"operation"`
}

func (r *ReactionRequest) Validate() error {
	if r.MessageID == "" || r.ChannelID == "" || r.ReactionID == "" {
		return fmt.Errorf("%w : message_id, channel_id, and reaction_id are required", ErrInvalidEventJSON)
	}
	if !domain.AllowedReactions[r.ReactionID] {
		return fmt.Errorf("%w : unsupported reaction_id", ErrInvalidEventJSON)
	}
	if r.Operation != domain.ReactionOperationAdd && r.Operation != domain.ReactionOperationRemove {
		return fmt.Errorf("%w : operation must be one of: add, remove", ErrInvalidEventJSON)
	}
	return nil
}

func (r *ReactionRequest) ToCommand(serverID, userID string) ports.ChangeReactionCommand {
	return ports.ChangeReactionCommand{
		ServerID:   serverID,
		MessageID:  r.MessageID,
		ChannelID:  r.ChannelID,
		ReactionID: r.ReactionID,
		Operation:  r.Operation,
		AuthDetails: ports.AuthDetails{
			UserID: userID,
		},
	}
}

type ReactionChangedResponse struct {
	MessageID  string `json:"message_id"`
	ChannelID  string `json:"channel_id"`
	ReactionID string `json:"reaction_id"`
	UserID     string `json:"user_id"`
	Operation  string `json:"operation"`
	Delta      int    `json:"delta"`
}

type ReactionReplacedResponse struct {
	MessageID          string `json:"message_id"`
	ChannelID          string `json:"channel_id"`
	UserID             string `json:"user_id"`
	PreviousReactionID string `json:"previous_reaction_id"`
	CurrentReactionID  string `json:"current_reaction_id"`
}

type ReactionAckResponse struct {
	MessageID         string  `json:"message_id"`
	ReactionID        string  `json:"reaction_id"`
	CurrentReactionID *string `json:"current_reaction_id"`
	Reacted           bool    `json:"reacted"`
	Changed           bool    `json:"changed"`
}

type CreateMessageRequest struct {
	ServerID  string `json:"server_id"`
	ChannelID string `json:"channel_id"`
	TypeOf    string `json:"type_of"`
	Content   string `json:"content"`
}

func (r *CreateMessageRequest) Validate() error {
	if r.ServerID == "" {
		return fmt.Errorf("%w : server_id is required", ErrInvalidEventJSON)
	}
	if r.ChannelID == "" {
		return fmt.Errorf("%w : channel_id is required", ErrInvalidEventJSON)
	}
	if r.TypeOf == "" {
		return fmt.Errorf("%w : type_of is required", ErrInvalidEventJSON)
	}
	if r.TypeOf != domain.MessageTypeText && r.TypeOf != domain.MessageTypeImage {
		return fmt.Errorf("%w : type_of must be one of: text, image", ErrInvalidEventJSON)
	}
	if r.Content == "" {
		return fmt.Errorf("%w : content is required", ErrInvalidEventJSON)
	}
	return nil
}

func (r *CreateMessageRequest) ToCommand(userID string) ports.CreateMessageCommand {
	return ports.CreateMessageCommand{
		ServerID:  r.ServerID,
		ChannelID: r.ChannelID,
		TypeOf:    r.TypeOf,
		Content:   r.Content,
		AuthDetails: ports.AuthDetails{
			UserID: userID,
		},
	}
}

type ListCategoriesRequest struct {
	ServerID string `json:"server_id"`
}

func (r *ListCategoriesRequest) Validate() error {
	if r.ServerID == "" {
		return fmt.Errorf("%w : server_id is required", ErrInvalidEventJSON)
	}
	return nil
}

func (r *ListCategoriesRequest) ToQuery(userID string) ports.ListCategoriesQuery {
	return ports.ListCategoriesQuery{
		ServerID: r.ServerID,
		AuthDetails: ports.AuthDetails{
			UserID: userID,
		},
	}
}

type CreateMessageResponse struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	TypeOf    string    `json:"type_of"`
	Content   string    `json:"content"`
	ChannelID string    `json:"channel_id"`
	UserID    string    `json:"user_id"`
}

func (r *CreateMessageResponse) FromServiceResponse(response ports.CreateMessageResponse) {
	r.ID = response.Message.ID
	r.CreatedAt = response.Message.CreatedAt
	r.TypeOf = response.Message.TypeOf
	r.Content = response.Message.Content
	r.ChannelID = response.Message.ChannelID
	r.UserID = response.Message.UserID
}

type CategoryResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Icon      string            `json:"icon"`
	CreatedAt time.Time         `json:"created_at"`
	ServerID  string            `json:"server_id"`
	Channels  []ChannelResponse `json:"channels"`
}

func ToCategoryResponse(c domain.CategoryWithChannels) CategoryResponse {
	channels := make([]ChannelResponse, len(c.Channels))
	for i, ch := range c.Channels {
		channels[i] = ToChannelResponse(ch)
	}
	return CategoryResponse{
		ID:        c.ID,
		Name:      c.Name,
		Icon:      c.Icon,
		CreatedAt: c.CreatedAt,
		ServerID:  c.ServerID,
		Channels:  channels,
	}
}

func ToCategoryResponses(categories []domain.CategoryWithChannels) []CategoryResponse {
	res := make([]CategoryResponse, len(categories))
	for i, c := range categories {
		res[i] = ToCategoryResponse(c)
	}
	return res
}

type ChannelResponse struct {
	ID         string    `json:"id"`
	CategoryID string    `json:"category_id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	CreatedAt  time.Time `json:"created_at"`
}

func ToChannelResponse(c domain.Channel) ChannelResponse {
	return ChannelResponse{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		Type:       c.Type,
		CreatedAt:  c.CreatedAt,
	}
}

func ToChannelResponses(channels []domain.Channel) []ChannelResponse {
	res := make([]ChannelResponse, len(channels))
	for i, c := range channels {
		res[i] = ToChannelResponse(c)
	}
	return res
}

type ListMessagesRequest struct {
	ServerID   string `json:"server_id"`
	CategoryID string `json:"category_id"`
	ChannelID  string `json:"channel_id"`
	Page       int    `json:"page"`
	Count      int    `json:"count"`
}

func (r *ListMessagesRequest) Validate() error {
	if r.ServerID == "" {
		return errors.New("server_id is required")
	}
	if r.CategoryID == "" {
		return errors.New("category_id is required")
	}
	if r.Page < 1 {
		r.Page = 1
	}
	if r.Count < 1 || r.Count > 100 {
		r.Count = 50
	}
	return nil
}

func (r *ListMessagesRequest) ToCommand(userID string) ports.ListMessagesCommand {
	return ports.ListMessagesCommand{
		ServerID:   r.ServerID,
		CategoryID: r.CategoryID,
		ChannelID:  r.ChannelID,
		Page:       r.Page,
		Count:      r.Count,
		AuthDetails: ports.AuthDetails{
			UserID: userID,
		},
	}
}

type MessageResponse struct {
	ID         string         `json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	TypeOf     string         `json:"type_of"`
	Content    string         `json:"content"`
	ChannelID  string         `json:"channel_id"`
	Reactions  map[string]int `json:"reactions"`
	MyReaction *string        `json:"my_reaction"`
	User       struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		RoleID   string `json:"role_id"`
	} `json:"user"`
}

func ToMessageResponse(m domain.MessageWithUser) MessageResponse {
	reactions := m.Reactions
	if reactions == nil {
		reactions = map[string]int{}
	}
	return MessageResponse{
		ID:         m.ID,
		CreatedAt:  m.CreatedAt,
		TypeOf:     m.TypeOf,
		Content:    m.Content,
		ChannelID:  m.ChannelID,
		Reactions:  reactions,
		MyReaction: m.MyReaction,
		User: struct {
			ID       string `json:"id"`
			Username string `json:"username"`
			RoleID   string `json:"role_id"`
		}{
			ID:       m.User.ID,
			Username: m.User.Username,
			RoleID:   m.User.RoleID,
		},
	}
}

type ReactionUserResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	RoleID   string `json:"role_id"`
}

type ListReactionUsersResponse struct {
	Users      []ReactionUserResponse `json:"users"`
	TotalCount int                    `json:"total_count"`
	NextCursor string                 `json:"next_cursor,omitempty"`
}

func (r *ListReactionUsersResponse) FromServiceResponse(response ports.ListReactionUsersResponse) {
	users := make([]ReactionUserResponse, len(response.Users))
	for i, user := range response.Users {
		users[i] = ReactionUserResponse{
			ID:       user.ID,
			Username: user.Username,
			RoleID:   user.RoleID,
		}
	}
	r.Users = users
	r.TotalCount = response.TotalCount
	r.NextCursor = response.NextCursor
}

type ListMessagesResponse struct {
	Messages   []MessageResponse `json:"messages"`
	TotalCount int               `json:"total_count"`
	Page       int               `json:"page"`
}

func (r *ListMessagesResponse) FromServiceResponse(response ports.ListMessagesResponse) {
	messages := make([]MessageResponse, len(response.Messages))
	for i, m := range response.Messages {
		messages[i] = ToMessageResponse(m)
	}
	r.Messages = messages
	r.TotalCount = response.TotalCount
	r.Page = response.Page
}

type UploadMediaResponse struct {
	MediaID string `json:"media_id"`
}

type GenericResponse struct {
	Response []byte
	Code     int
}

func NewGenericResponse(msg string, code string, httpCode int) GenericResponse {
	payload, _ := json.Marshal(map[string]string{
		"code":    code,
		"message": msg,
	})

	return GenericResponse{
		Response: payload,
		Code:     httpCode,
	}
}

type CreateCategoryRequest struct {
	Name     string `json:"name"`
	Icon     string `json:"icon"`
	ServerID string `json:"server_id"`
}

func (r *CreateCategoryRequest) Validate() error {
	if r.ServerID == "" {
		return errors.New("server_id is required")
	}
	if r.Name == "" {
		return errors.New("name is required")
	}
	return nil
}

func (r *CreateCategoryRequest) ToCommand(userID string) ports.CreateCategoryCmd {
	return ports.CreateCategoryCmd{
		ServerID: r.ServerID,
		Icon:     r.Icon,
		Name:     r.Name,
		AuthDetails: ports.AuthDetails{
			UserID: userID,
		},
	}
}

type CreateCategoryResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Icon     string `json:"icon"`
	ServerID string `json:"server_id"`
}

func FromServiceResponse(res ports.CreateCategoryRes) CreateCategoryResponse {
	return CreateCategoryResponse{
		ID:       res.ID,
		Name:     res.Name,
		Icon:     res.Icon,
		ServerID: res.ServerID,
	}
}

type CreateChannelRequest struct {
	ServerID   string `json:"server_id"`
	CategoryID string `json:"category_id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
}

func (r *CreateChannelRequest) Validate() error {
	if r.ServerID == "" {
		return errors.New("server_id is required")
	}
	if r.CategoryID == "" {
		return errors.New("category_id is required")
	}
	if r.Name == "" {
		return errors.New("name is required")
	}
	if r.Type != domain.ChannelTypeText && r.Type != domain.ChannelTypeVoice {
		return errors.New("type must be one of: text, voice")
	}
	return nil
}

func (r *CreateChannelRequest) ToCommand(userID string) ports.CreateChannelCmd {
	return ports.CreateChannelCmd{
		ServerID:   r.ServerID,
		CategoryID: r.CategoryID,
		Name:       r.Name,
		Type:       r.Type,
		AuthDetails: ports.AuthDetails{
			UserID: userID,
		},
	}
}

type CreateUserRequest struct {
	WorkspaceID string `json:"workspace_id"`
	AuthUserID  string `json:"auth_user_id"`
	Username    string `json:"username"`
}

type InitializeWorkspaceRequest struct {
	OwnerUserID   string `json:"owner_user_id"`
	OwnerUsername string `json:"owner_username"`
}

type CreateUserResponse struct {
	WorkspaceID string `json:"workspace_id"`
	ID          string `json:"id"`
	Username    string `json:"username"`
	RoleID      string `json:"role_id"`
}
