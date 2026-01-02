package db

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/internal/ports"
)

type InMemoryDB struct{}

func (db InMemoryDB) ByID(userId string) domain.User {
	return domain.User{
		ID:       "1",
		Username: "moonlander101",
		Password: "b187923ufd",
	}
}

func (db InMemoryDB) Create(user domain.User) domain.User {
	return domain.User{
		ID:       "1",
		Username: "moonlander101",
		Password: "b187923ufd",
	}
}

func NewDB() ports.AuthRepository {
	return InMemoryDB{}
}
