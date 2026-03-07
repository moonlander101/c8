package ports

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

type AuthProvider interface {
	ClaimTicket(cmd ClaimTicketCommand) (Ticket, error)
}
