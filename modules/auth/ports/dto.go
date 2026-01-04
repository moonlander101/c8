package ports

import "c8/modules/auth/internal/domain"

type Token struct {
	domain.Token
}

type TokenClaims struct {
	domain.TokenClaims
}

type User struct {
	domain.User
}

type LoginRequest struct {
	Username string
	Password string
}

type RegisterRequest struct {
	Username string
	Password string
}

type VerifyRequest struct {
	Token string
}
