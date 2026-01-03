package db

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
)

type InMemoryDB struct{}

func (db InMemoryDB) ByID(userId string) ports.User {
	domainUser := domain.User{
		ID:       "1",
		Username: "moonlander101",
		Password: "b187923ufd",
	}

	return ports.User{
		ID:       domainUser.ID,
		Username: domainUser.Username,
		Password: domainUser.Password,
	}
}

func (db InMemoryDB) Create(user ports.User) ports.User {
	domainUser := domain.User{
		ID:       user.ID,
		Username: user.Username,
		Password: user.Password,
	}

	return ports.User{
		ID:       domainUser.ID,
		Username: domainUser.Username,
		Password: domainUser.Password,
	}
}

func NewDB() ports.AuthRepository {
	return InMemoryDB{}
}
