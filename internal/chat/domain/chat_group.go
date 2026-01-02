package domain

import "time"

type ChatGroup struct {
	ID           string
	Name         string
	CreatedAt    time.Time
	ChatChannels []ChatChannel
}
