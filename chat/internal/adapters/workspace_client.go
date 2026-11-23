package adapters

import (
	"context"
	"errors"
	"fmt"

	"github.com/moonlander101/c8-chat/internal/ports"
	workspaceclient "github.com/moonlander101/c8-workspace/pkg/client"
)

type WorkspaceClient struct {
	client *workspaceclient.WorkspaceClient
}

func NewWorkspaceClient(client *workspaceclient.WorkspaceClient) *WorkspaceClient {
	return &WorkspaceClient{client: client}
}

func (w *WorkspaceClient) IsUserInServer(ctx context.Context, userID, serverID string) (bool, error) {
	isMember, err := w.client.IsMember(ctx, serverID, userID)
	if err == nil {
		return isMember, nil
	}
	if errors.Is(err, workspaceclient.ErrUnavailable) {
		return false, fmt.Errorf("%w: %w", ports.ErrWorkspaceUnavailable, err)
	}
	return false, fmt.Errorf("%w: %w", ports.ErrWorkspaceConfig, err)
}
