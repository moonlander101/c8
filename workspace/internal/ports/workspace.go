package ports

import (
	"context"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

type CreateWorkspaceCommand struct {
	Name        string
	Description string
	Access      string
	Categories  []string
	Banner      *WorkspaceFile
	Icon        *WorkspaceIconInput
}

type UpdateWorkspaceSettingsCommand struct {
	Description  *string
	Access       *string
	Banner       *WorkspaceFile
	RemoveBanner bool
	Icon         *WorkspaceIconInput
}

type PaginatedQuery struct {
	Page     int64
	PageSize int64
}

type WorkspaceIconInput struct {
	Upload          *WorkspaceFile
	PresetURN       string
	BackgroundColor *string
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

type WorkspaceDetailsResult struct {
	ID        string
	BannerRef string
}

type WorkspaceService interface {
	CreateWorkspace(ctx context.Context, user User, cmd CreateWorkspaceCommand) (*domain.Workspace, error)
	UpdateWorkspaceSettings(ctx context.Context, user User, workspaceID string, cmd UpdateWorkspaceSettingsCommand) (*domain.Workspace, error)
	GetProvisioningStatus(ctx context.Context, user User, workspaceID string) (domain.Status, error)
	GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error)
	GetWorkspaceDetails(ctx context.Context, user User, workspaceID string) (*WorkspaceDetailsResult, error)
	GetAllPublicWorkspaces(ctx context.Context, user User, query PaginatedQuery) ([]*domain.Workspace, error)
	GetWorkspacesByUserID(ctx context.Context, user User, targetUserID string, query PaginatedQuery) ([]*domain.Workspace, error)
	GetMediaURL(ctx context.Context, user User, mediaID string) (string, error)
	AddMember(ctx context.Context, user User, cmd AddMemberCommand) error
	JoinWorkspace(ctx context.Context, user User, workspaceID string) error
	IsMember(ctx context.Context, user User, workspaceID, userID string) (bool, error)
}
