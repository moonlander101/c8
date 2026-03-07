package ports

import "github.com/moonlander101/c8-auth/internal/domain"

type AuthTokenProvider interface {
	GenerateToken(domain.AuthToken) (string, error)
	ValidateToken(token string) (domain.AuthToken, error)
}
