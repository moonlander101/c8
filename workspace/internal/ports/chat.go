package ports

import "context"

type ChatClient interface {
	EnsureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error
	InitializeWorkspace(ctx context.Context, workspaceID, ownerID, ownerUsername string) error
}
