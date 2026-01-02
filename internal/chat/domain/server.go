package domain

import "time"

type Server struct {
	ID         string
	Name       string
	CreatedAt  time.Time
	ChatGroups []ChatGroup
}
