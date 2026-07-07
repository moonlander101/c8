package ports

import (
	"context"
	"errors"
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

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token format")
	ErrAuthFailed           = errors.New("authentication failed")
)
