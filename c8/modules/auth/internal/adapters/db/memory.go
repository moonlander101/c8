package db

import (
	"c8/modules/auth/ports"
)

type InMemoryDB struct {
	users []ports.User
}

func (db *InMemoryDB) GetUserByID(userId string) ports.User {
	for _, u := range db.users {
		if u.ID == userId {
			return u
		}
	}

	return ports.User{}
}

func (db *InMemoryDB) GetUserByUsername(username string) ports.User {
	for _, u := range db.users {
		if u.Username == username {
			return u
		}
	}

	return ports.User{}
}

func (db *InMemoryDB) CreateUser(user ports.User) ports.User {
	if db.users == nil {
		db.users = make([]ports.User, 0)
	}
	db.users = append(db.users, user)
	return user
}

func NewDB() ports.AuthRepository {
	return &InMemoryDB{}
}
