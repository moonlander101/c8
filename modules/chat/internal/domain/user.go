package domain

type User struct {
	ID          string
	Username    string
	Avatar      string
	description string
}

func LoadUser(id, username, avatar, description string) User {
	return User{
		ID:          id,
		Username:    username,
		Avatar:      avatar,
		description: description,
	}
}

func NewUser(userID string, username string, avatar string, description string) User {
	return User{
		ID:          userID,
		Username:    username,
		Avatar:      avatar,
		description: description,
	}
}
