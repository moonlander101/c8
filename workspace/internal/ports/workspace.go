package ports

import (
	"context"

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
	Banner              WorkspaceFile
	Icon                WorkspaceFile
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

type WorkspaceResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	OwnerID string `json:"owner_id"`
}

type WorkspaceService interface {
	CreateWorkspace(ctx context.Context, cmd CreateWorkspaceCommand) (*domain.Workspace, error)
	GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error)
	GetAllWorkspaces(ctx context.Context) ([]*domain.Workspace, error)
	GetAllPublicWorkspaces(ctx context.Context, query PaginatedQuery) ([]*domain.Workspace, error)
	GetMediaURL(ctx context.Context, mediaID string) (string, error)
	AddMember(ctx context.Context, cmd AddMemberCommand) error
}
