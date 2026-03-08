package web

import (
	"errors"
	"time"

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

func (r *ListCategoriesRequest) ToQuery(userID string) ports.ListCatagoriesQuery {
	return ports.ListCatagoriesQuery{
		ServerID: r.ServerID,
		AuthDetails: ports.AuthDetails{
			UserID: userID,
		},
	}
}

type ListCategoryChannelsRequest struct {
	ServerID   string `json:"server_id"`
	CatagoryID string `json:"catagory_id"`
}

func (r *ListCategoryChannelsRequest) Validate() error {
	if r.ServerID == "" {
		return errors.New("server_id is required")
	}
	if r.CatagoryID == "" {
		return errors.New("catagory_id is required")
	}
	return nil
}

func (r *ListCategoryChannelsRequest) ToQuery(userID string) ports.ListCatagoryChannelsQuery {
	return ports.ListCatagoryChannelsQuery{
		ServerID:   r.ServerID,
		CatagoryID: r.CatagoryID,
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
