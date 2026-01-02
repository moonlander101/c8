package domain

import "time"

type ChatChannel struct {
	ID        string
	Name      string
	Type      string
	CreatedAt time.Time
}
