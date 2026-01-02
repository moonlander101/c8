package ports

import "c8/modules/auth/internal/domain"

type AuthRepository interface {
	ByID(userId string) domain.User
	Create(domain.User) domain.User
}
