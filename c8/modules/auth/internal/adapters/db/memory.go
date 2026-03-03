package db

import (
	"c8/modules/auth/ports"
	"errors"
	"fmt"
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
	fmt.Println(db.tickets)
	return nil
}

func (db *InMemoryDB) GetTicketByID(ID string) (ports.Ticket, error) {
	fmt.Println("Getting ticket with ID:", ID, "from tickets:", db.tickets)
	for _, t := range db.tickets {
		fmt.Println("Checking ticket with ID:", t.ID)
		if t.ID == ID {
			return t, nil
		}
	}
	return ports.Ticket{}, errors.New("Ticket not found")
}

func (db *InMemoryDB) ClaimTicket(ID string) (ports.Ticket, error) {
	fmt.Println("Claiming ticket with ID:", ID)
	for i, t := range db.tickets {

		if t.ID == ID {
			db.tickets[i].Claimed = true
			return db.tickets[i], nil
		}
	}
	fmt.Println("TIcklet not found")
	return ports.Ticket{}, errors.New("Ticket not found")
}

func NewDB() ports.AuthRepository {
	return &InMemoryDB{
		users:   make([]ports.User, 0),
		tickets: make([]ports.Ticket, 0),
	}
}
