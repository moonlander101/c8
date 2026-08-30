package domain

import "time"

type Category struct {
	ID        string
	Name      string
	Icon      string
	CreatedAt time.Time
	ServerID  string
}

type CategoryWithChannels struct {
	Category
	Channels []Channel
}

const (
	ChannelTypeText  = "text"
	ChannelTypeVoice = "voice"
)

type Channel struct {
	ID         string
	CategoryID string
	Name       string
	Type       string
	CreatedAt  time.Time
}

const (
	MessageTypeText  = "text"
	MessageTypeImage = "image"
)

var AllowedImageTypes = map[string]bool{
	".png":  true,
	".jpg":  true,
	".gif":  true,
	".webp": true,
}

type Message struct {
	ID        string
	CreatedAt time.Time
	UserID    string
	TypeOf    string
	Content   string
	ChannelID string
}

type MessageWithUser struct {
	Message
	User User
}

type User struct {
	ID       string
	Username string
	RoleID   string
}

type Role struct {
	ID   string
	Name string
}
