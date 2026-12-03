package ports

import (
	"context"
)

type User struct {
	ID     string
	Type   string
	Scopes []string
}

const (
	UserTypeUser           = "user"
	UserTypeServiceAccount = "service_account"
)

type VerifyTokenCmd struct {
	TokenHeader string
}

type AuthProvider interface {
	VerifyToken(ctx context.Context, cmd VerifyTokenCmd) (User, error)
}

type UsernameProvider interface {
	GetUsername(ctx context.Context, userID string) (string, error)
}
