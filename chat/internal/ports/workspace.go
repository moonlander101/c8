package ports

import (
	"context"
	"errors"
)

var (
	ErrWorkspaceUnavailable = errors.New("workspace service unavailable")
	ErrWorkspaceConfig      = errors.New("workspace service configuration error")
)

type WorkspaceProvider interface {
	IsUserInServer(ctx context.Context, userID, serverID string) (bool, error)
}
