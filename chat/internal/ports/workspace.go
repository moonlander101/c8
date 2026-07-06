package ports

import "context"

type WorkspaceProvider interface {
	IsUserInServer(ctx context.Context, userID, serverID string) (bool, error)
}
