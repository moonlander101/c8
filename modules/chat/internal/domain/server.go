package domain

import (
	"time"

	"github.com/google/uuid"
)

type Server struct {
	ID        string
	Name      string
	CreatedAt time.Time
}

func LoadServer(id, name string, createdAt time.Time) *Server {
	return &Server{
		ID:        id,
		Name:      name,
		CreatedAt: createdAt,
	}
}

func NewServer(name string) *Server {
	return &Server{
		ID:        uuid.NewString(),
		Name:      name,
		CreatedAt: time.Now().Local(),
	}
}
