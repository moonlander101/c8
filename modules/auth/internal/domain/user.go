package domain

import "github.com/google/uuid"

type User struct {
	ID       string
	Username string
	Password string
}

func NewUser(username, password string) User {
	return User{
		ID:       uuid.NewString(),
		Username: username,
		Password: password,
	}
}
