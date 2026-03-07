package mongo

import "github.com/moonlander101/c8-auth/internal/domain"

type AuthDTO struct {
	ID           string `bson:"_id"`
	Username     string `bson:"username"`
	PasswordHash string `bson:"password_hash"`
}

func ToDomain(dto *AuthDTO) *domain.AuthUser {
	return &domain.AuthUser{
		ID:           dto.ID,
		Username:     dto.Username,
		PasswordHash: dto.PasswordHash,
	}
}

func ToDTO(auth *domain.AuthUser) *AuthDTO {
	return &AuthDTO{
		ID:           auth.ID,
		Username:     auth.Username,
		PasswordHash: auth.PasswordHash,
	}
}
