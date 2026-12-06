package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

func TestInitializeWorkspaceConfirmsOwnerProfile(t *testing.T) {
	const expectedProfile = `{"id":"owner","workspace_id":"space","role_id":"role"}`
	for _, tt := range []struct {
		name   string
		status int
		body   string
		err    error
	}{
		{"confirmed", http.StatusOK, expectedProfile, nil},
		{"missing role", http.StatusOK, `{"id":"owner","workspace_id":"space"}`, domain.ErrChatUnavailable},
		{"wrong workspace", http.StatusOK, `{"id":"owner","workspace_id":"other","role_id":"role"}`, domain.ErrChatUnavailable},
		{"lost response", http.StatusOK, "", domain.ErrChatUnavailable},
		{"temporarily forbidden", http.StatusForbidden, "", domain.ErrChatUnavailable},
		{"Chat unavailable", http.StatusServiceUnavailable, "", domain.ErrChatUnavailable},
		{"rejected", http.StatusConflict, "", domain.ErrChatInitializationRejected},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := NewChatClient("http://chat.example", func(ctx context.Context, req *http.Request) (*http.Response, error) {
				var body map[string]string
				err := json.NewDecoder(req.Body).Decode(&body)
				if err != nil || req.Method != http.MethodPost || req.Context() != ctx ||
					req.URL.Path != "/internal/workspaces/space/initialize" ||
					body["owner_user_id"] != "owner" || body["owner_username"] != "mira" {
					t.Fatalf("request = %s %s %+v, err = %v", req.Method, req.URL, body, err)
				}
				return &http.Response{StatusCode: tt.status, Body: io.NopCloser(strings.NewReader(tt.body))}, nil
			})
			if err := client.InitializeWorkspace(t.Context(), "space", "owner", "mira"); !errors.Is(err, tt.err) {
				t.Fatalf("initialization error = %v, want %v", err, tt.err)
			}
		})
	}
}

func TestEnsureWorkspaceProfileRetries(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		statuses []int
		timeout  time.Duration
		wantErr  error
	}{
		{"retries 503", []int{503, 201}, 0, nil},
		{"stops after three attempts", []int{503, 503, 503}, 0, domain.ErrChatUnavailable},
		{"stops on 401", []int{401}, 0, domain.ErrChatProvisioning},
		{"stops on 409", []int{409}, 0, domain.ErrChatProvisioning},
		{"stops when a retry cannot fit", []int{503}, chatAttemptTimeout, domain.ErrChatUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			if tt.timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, tt.timeout)
				defer cancel()
			}
			calls := 0
			client := NewChatClient("http://chat.example", func(attemptCtx context.Context, req *http.Request) (*http.Response, error) {
				if calls >= len(tt.statuses) {
					t.Fatal("unexpected extra Chat attempt")
				}
				deadline, ok := attemptCtx.Deadline()
				if !ok || time.Until(deadline) > chatAttemptTimeout || req.Context() != attemptCtx {
					t.Fatal("Chat request did not use the attempt timeout")
				}
				status := tt.statuses[calls]
				calls++
				return &http.Response{
					StatusCode: status,
					Body:       io.NopCloser(strings.NewReader(`{"id":"user-1","workspace_id":"workspace-1"}`)),
				}, nil
			})
			err := client.EnsureWorkspaceProfile(ctx, "workspace-1", "user-1", "mira")
			if !errors.Is(err, tt.wantErr) || calls != len(tt.statuses) {
				t.Fatalf("EnsureWorkspaceProfile() = %v, attempts = %d, want %v and %d attempts", err, calls, tt.wantErr, len(tt.statuses))
			}
		})
	}
}

func TestEnsureWorkspaceProfileRetriesUnconfirmedResponse(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		firstErr error
	}{
		{"response body lost", nil},
		{"request timed out", context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var firstRequest string
			calls := 0
			client := NewChatClient("http://chat.example", func(_ context.Context, req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatal(err)
				}
				calls++
				if calls == 1 {
					firstRequest = string(body)
					if tt.firstErr != nil {
						return nil, tt.firstErr
					}
					return &http.Response{StatusCode: http.StatusCreated, Body: http.NoBody}, nil
				}
				if string(body) != firstRequest {
					t.Fatalf("retry changed the Chat request to %s", body)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"id":"user-1","workspace_id":"workspace-1"}`)),
				}, nil
			})
			if err := client.EnsureWorkspaceProfile(context.Background(), "workspace-1", "user-1", "mira"); err != nil || calls != 2 {
				t.Fatalf("EnsureWorkspaceProfile() = %v, attempts = %d", err, calls)
			}
		})
	}
}
