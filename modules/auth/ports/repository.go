package ports

type AuthRepository interface {
	GetUserByID(userId string) User
	GetUserByUsername(username string) User
	CreateUser(User) User
}
