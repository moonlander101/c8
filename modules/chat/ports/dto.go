package ports

import "time"

type ChatChannel struct {
	ID        string
	Name      string
	Type      string
	CreatedAt time.Time
}

type Message struct {
	ID        string
	CreatedAt time.Time
	UserID    string
	Type      string
	Content   string
	ChannelID string
}
