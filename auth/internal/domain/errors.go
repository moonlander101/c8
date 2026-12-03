package domain

import "errors"

var (
	ErrUsernameExists       = errors.New("username already exists")
	ErrUserNotFound         = errors.New("user not found")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrTicketNotFound       = errors.New("ticket not found")
	ErrTicketExpired        = errors.New("ticket expired")
	ErrTicketClaimed        = errors.New("ticket already claimed")
	ErrInvalidToken         = errors.New("invalid token")
	ErrTokenExpired         = errors.New("token expired")
	ErrInvalidClaims        = errors.New("invalid claims")
	ErrUnexpectedSigning    = errors.New("unexpected signing method")
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidInput         = errors.New("invalid input")
	ErrInternal             = errors.New("internal server error")

	ErrRepository          = errors.New("repository error")
	ErrRepositoryTransient = errors.New("transient repository error")
	ErrClientIDExists      = errors.New("client id already exists")
)
