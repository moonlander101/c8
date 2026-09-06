package ports

import (
	"context"
	"errors"
	"net/http"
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

type AuthProvider interface {
	ClaimTicket(ctx context.Context, cmd ClaimTicketCommand) (Ticket, error)
	VerifyToken(ctx context.Context, cmd VerifyTokenCmd) (AuthUser, error)
	ExecuteWithAuth(ctx context.Context, req *http.Request) (*http.Response, error)
}

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token format")
	ErrAuthFailed           = errors.New("authentication failed")
)
