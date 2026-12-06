package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-workspace/internal/domain"
)

const (
	chatAttemptTimeout = 500 * time.Millisecond
	maxChatAttempts    = 3
)

type ChatClient struct {
	baseURL string
	execute func(context.Context, *http.Request) (*http.Response, error)
}

func NewChatClient(baseURL string, execute func(context.Context, *http.Request) (*http.Response, error)) *ChatClient {
	return &ChatClient{baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"), execute: execute}
}

func (c *ChatClient) InitializeWorkspace(ctx context.Context, workspaceID, ownerID, ownerUsername string) error {
	if c.baseURL == "" {
		return fmt.Errorf("%w: CHAT_SERVICE_URL is required", domain.ErrChatUnavailable)
	}
	body, err := json.Marshal(map[string]string{"owner_user_id": ownerID, "owner_username": ownerUsername})
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrChatUnavailable, err)
	}
	endpoint := c.baseURL + "/internal/workspaces/" + url.PathEscape(workspaceID) + "/initialize"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrChatUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.execute(ctx, req)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrChatUnavailable, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		if res.StatusCode == http.StatusBadRequest || res.StatusCode == http.StatusConflict {
			return fmt.Errorf("%w: status %d", domain.ErrChatInitializationRejected, res.StatusCode)
		}
		return fmt.Errorf("%w: initialization returned status %d", domain.ErrChatUnavailable, res.StatusCode)
	}
	var profile struct {
		OwnerID     string `json:"id"`
		WorkspaceID string `json:"workspace_id"`
		RoleID      string `json:"role_id"`
	}
	decoder := json.NewDecoder(io.LimitReader(res.Body, 4096))
	if err := decoder.Decode(&profile); err != nil {
		return fmt.Errorf("%w: initialization response: %w", domain.ErrChatUnavailable, err)
	}
	if decoder.Decode(&struct{}{}) != io.EOF || profile.OwnerID != ownerID ||
		profile.WorkspaceID != workspaceID || strings.TrimSpace(profile.RoleID) == "" {
		return fmt.Errorf("%w: unconfirmed workspace initialization", domain.ErrChatUnavailable)
	}
	return nil
}

func (c *ChatClient) EnsureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error {
	// Chat provisions profiles idempotently by workspace and Auth user ID.
	var err error
	for attempt := range maxChatAttempts {
		attemptCtx, cancel := context.WithTimeout(ctx, chatAttemptTimeout)
		err = c.ensureWorkspaceProfile(attemptCtx, workspaceID, userID, username)
		cancel()
		if !errors.Is(err, domain.ErrChatUnavailable) || attempt == maxChatAttempts-1 {
			return err
		}

		backoff := 100 * time.Millisecond * time.Duration(1<<attempt)
		delay := backoff*3/4 + rand.N(backoff/2)
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < delay+chatAttemptTimeout {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(delay):
		}
	}
	return err
}

func (c *ChatClient) ensureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error {
	if c.baseURL == "" {
		return fmt.Errorf("%w: CHAT_SERVICE_URL is required", domain.ErrChatProvisioning)
	}
	body, err := json.Marshal(map[string]string{
		"workspace_id": workspaceID,
		"auth_user_id": userID,
		"username":     username,
	})
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrChatProvisioning, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/users", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrChatProvisioning, err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.execute(ctx, req)
	if err != nil {
		retryable := isTransientTransportError(err)
		var upstream *authclient.ClientError
		if errors.As(err, &upstream) && upstream.StatusCode != 0 {
			retryable = upstream.StatusCode == http.StatusServiceUnavailable
		}
		if retryable {
			return fmt.Errorf("%w: %w", domain.ErrChatUnavailable, err)
		}
		return fmt.Errorf("%w: %w", domain.ErrChatProvisioning, err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK, http.StatusCreated:
		var profile struct {
			UserID      string `json:"id"`
			WorkspaceID string `json:"workspace_id"`
		}
		if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&profile); err != nil {
			if isTransientTransportError(err) {
				return fmt.Errorf("%w: %w", domain.ErrChatUnavailable, err)
			}
			return fmt.Errorf("%w: %w", domain.ErrChatProvisioning, err)
		}
		if profile.UserID != userID || profile.WorkspaceID != workspaceID {
			return fmt.Errorf("%w: chat returned a different profile", domain.ErrChatProvisioning)
		}
		return nil
	case http.StatusServiceUnavailable:
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		return fmt.Errorf("%w: status %d", domain.ErrChatUnavailable, res.StatusCode)
	default:
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		return fmt.Errorf("%w: status %d", domain.ErrChatProvisioning, res.StatusCode)
	}
}
