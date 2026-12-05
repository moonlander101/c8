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
	ID        string         `bson:"_id"`
	CreatedAt time.Time      `bson:"created_at"`
	UserID    string         `bson:"user_id"`
	TypeOf    string         `bson:"type_of"`
	Content   string         `bson:"content"`
	ChannelID string         `bson:"channel_id"`
	Reactions map[string]int `bson:"reactions,omitempty"`
}

func (m *MessageDTO) ToDomain() *domain.Message {
	reactions := m.Reactions
	if reactions == nil {
		reactions = map[string]int{}
	}

	return &domain.Message{
		ID:        m.ID,
		CreatedAt: m.CreatedAt,
		UserID:    m.UserID,
		TypeOf:    m.TypeOf,
		Content:   m.Content,
		ChannelID: m.ChannelID,
		Reactions: reactions,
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
		Reactions: m.Reactions,
	}
}

type MessageWithUserDTO struct {
	ID         string         `bson:"_id"`
	CreatedAt  time.Time      `bson:"created_at"`
	UserID     string         `bson:"user_id"`
	TypeOf     string         `bson:"type_of"`
	Content    string         `bson:"content"`
	ChannelID  string         `bson:"channel_id"`
	Reactions  map[string]int `bson:"reactions,omitempty"`
	User       UserDTO        `bson:"user"`
	MyReaction *string        `bson:"my_reaction,omitempty"`
}

func (m *MessageWithUserDTO) ToDomain() *domain.MessageWithUser {
	reactions := m.Reactions
	if reactions == nil {
		reactions = map[string]int{}
	}
	return &domain.MessageWithUser{
		Message: domain.Message{
			ID:        m.ID,
			CreatedAt: m.CreatedAt,
			UserID:    m.UserID,
			TypeOf:    m.TypeOf,
			Content:   m.Content,
			ChannelID: m.ChannelID,
			Reactions: reactions,
		},
		User:       *m.User.ToDomain(),
		MyReaction: m.MyReaction,
	}
}

type MessageReactionDTO struct {
	ID         string    `bson:"_id"`
	MessageID  string    `bson:"message_id"`
	ChannelID  string    `bson:"channel_id"`
	UserID     string    `bson:"user_id"`
	ReactionID string    `bson:"reaction_id"`
	CreatedAt  time.Time `bson:"created_at"`
}

func MessageReactionFromDomain(reaction *domain.MessageReaction) *MessageReactionDTO {
	return &MessageReactionDTO{
		ID:         reaction.ID,
		MessageID:  reaction.MessageID,
		ChannelID:  reaction.ChannelID,
		UserID:     reaction.UserID,
		ReactionID: reaction.ReactionID,
		CreatedAt:  reaction.CreatedAt,
	}
}

type ReactionUserDTO struct {
	ID         string    `bson:"_id"`
	ReactionID string    `bson:"reaction_id"`
	CreatedAt  time.Time `bson:"created_at"`
	User       UserDTO   `bson:"user"`
}

func (r *ReactionUserDTO) ToDomain() domain.ReactionUser {
	return domain.ReactionUser{
		User:      *r.User.ToDomain(),
		RecordID:  r.ID,
		ReactedAt: r.CreatedAt,
	}
}

type roleDTO struct {
	ID          string   `bson:"_id"`
	WorkspaceID string   `bson:"workspace_id"`
	Key         string   `bson:"key"`
	Name        string   `bson:"name"`
	Permissions []string `bson:"permissions"`
}

type UserDTO struct {
	ID          string `bson:"_id"`
	WorkspaceID string `bson:"workspace_id,omitempty"`
	AuthUserID  string `bson:"auth_user_id,omitempty"`
	Username    string `bson:"username"`
	RoleID      string `bson:"role_id"`
}

func (u *UserDTO) ToDomain() *domain.User {
	userID := u.AuthUserID
	if userID == "" {
		userID = u.ID
	}
	return &domain.User{
		ID:          userID,
		WorkspaceID: u.WorkspaceID,
		Username:    u.Username,
		RoleID:      u.RoleID,
	}
}

func UserFromDomain(u *domain.User) *UserDTO {
	return &UserDTO{
		WorkspaceID: u.WorkspaceID,
		AuthUserID:  u.ID,
		Username:    u.Username,
		RoleID:      u.RoleID,
	}
}
