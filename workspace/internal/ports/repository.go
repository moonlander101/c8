package ports

import (
	"context"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

// TODO: Seperate Reads and writes to seperate ports

type WorkspaceRepository interface {
	Create(ctx context.Context, workspace *domain.Workspace) error
	FindByID(ctx context.Context, id string) (*domain.Workspace, error)
	FindAll(ctx context.Context) ([]*domain.Workspace, error)
	GetAllPublic(ctx context.Context, limit, skip int64) ([]*domain.Workspace, error)
	FindByUserID(ctx context.Context, userID string, limit, skip int64) ([]*domain.Workspace, error)
	AddMember(ctx context.Context, member *domain.Member) error
	IsMember(ctx context.Context, workspaceID, userID string) (bool, error)
	ActivateJoin(ctx context.Context, member domain.Member) error
}

type MediaRepository interface {
	Save(ctx context.Context, mediaFile *MediaFile) error
	FindByID(ctx context.Context, id string) (*MediaFile, error)
}
