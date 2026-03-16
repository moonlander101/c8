package ports

import "context"

type CreateWorkspaceCommand struct {
	Name    string `json:"name"`
	OwnerID string `json:"owner_id"`
}

type WorkspaceResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	OwnerID string `json:"owner_id"`
}

type WorkspaceService interface {
	CreateWorkspace(ctx context.Context, cmd CreateWorkspaceCommand) (*WorkspaceResult, error)
	GetWorkspace(ctx context.Context, id string) (*WorkspaceResult, error)
}
