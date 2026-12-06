package ports

import (
	"context"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

// TODO: Seperate Reads and writes to seperate ports

type WorkspaceRepository interface {
	CreatePending(ctx context.Context, workspace *domain.Workspace, ownerUsername string, media []MediaFile) error
	UpdateSettings(ctx context.Context, workspaceID, ownerID string, changes domain.WorkspaceSettingsChanges, media []MediaFile) (*domain.Workspace, error)
	FindProvisioningStatus(ctx context.Context, workspaceID, ownerID string) (domain.Status, error)
	ClaimProvisioning(ctx context.Context, now, leaseUntil time.Time) (*ProvisioningClaim, error)
	FinishProvisioning(ctx context.Context, claim ProvisioningClaim, status domain.Status, nextAttempt time.Time) error
	FindByID(ctx context.Context, id string) (*domain.Workspace, error)
	FindAll(ctx context.Context) ([]*domain.Workspace, error)
	GetAllPublic(ctx context.Context, limit, skip int64) ([]*domain.Workspace, error)
	FindByUserID(ctx context.Context, userID string, limit, skip int64) ([]*domain.Workspace, error)
	AddMember(ctx context.Context, member *domain.Member) error
	IsMember(ctx context.Context, workspaceID, userID string) (bool, error)
	ActivateJoin(ctx context.Context, member domain.Member) error
}

type ProvisioningClaim struct {
	WorkspaceID   string
	OwnerID       string
	OwnerUsername string
	Token         string
}

type MediaRepository interface {
	Save(ctx context.Context, mediaFile *MediaFile) error
	FindByID(ctx context.Context, id string) (*MediaFile, error)
}
