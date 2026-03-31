package mongo

import "github.com/moonlander101/c8-workspace/internal/domain"

type workspaceDTO struct {
	ID       string               `bson:"_id"`
	Name     string               `bson:"name"`
	OwnerID  string               `bson:"owner_id"`
	Metadata workspaceMetadataDTO `bson:"metadata"`
}

type workspaceMetadataDTO struct {
	Description         string `bson:"description"`
	BannerURL           string `bson:"banner_url"`
	IconURL             string `bson:"icon_url"`
	IconBackgroundColor string `bson:"background_color"`
}

func toDTO(w *domain.Workspace) *workspaceDTO {
	return &workspaceDTO{
		ID:      w.ID,
		Name:    w.Name,
		OwnerID: w.OwnerID,
		Metadata: workspaceMetadataDTO{
			Description:         w.Metadata.Description,
			BannerURL:           w.Metadata.BannerURL,
			IconURL:             w.Metadata.IconURL,
			IconBackgroundColor: w.Metadata.IconBackgroundColor,
		},
	}
}

type memberDTO struct {
	WorkspaceID string `bson:"workspace_id"`
	UserID      string `bson:"user_id"`
	Role        string `bson:"role"`
}

func memberToDTO(m *domain.Member) *memberDTO {
	return &memberDTO{
		WorkspaceID: m.WorkspaceID,
		UserID:      m.UserID,
		Role:        m.Role,
	}
}

func toDomain(dto *workspaceDTO) *domain.Workspace {
	return &domain.Workspace{
		ID:      dto.ID,
		Name:    dto.Name,
		OwnerID: dto.OwnerID,
		Metadata: domain.WorkSpaceMetadata{
			Description:         dto.Metadata.Description,
			BannerURL:           dto.Metadata.BannerURL,
			IconURL:             dto.Metadata.IconURL,
			IconBackgroundColor: dto.Metadata.IconBackgroundColor,
		},
	}
}
