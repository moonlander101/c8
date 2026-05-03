package mongo

import "github.com/moonlander101/c8-auth/internal/domain"

type AuthDTO struct {
	ID           string `bson:"_id"`
	Username     string `bson:"username"`
	PasswordHash string `bson:"password_hash"`
}

type TicketDTO struct {
	ID        string `bson:"_id"`
	IssuedBy  string `bson:"issued_by"`
	CreatedAt int64  `bson:"created_at"`
	ExpiresAt int64  `bson:"expires_at"`
	Claimed   bool   `bson:"claimed"`
}

type ServiceAccountDTO struct {
	ID     string   `bson:"_id"`
	Secret string   `bson:"secret"`
	Name   string   `bson:"name"`
	Scopes []string `bson:"scopes"`
}

func ServiceAccountToDomain(dto *ServiceAccountDTO) *domain.ServiceAccount {
	return &domain.ServiceAccount{
		ID:     dto.ID,
		Secret: dto.Secret,
		Name:   dto.Name,
		Scopes: dto.Scopes,
	}
}

func ServiceAccountToDTO(domain *domain.ServiceAccount) *ServiceAccountDTO {
	return &ServiceAccountDTO{
		ID:     domain.ID,
		Secret: domain.Secret,
		Name:   domain.Name,
		Scopes: domain.Scopes,
	}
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

func TicketToDomain(dto *TicketDTO) *domain.Ticket {
	return &domain.Ticket{
		ID:        dto.ID,
		IssuedBy:  dto.IssuedBy,
		CreatedAt: dto.CreatedAt,
		ExpiresAt: dto.ExpiresAt,
		Claimed:   dto.Claimed,
	}
}

func TicketToDTO(ticket *domain.Ticket) *TicketDTO {
	return &TicketDTO{
		ID:        ticket.ID,
		IssuedBy:  ticket.IssuedBy,
		CreatedAt: ticket.CreatedAt,
		ExpiresAt: ticket.ExpiresAt,
		Claimed:   ticket.Claimed,
	}
}
