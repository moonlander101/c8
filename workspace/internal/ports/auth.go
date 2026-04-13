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

type AuthClientError struct {
	Code    string
	Message string
}

func (e *AuthClientError) Error() string {
	return e.Message
}
