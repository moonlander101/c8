package ports

import "context"

type ChatProfileProvider interface {
	EnsureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error
}
