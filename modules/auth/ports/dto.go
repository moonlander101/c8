package ports

type TokenClaims struct {
	UserID string
}

type User struct {
	ID       string
	Username string
	Password string
}

type LoginRequest struct {
	Username string
	Password string
}
