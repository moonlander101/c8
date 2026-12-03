package web

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type createUserServiceStub struct {
	ports.ChatServicePort
	principal     ports.AuthPrincipal
	authErr       error
	created       bool
	authorization string
	commands      []ports.CreateUserCommand
}

func (s *createUserServiceStub) AuthorizeRequest(_ context.Context, authorization string) (ports.AuthPrincipal, error) {
	s.authorization = authorization
	return s.principal, s.authErr
}

func (s *createUserServiceStub) CreateUser(_ context.Context, cmd ports.CreateUserCommand) (ports.CreateUserResponse, error) {
	s.commands = append(s.commands, cmd)
	return ports.CreateUserResponse{
		User:    domain.User{ID: cmd.AuthUserID, WorkspaceID: cmd.WorkspaceID, Username: cmd.Username},
		Created: s.created,
	}, nil
}

func TestCreateUser(t *testing.T) {
	t.Parallel()

	serviceAccount := ports.AuthPrincipal{ID: "auth-service", Type: ports.AuthPrincipalTypeServiceAccount}
	const validBody = `{"workspace_id":"workspace-1","auth_user_id":"auth-user-1","username":"mira"}`
	tests := []struct {
		name          string
		authorization string
		principal     ports.AuthPrincipal
		authErr       error
		body          string
		wantStatus    int
	}{
		{
			name:       "missing credentials",
			authErr:    ports.ErrMissingAuthorization,
			body:       validBody,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:          "invalid credentials",
			authorization: "Bearer invalid",
			authErr:       ports.ErrInvalidToken,
			body:          validBody,
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:          "auth unavailable",
			authorization: "Bearer service-token",
			authErr:       ports.ErrAuthUnavailable,
			body:          validBody,
			wantStatus:    http.StatusServiceUnavailable,
		},
		{
			name:          "regular user is rejected before body decoding",
			authorization: "Bearer user-token",
			principal:     ports.AuthPrincipal{ID: "caller", Type: ports.AuthPrincipalTypeUser},
			body:          `{`,
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "malformed request body",
			authorization: "Bearer service-token",
			principal:     serviceAccount,
			body:          `{`,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "multiple JSON values",
			authorization: "Bearer service-token",
			principal:     serviceAccount,
			body:          validBody + ` {}`,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "service account creates user",
			authorization: "Bearer service-token",
			principal:     serviceAccount,
			body:          validBody,
			wantStatus:    http.StatusCreated,
		},
		{
			name:          "service account reuses user on retry",
			authorization: "Bearer service-token",
			principal:     serviceAccount,
			body:          validBody,
			wantStatus:    http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			service := &createUserServiceStub{principal: tt.principal, authErr: tt.authErr, created: tt.wantStatus == http.StatusCreated}
			handler := NewHTTPHandler(service, nil)
			request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(tt.body))
			if tt.authorization != "" {
				request.Header.Set("Authorization", tt.authorization)
			}
			response := httptest.NewRecorder()

			handler.CreateUser(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", response.Code, tt.wantStatus, response.Body.String())
			}
			if service.authorization != tt.authorization {
				t.Fatalf("AuthorizeRequest received %q, want %q", service.authorization, tt.authorization)
			}
			if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", contentType)
			}
			if tt.wantStatus != http.StatusCreated && tt.wantStatus != http.StatusOK {
				if len(service.commands) != 0 {
					t.Fatalf("rejected request called CreateUser with %+v", service.commands)
				}
				return
			}

			wantCommand := ports.CreateUserCommand{
				WorkspaceID: "workspace-1",
				AuthUserID:  "auth-user-1",
				Username:    "mira",
				AuthDetails: ports.AuthDetails{UserID: serviceAccount.ID},
			}
			if len(service.commands) != 1 || service.commands[0] != wantCommand {
				t.Fatalf("CreateUser calls = %+v, want one call with %+v", service.commands, wantCommand)
			}
			var body map[string]string
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			wantBody := map[string]string{
				"id": "auth-user-1", "workspace_id": "workspace-1", "username": "mira", "role_id": "",
			}
			if !maps.Equal(body, wantBody) {
				t.Errorf("body = %v, want %v", body, wantBody)
			}
		})
	}
}
