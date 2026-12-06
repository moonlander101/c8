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
	principal       ports.AuthPrincipal
	authErr         error
	created         bool
	authorization   string
	commands        []ports.CreateUserCommand
	initializations []ports.InitializeWorkspaceCommand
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

func (s *createUserServiceStub) InitializeWorkspace(_ context.Context, cmd ports.InitializeWorkspaceCommand) (domain.User, error) {
	s.initializations = append(s.initializations, cmd)
	return domain.User{ID: cmd.OwnerUserID, WorkspaceID: cmd.WorkspaceID, Username: cmd.OwnerUsername, RoleID: "role"}, nil
}

func TestInitializeWorkspaceRequiresScopedServiceAccount(t *testing.T) {
	const validBody = `{"owner_user_id":"owner","owner_username":"mira"}`
	for _, tt := range []struct {
		name      string
		principal ports.AuthPrincipal
		body      string
		status    int
	}{
		{"user with scope", ports.AuthPrincipal{Type: ports.AuthPrincipalTypeUser, Scopes: []string{"chat:workspaces:initialize"}}, "{}", http.StatusForbidden},
		{"user with Chat wildcard", ports.AuthPrincipal{Type: ports.AuthPrincipalTypeUser, Scopes: []string{"chat:*"}}, validBody, http.StatusForbidden},
		{"service account without scope", ports.AuthPrincipal{Type: ports.AuthPrincipalTypeServiceAccount}, "{}", http.StatusForbidden},
		{"service account with unrelated wildcard", ports.AuthPrincipal{Type: ports.AuthPrincipalTypeServiceAccount, Scopes: []string{"auth:*"}}, validBody, http.StatusForbidden},
		{"scoped service account", ports.AuthPrincipal{Type: ports.AuthPrincipalTypeServiceAccount, Scopes: []string{"chat:workspaces:initialize"}}, validBody, http.StatusOK},
		{"service account with Chat wildcard", ports.AuthPrincipal{Type: ports.AuthPrincipalTypeServiceAccount, Scopes: []string{"chat:*"}}, validBody, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			service := &createUserServiceStub{principal: tt.principal}
			request := httptest.NewRequest(http.MethodPost, "/internal/workspaces/space/initialize", strings.NewReader(tt.body))
			request.SetPathValue("id", "space")
			response := httptest.NewRecorder()
			NewHTTPHandler(service, nil).InitializeWorkspace(response, request)
			if response.Code != tt.status {
				t.Fatalf("response = %d %s", response.Code, response.Body.String())
			}
			if tt.status != http.StatusOK {
				if len(service.initializations) != 0 {
					t.Fatal("unauthorized request called the service")
				}
				return
			}
			want := ports.InitializeWorkspaceCommand{WorkspaceID: "space", OwnerUserID: "owner", OwnerUsername: "mira"}
			var profile CreateUserResponse
			if len(service.initializations) != 1 || service.initializations[0] != want ||
				json.Unmarshal(response.Body.Bytes(), &profile) != nil || profile.ID != "owner" || profile.WorkspaceID != "space" || profile.RoleID != "role" {
				t.Fatalf("initialization = %+v, response = %s", service.initializations, response.Body.String())
			}
		})
	}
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
