package ports

import "errors"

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
	ID string
}

type AuthProvider interface {
	ClaimTicket(cmd ClaimTicketCommand) (Ticket, error)
	VerifyToken(cmd VerifyTokenCmd) (AuthUser, error)
}

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token format")
	ErrAuthFailed           = errors.New("authentication failed")
)
