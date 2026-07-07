package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/moonlander101/c8-chat/internal/ports"
	workspaceclient "github.com/moonlander101/c8-workspace/pkg/client"
)

type WorkspaceClient struct {
	client       *workspaceclient.WorkspaceClient
	authProvider ports.AuthProvider
	logger       *slog.Logger
}

func NewWorkspaceClient(baseURL string, authProvider ports.AuthProvider, logger *slog.Logger) *WorkspaceClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &WorkspaceClient{
		client:       &workspaceclient.WorkspaceClient{BaseURL: baseURL},
		authProvider: authProvider,
		logger:       logger.With(slog.String("component", "workspace_client")),
	}
}

func (w *WorkspaceClient) IsUserInServer(ctx context.Context, userID, serverID string) (bool, error) {
	req, err := w.client.IsUserInWorkspaceRequest(userID, serverID)
	if err != nil {
		return false, fmt.Errorf("%w: %w", ports.ErrWorkspaceConfig, err)
	}

	res, err := w.authProvider.ExecuteWithAuth(ctx, req)
	if err != nil {
		if isTransientTransportErr(err) {
			return false, fmt.Errorf("%w: %w", ports.ErrWorkspaceUnavailable, err)
		}
		return false, fmt.Errorf("%w: %w", ports.ErrWorkspaceConfig, err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusOK {
		var result workspaceclient.MembershipResponse
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			return false, fmt.Errorf("%w: %w", ports.ErrWorkspaceConfig, err)
		}
		return result.IsMember, nil
	}

	if res.StatusCode >= 500 {
		return false, fmt.Errorf("%w: status %d", ports.ErrWorkspaceUnavailable, res.StatusCode)
	}
	return false, fmt.Errorf("%w: status %d", ports.ErrWorkspaceConfig, res.StatusCode)
}

func isTransientTransportErr(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	return false
}
