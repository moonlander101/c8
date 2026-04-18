package web

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type CreateMessageRequest struct {
	ServerID  string `json:"server_id"`
	ChannelID string `json:"channel_id"`
	TypeOf    string `json:"type_of"`
	Content   string `json:"content"`
}

func (r *CreateMessageRequest) Validate() error {
	if r.ServerID == "" {
		return errors.New("server_id is required")
	}
	if r.ChannelID == "" {
		return errors.New("channel_id is required")
	}
	if r.TypeOf == "" {
		return errors.New("type_of is required")
	}
	if r.Content == "" {
		return errors.New("content is required")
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
		return errors.New("server_id is required")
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
	User      struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		RoleID   string `json:"role_id"`
	} `json:"user"`
}

func (r *CreateMessageResponse) FromResponse(response ports.CreateMessageResponse) {
	r.ID = response.Message.ID
	r.CreatedAt = response.Message.CreatedAt
	r.TypeOf = response.Message.TypeOf
	r.Content = response.Message.Content
	r.ChannelID = response.Message.ChannelID
	r.User.ID = response.User.ID
	r.User.Username = response.User.Username
	r.User.RoleID = response.User.RoleID
}

type CategoryResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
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
