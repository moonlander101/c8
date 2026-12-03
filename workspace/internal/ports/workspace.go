package ports

import (
	"context"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

const JoinWorkspaceTimeout = 3 * time.Second

type ChatProfileProvider interface {
	EnsureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error
}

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
	Categories          []string
}

type WorkspaceFile struct {
	Name string
	Data []byte
}

type AddMemberCommand struct {
	WorkspaceID string
	UserID      string
	Role        string
}

func NewCreateWorkspaceCommand(name, ownerID, access, description, iconURN, iconBgColor string, categories []string, banner, icon *WorkspaceFile) (*CreateWorkspaceCommand, error) {
	if name == "" || ownerID == "" {
		return nil, domain.ErrNameRequired
	}
	if access == "" {
		access = "private"
	}
	if icon != nil && iconURN != "" {
		return nil, domain.ErrIconMutuallyExclusive
	}
	if icon == nil && iconURN == "" {
		return nil, domain.ErrIconRequired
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
			Categories:          categories,
		},
	}, nil
}

type WorkspaceDetailsResult struct {
	ID        string `json:"id"`
	BannerRef string `json:"banner_ref"`
}

type WorkspaceService interface {
	CreateWorkspace(ctx context.Context, user User, cmd CreateWorkspaceCommand) (*domain.Workspace, error)
	GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error)
	GetWorkspaceDetails(ctx context.Context, user User, workspaceID string) (*WorkspaceDetailsResult, error)
	GetAllPublicWorkspaces(ctx context.Context, user User, query PaginatedQuery) ([]*domain.Workspace, error)
	GetWorkspacesByUserID(ctx context.Context, user User, targetUserID string, query PaginatedQuery) ([]*domain.Workspace, error)
	GetMediaURL(ctx context.Context, user User, mediaID string) (string, error)
	AddMember(ctx context.Context, user User, cmd AddMemberCommand) error
	JoinWorkspace(ctx context.Context, user User, workspaceID string) error
	IsMember(ctx context.Context, user User, workspaceID, userID string) (bool, error)
}
