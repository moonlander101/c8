package db

import (
	"c8/modules/auth/ports"
)

type InMemoryDB struct {
	users   []ports.User
	tickets []ports.Ticket
}

func (db *InMemoryDB) GetUserByID(userId string) ports.User {
	for _, u := range db.users {
		if u.ID == userId {
			return u
		}
	}

	return ports.User{}
}

func (db *InMemoryDB) GetUserByUsername(username string) ports.User {
	for _, u := range db.users {
		if u.Username == username {
			return u
		}
	}

	return ports.User{}
}

func (db *InMemoryDB) CreateUser(user ports.User) ports.User {
	db.users = append(db.users, user)
	return user
}

func (db *InMemoryDB) CreateTicket(ticket ports.Ticket) error {
	db.tickets = append(db.tickets, ticket)
	return nil
}

func (db *InMemoryDB) GetTicketByID(ID string) (ports.Ticket, error) {
	for _, t := range db.tickets {
		if t.ID == ID {
			return t, nil
		}
	}
	return ports.Ticket{}, nil
}

func (db *InMemoryDB) ClaimTicket(ID string) (ports.Ticket, error) {
	for i, t := range db.tickets {
		if t.ID == ID {
			db.tickets[i].Claimed = true
			return db.tickets[i], nil
		}
	}
	return ports.Ticket{}, nil
}

func NewDB() ports.AuthRepository {
	return &InMemoryDB{
		users:   make([]ports.User, 0),
		tickets: make([]ports.Ticket, 0),
	}
}
