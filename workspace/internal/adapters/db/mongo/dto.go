package mongo

import "github.com/moonlander101/c8-workspace/internal/domain"

type workspaceDTO struct {
	ID      string `bson:"_id"`
	Name    string `bson:"name"`
	OwnerID string `bson:"owner_id"`
}

func toDTO(w *domain.Workspace) *workspaceDTO {
	return &workspaceDTO{
		ID:      w.ID,
		Name:    w.Name,
		OwnerID: w.OwnerID,
	}
}

func toDomain(dto *workspaceDTO) *domain.Workspace {
	return &domain.Workspace{
		ID:      dto.ID,
		Name:    dto.Name,
		OwnerID: dto.OwnerID,
	}
}
