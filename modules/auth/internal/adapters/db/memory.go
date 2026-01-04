package db

import (
	"c8/modules/auth/ports"
)

type InMemoryDB struct {
	users map[string]ports.User
}

func (db InMemoryDB) GetUserByID(userId string) ports.User {
	for _, u := range db.users {
		if u.ID == userId {
			return u
		}
	}

	return ports.User{}
}

func (db InMemoryDB) GetUserByUsername(username string) ports.User {
	for _, u := range db.users {
		if u.Username == username {
			return u
		}
	}

	return ports.User{}
}

func (db InMemoryDB) CreateUser(user ports.User) ports.User {
	if db.users == nil {
		db.users = make(map[string]ports.User)
	}
	db.users[user.ID] = user
	return user
}

func NewDB() ports.AuthRepository {
	return InMemoryDB{}
}
