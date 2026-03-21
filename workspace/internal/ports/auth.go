package ports

type User struct {
	ID string
}

type VerifyTokenCmd struct {
	TokenHeader string
}

type AuthProvider interface {
	VerifyToken(cmd VerifyTokenCmd) (User, error)
}
