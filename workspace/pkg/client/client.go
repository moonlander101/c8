package workspaceclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
)

var ErrUnavailable = errors.New("workspace API unavailable")

type WorkspaceClient struct {
	BaseURL                string
	executeWithServiceAuth func(context.Context, *http.Request) (*http.Response, error)
}

func New(baseURL string, executeWithServiceAuth func(context.Context, *http.Request) (*http.Response, error)) *WorkspaceClient {
	return &WorkspaceClient{BaseURL: baseURL, executeWithServiceAuth: executeWithServiceAuth}
}

type Workspace struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Metadata map[string]any `json:"metadata"`
	OwnerID  string         `json:"owner_id"`
	Access   string         `json:"access"`
}

type MembershipResponse struct {
	IsMember bool `json:"is_member"`
}

func (c *WorkspaceClient) IsMember(ctx context.Context, workspaceID, userID string) (bool, error) {
	if c.executeWithServiceAuth == nil {
		return false, errors.New("workspace client service-auth executor is not configured")
	}

	base := strings.TrimRight(c.BaseURL, "/")
	endpoint := fmt.Sprintf("%s/workspaces/%s/membership?user_id=%s", base, url.PathEscape(workspaceID), url.QueryEscape(userID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, fmt.Errorf("build workspace membership request: %w", err)
	}
	res, err := c.executeWithServiceAuth(ctx, req)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return false, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return false, fmt.Errorf("execute workspace membership request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode >= http.StatusInternalServerError {
		return false, fmt.Errorf("%w: membership request returned status %d", ErrUnavailable, res.StatusCode)
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("workspace membership request returned status %d", res.StatusCode)
	}

	var result MembershipResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return false, fmt.Errorf("decode workspace membership response: %w", err)
	}
	return result.IsMember, nil
}

func (c *WorkspaceClient) GetUserWorkspaces(userID string) ([]Workspace, error) {
	res, err := http.Get(c.BaseURL + "/workspaces/user")
	if err != nil {
		log.Print(err)
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	var data []Workspace
	if err = json.Unmarshal(body, &data); err != nil {
		log.Print(err)
		return nil, err
	}

	return data, nil
}
