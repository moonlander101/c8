package ports

import "github.com/moonlander101/c8-chat/internal/domain"

type ChatRepositoryPort interface {
	GetAllCatagoriesByServerID(serverID string) ([]domain.Catagory, error)
	GetAllChannelsByCatagoryID(serverID, catagoryID string) ([]domain.Channel, error)
	CreateMessage(message domain.Message) (domain.Message, error)
}
