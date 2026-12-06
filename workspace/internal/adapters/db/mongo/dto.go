package mongo

import (
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type workspaceDTO struct {
	ID                        string               `bson:"_id"`
	Name                      string               `bson:"name"`
	OwnerID                   string               `bson:"owner_id"`
	Metadata                  workspaceMetadataDTO `bson:"metadata"`
	Access                    string               `bson:"access"`
	ProvisioningStatus        domain.Status        `bson:"provisioning_status,omitempty"`
	ProvisioningOwnerUsername string               `bson:"provisioning_owner_username,omitempty"`
	ProvisioningNextAttemptAt time.Time            `bson:"provisioning_next_attempt_at,omitempty"`
}

type workspaceMetadataDTO struct {
	Description         string   `bson:"description"`
	BannerID            string   `bson:"banner_id"`
	IconRef             string   `bson:"icon_ref"`
	IconType            string   `bson:"icon_type"`
	IconBackgroundColor string   `bson:"background_color"`
	Categories          []string `bson:"categories"`
}

func toDTO(w *domain.Workspace) *workspaceDTO {
	return &workspaceDTO{
		ID:      w.ID,
		Name:    w.Name,
		OwnerID: w.OwnerID,
		Metadata: workspaceMetadataDTO{
			Description:         w.Metadata.Description,
			BannerID:            w.Metadata.BannerID,
			IconRef:             w.Metadata.IconRef,
			IconType:            w.Metadata.IconType,
			IconBackgroundColor: w.Metadata.IconBackgroundColor,
			Categories:          w.Metadata.Categories,
		},
		Access:             w.Access,
		ProvisioningStatus: w.ProvisioningStatus,
	}
}

type memberDTO struct {
	ID          string        `bson:"_id"`
	WorkspaceID string        `bson:"workspace_id"`
	UserID      string        `bson:"user_id"`
	Role        string        `bson:"role"`
	Status      domain.Status `bson:"status,omitempty"`
}

func memberToDTO(m *domain.Member) *memberDTO {
	return &memberDTO{
		ID:          uuid.New().String(),
		WorkspaceID: m.WorkspaceID,
		UserID:      m.UserID,
		Role:        m.Role,
		Status:      m.Status,
	}
}

func (m *memberDTO) toDomain() *domain.Member {
	return &domain.Member{
		WorkspaceID: m.WorkspaceID,
		UserID:      m.UserID,
		Role:        m.Role,
		Status:      m.Status,
	}
}

type mediaFileDTO struct {
	ID          string `bson:"_id"`
	Bucket      string `bson:"bucket"`
	Path        string `bson:"path"`
	Type        string `bson:"type"`
	WorkspaceID string `bson:"workspace_id"`
}

func mediaFileToDTO(m *ports.MediaFile) *mediaFileDTO {
	return &mediaFileDTO{
		ID:          m.ID,
		Bucket:      m.Bucket,
		Path:        m.Path,
		Type:        m.Type,
		WorkspaceID: m.WorkspaceID,
	}
}

func mediaFileToDomain(dto *mediaFileDTO) *ports.MediaFile {
	return &ports.MediaFile{
		ID:          dto.ID,
		Bucket:      dto.Bucket,
		Path:        dto.Path,
		Type:        dto.Type,
		WorkspaceID: dto.WorkspaceID,
	}
}

func toDomain(dto *workspaceDTO) *domain.Workspace {
	return &domain.Workspace{
		ID:      dto.ID,
		Name:    dto.Name,
		OwnerID: dto.OwnerID,
		Metadata: domain.WorkSpaceMetadata{
			Description:         dto.Metadata.Description,
			BannerID:            dto.Metadata.BannerID,
			IconRef:             dto.Metadata.IconRef,
			IconType:            dto.Metadata.IconType,
			IconBackgroundColor: dto.Metadata.IconBackgroundColor,
			Categories:          dto.Metadata.Categories,
		},
		Access:             dto.Access,
		ProvisioningStatus: dto.ProvisioningStatus,
	}
}
