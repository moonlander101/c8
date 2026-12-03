package ports

import (
	"context"
	"errors"
)

type Ticket struct {
	ID        string `json:"id"`
	IssuedBy  string `json:"issued_by"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
	Claimed   bool   `json:"claimed"`
}

type ClaimTicketCommand struct {
	Ticket string
}

type VerifyTokenCmd struct {
	TokenHeader string
}

type AuthUser struct {
	ID       string
	Username string
}

type AuthPrincipalType string

const (
	AuthPrincipalTypeUser           AuthPrincipalType = "user"
	AuthPrincipalTypeServiceAccount AuthPrincipalType = "service_account"
)

type AuthPrincipal struct {
	ID     string
	Type   AuthPrincipalType
	Scopes []string
}

type AuthProvider interface {
	ClaimTicket(ctx context.Context, cmd ClaimTicketCommand) (Ticket, error)
	VerifyToken(ctx context.Context, cmd VerifyTokenCmd) (AuthPrincipal, error)
}

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token format")
	ErrAuthFailed           = errors.New("authentication failed")
	ErrAuthUnavailable      = errors.New("auth service unavailable")
)
