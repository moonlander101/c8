package domain

import "time"

type ChatChannelSummary struct {
	ID   string
	Name string
}

type ChatChannel struct {
	ID        string
	Name      string
	Type      string
	CreatedAt time.Time
}
