package ports

type AuthRepository interface {
	GetUserByID(userId string) User
	GetUserByUsername(username string) User
	CreateTicket(ticket Ticket) error
	GetTicketByID(ID string) (Ticket, error)
	ClaimTicket(ID string) (Ticket, error)
	CreateUser(User) User
}
