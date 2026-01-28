package domain

type User struct {
	ID          string
	Username    string
	RoleID      string
	Avatar      string
	description string
}

type Role struct {
	ID                  string
	Name                string
	CatagoryPermissions []CatagoryPermission
	ChannelPermissions  []ChannelPermission
}

func LoadUser(id, username, roleID, avatar, description string) User {
	return User{
		ID:          id,
		Username:    username,
		RoleID:      roleID,
		Avatar:      avatar,
		description: description,
	}
}

func NewUser(userID, username, roleID, avatar, description string) User {
	return User{
		ID:          userID,
		Username:    username,
		RoleID:      roleID,
		Avatar:      avatar,
		description: description,
	}
}
