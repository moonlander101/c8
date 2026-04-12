package ports

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

type CreateWorkspaceCommand struct {
	Name     string
	Metadata WorkspaceMetadata
	OwnerID  string
	Access   string
}

type PaginatedQuery struct {
	Page     int64
	PageSize int64
}

func NewPaginatedQuery(page, pageSize int64) PaginatedQuery {
	if page < 0 {
		page = 0
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}
	return PaginatedQuery{
		Page:     page,
		PageSize: pageSize,
	}
}

type WorkspaceMetadata struct {
	Description         string
	Banner              *WorkspaceFile
	Icon                *WorkspaceFile
	IconURN             string
	IconBackgroundColor string
}

type WorkspaceFile struct {
	Name string
	Data []byte
}

type AddMemberCommand struct {
	OwnerID     string
	WorkspaceID string
	UserID      string
	Role        string
}

func NewCreateWorkspaceCommand(name, ownerID, access, description, iconURN, iconBgColor string, banner, icon *WorkspaceFile) (*CreateWorkspaceCommand, error) {
	if name == "" || ownerID == "" {
		return nil, errors.New("name and owner_id are required")
	}
	if access == "" {
		access = "private"
	}
	if icon != nil && iconURN != "" {
		return nil, errors.New("icon image and icon_urn are mutually exclusive")
	}
	if icon == nil && iconURN == "" {
		return nil, errors.New("either icon image or icon_urn is required")
	}
	return &CreateWorkspaceCommand{
		Name:    name,
		OwnerID: ownerID,
		Access:  access,
		Metadata: WorkspaceMetadata{
			Description:         description,
			Banner:              banner,
			Icon:                icon,
			IconURN:             iconURN,
			IconBackgroundColor: iconBgColor,
		},
	}, nil
}

type WorkspaceResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	OwnerID string `json:"owner_id"`
}

type WorkspaceDetailsResult struct {
	ID        string `json:"id"`
	BannerRef string `json:"banner_ref"`
}

type WorkspaceService interface {
	CreateWorkspace(ctx context.Context, cmd CreateWorkspaceCommand) (*domain.Workspace, error)
	GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error)
	GetWorkspaceDetails(ctx context.Context, workspaceID, userID string) (*WorkspaceDetailsResult, error)
	GetAllWorkspaces(ctx context.Context) ([]*domain.Workspace, error)
	GetAllPublicWorkspaces(ctx context.Context, query PaginatedQuery) ([]*domain.Workspace, error)
	GetWorkspacesByUserID(ctx context.Context, userID string, query PaginatedQuery) ([]*domain.Workspace, error)
	GetMediaURL(ctx context.Context, mediaID string) (string, error)
	AddMember(ctx context.Context, cmd AddMemberCommand) error
}
