package ports

import "time"

type ChatCatagory struct {
	ID        string
	ServerID  string
	Name      string
	CreatedAt time.Time
}

type ChatChannel struct {
	ID         string
	CatagoryID string
	Name       string
	Type       string
	CreatedAt  time.Time
}

type Message struct {
	ID        string
	CreatedAt time.Time
	UserID    string
	Type      string
	Content   string
	ChannelID string
}

type Principal struct {
	ID string
}

type AuthenticatedCommand struct {
	Principal Principal
}

type SendMessageCommand struct {
	ChannelID  string
	CatagoryID string
	TypeOf     string
	Content    string
	AuthenticatedCommand
}

type ListCatagoryChannelsCommand struct {
	CatagoryID string
	AuthenticatedCommand
}

type ListCatagoriesCommand struct {
	ServerID string
	AuthenticatedCommand
}

type GrantRevokePermissionCommand struct {
	SubjectID    string
	ObjectID     string
	PermissionID string
	AuthenticatedCommand
}

type VerifyTicketCommand struct {
	Ticket string
	AuthenticatedCommand
}
