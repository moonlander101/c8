package ports

type AuthRepository interface {
	ByID(userId string) User
	Create(User) User
}
