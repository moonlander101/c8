package ports

import "errors"

type User struct {
	ID string
}

type VerifyTokenCmd struct {
	TokenHeader string
}

type AuthProvider interface {
	VerifyToken(cmd VerifyTokenCmd) (User, error)
}

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token format")
	ErrAuthFailed           = errors.New("authentication failed")
)
