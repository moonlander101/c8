package mongo

import (
	"time"

	"github.com/moonlander101/c8-chat/internal/domain"
)

type CategoryDTO struct {
	ID        string    `bson:"_id"`
	Name      string    `bson:"name"`
	Icon      string    `bson:"icon"`
	CreatedAt time.Time `bson:"created_at"`
	ServerID  string    `bson:"server_id"`
}

func (c *CategoryDTO) ToDomain() *domain.Category {
	return &domain.Category{
		ID:        c.ID,
		Name:      c.Name,
		CreatedAt: c.CreatedAt,
		ServerID:  c.ServerID,
		Icon:      c.Icon,
	}
}

func CategoryFromDomain(c *domain.Category) *CategoryDTO {
	return &CategoryDTO{
		ID:        c.ID,
		Name:      c.Name,
		CreatedAt: c.CreatedAt,
		ServerID:  c.ServerID,
		Icon:      c.Icon,
	}
}

type CategoryWithChannelsDTO struct {
	ID        string       `bson:"_id"`
	Name      string       `bson:"name"`
	Icon      string       `bson:"icon"`
	CreatedAt time.Time    `bson:"created_at"`
	ServerID  string       `bson:"server_id"`
	Channels  []ChannelDTO `bson:"channels"`
}

func (c *CategoryWithChannelsDTO) ToDomain() *domain.CategoryWithChannels {
	channels := make([]domain.Channel, len(c.Channels))
	for i, ch := range c.Channels {
		channels[i] = *ch.ToDomain()
	}
	return &domain.CategoryWithChannels{
		Category: domain.Category{
			ID:        c.ID,
			Name:      c.Name,
			CreatedAt: c.CreatedAt,
			ServerID:  c.ServerID,
			Icon:      c.Icon,
		},
		Channels: channels,
	}
}

type ChannelDTO struct {
	ID         string    `bson:"_id"`
	CategoryID string    `bson:"category_id"`
	Name       string    `bson:"name"`
	Type       string    `bson:"type"`
	CreatedAt  time.Time `bson:"created_at"`
}

func (c *ChannelDTO) ToDomain() *domain.Channel {
	return &domain.Channel{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		Type:       c.Type,
		CreatedAt:  c.CreatedAt,
	}
}

func ChannelFromDomain(c *domain.Channel) *ChannelDTO {
	return &ChannelDTO{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		Type:       c.Type,
		CreatedAt:  c.CreatedAt,
	}
}

type MessageDTO struct {
	ID        string    `bson:"_id"`
	CreatedAt time.Time `bson:"created_at"`
	UserID    string    `bson:"user_id"`
	TypeOf    string    `bson:"type_of"`
	Content   string    `bson:"content"`
	ChannelID string    `bson:"channel_id"`
}

func (m *MessageDTO) ToDomain() *domain.Message {
	return &domain.Message{
		ID:        m.ID,
		CreatedAt: m.CreatedAt,
		UserID:    m.UserID,
		TypeOf:    m.TypeOf,
		Content:   m.Content,
		ChannelID: m.ChannelID,
	}
}

func MessageFromDomain(m *domain.Message) *MessageDTO {
	return &MessageDTO{
		ID:        m.ID,
		CreatedAt: m.CreatedAt,
		UserID:    m.UserID,
		TypeOf:    m.TypeOf,
		Content:   m.Content,
		ChannelID: m.ChannelID,
	}
}

type MessageWithUserDTO struct {
	ID        string    `bson:"_id"`
	CreatedAt time.Time `bson:"created_at"`
	UserID    string    `bson:"user_id"`
	TypeOf    string    `bson:"type_of"`
	Content   string    `bson:"content"`
	ChannelID string    `bson:"channel_id"`
	User      UserDTO   `bson:"user"`
}

func (m *MessageWithUserDTO) ToDomain() *domain.MessageWithUser {
	return &domain.MessageWithUser{
		Message: domain.Message{
			ID:        m.ID,
			CreatedAt: m.CreatedAt,
			UserID:    m.UserID,
			TypeOf:    m.TypeOf,
			Content:   m.Content,
			ChannelID: m.ChannelID,
		},
		User: domain.User{
			ID:       m.User.ID,
			Username: m.User.Username,
			RoleID:   m.User.RoleID,
		},
	}
}

type UserDTO struct {
	ID       string `bson:"_id"`
	Username string `bson:"username"`
	RoleID   string `bson:"role_id"`
}

func (u *UserDTO) ToDomain() *domain.User {
	return &domain.User{
		ID:       u.ID,
		Username: u.Username,
		RoleID:   u.RoleID,
	}
}

func UserFromDomain(u *domain.User) *UserDTO {
	return &UserDTO{
		ID:       u.ID,
		Username: u.Username,
		RoleID:   u.RoleID,
	}
}
