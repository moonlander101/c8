package domain

type Ticket struct {
	ID           string
	SignedTicket string
	Claims       TicketClaims
	Claimed      bool
}

type TicketClaims struct {
	ID      string
	UserID  string
	Claimed bool
}
