package web_server

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type VerifyRequest struct {
	Token string `json:"token"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}

type ClaimTicketRequest struct {
	Ticket TicketRequest `json:"ticket"`
}

type TicketRequest struct {
	ID           string `json:"id"`
	SignedTicket string `json:"signed_ticket"`
	UserID       string `json:"user_id"`
	Claimed      bool   `json:"claimed"`
}

type TicketResponse struct {
	ID           string `json:"id"`
	SignedTicket string `json:"signed_ticket"`
	UserID       string `json:"user_id"`
	Claimed      bool   `json:"claimed"`
}
