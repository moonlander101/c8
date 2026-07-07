package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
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
		return false, err
	}

	res, err := w.authProvider.ExecuteWithAuth(ctx, req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("workspace service error: %d", res.StatusCode)
	}

	var result workspaceclient.MembershipResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return false, err
	}

	return result.IsMember, nil
}
