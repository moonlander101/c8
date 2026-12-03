package web

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/moonlander101/c8-workspace/internal/adapters"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
	"github.com/moonlander101/c8-workspace/internal/service"
)

type authProviderStub struct{}

func (authProviderStub) VerifyToken(context.Context, ports.VerifyTokenCmd) (ports.User, error) {
	return ports.User{ID: "user"}, nil
}

type missingWorkspaceRepository struct{ ports.WorkspaceRepository }

func (missingWorkspaceRepository) FindByID(context.Context, string) (*domain.Workspace, error) {
	return nil, nil
}

func assertHTTPError(t *testing.T, recorder *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var response ErrorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != status || response.Code != code || response.Message == "" || recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(response.Message, "private") {
		t.Fatalf("private error detail leaked: %s", recorder.Body.String())
	}
}

func TestHandlerErrorsUseErrorContract(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	workspaceService := service.NewWorkspaceService(missingWorkspaceRepository{}, nil, nil, nil, nil)
	handler := NewHTTPHandler(workspaceService, authProviderStub{}, logger)
	tests := []struct {
		name             string
		handle           http.HandlerFunc
		target, body, id string
		status           int
		code             string
	}{
		{"workspace missing id", handler.GetWorkspaceByID, "/", "", "", 400, "INVALID_INPUT"},
		{"workspace not found", handler.GetWorkspaceByID, "/", "", "missing", 404, "WORKSPACE_NOT_FOUND"},
		{"details missing id", handler.GetWorkspaceDetails, "/", "", "", 400, "INVALID_INPUT"},
		{"details not found", handler.GetWorkspaceDetails, "/", "", "missing", 404, "WORKSPACE_NOT_FOUND"},
		{"user workspaces missing user", handler.GetUserWorkspaces, "/", "", "", 400, "INVALID_INPUT"},
		{"media missing id", handler.GetMedia, "/", "", "", 400, "INVALID_INPUT"},
		{"member body", handler.AddMember, "/", `{`, "", 400, "INVALID_INPUT"},
		{"join missing id", handler.JoinWorkspace, "/", "", "", 400, "INVALID_INPUT"},
		{"membership missing id", handler.CheckMembership, "/?user_id=user", "", "", 400, "INVALID_INPUT"},
		{"membership missing user", handler.CheckMembership, "/", "", "workspace", 400, "INVALID_INPUT"},
		{"malformed multipart", handler.CreateWorkspace, "/", "invalid multipart", "", 400, "INVALID_INPUT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, tt.target, strings.NewReader(tt.body))
			if tt.id != "" {
				request.SetPathValue("id", tt.id)
			}
			recorder := httptest.NewRecorder()
			tt.handle(recorder, request)
			assertHTTPError(t, recorder, tt.status, tt.code)
		})
	}
	t.Run("command validation", func(t *testing.T) {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		if err := form.WriteField("name", "Workspace"); err != nil {
			t.Fatal(err)
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, "/", &body)
		request.Header.Set("Content-Type", form.FormDataContentType())
		recorder := httptest.NewRecorder()
		handler.CreateWorkspace(recorder, request)
		assertHTTPError(t, recorder, 400, "ICON_REQUIRED")
	})
}

func TestAuthErrorsReachWorkspaceHTTP(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	local := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{"sub": "user", "exp": time.Now().Add(-time.Hour).Unix()})
	local.Header["kid"] = "test-key"
	localToken, err := local.SignedString(private)
	if err != nil {
		t.Fatal(err)
	}
	remoteToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "user"}).SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	keys, err := json.Marshal(map[string]any{"keys": []map[string]string{{"kid": "test-key", "x": base64.RawURLEncoding.EncodeToString(public)}}})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, token, path string
		upstreamStatus    int
		body              string
		status            int
		code              string
	}{
		{"remote expiry", remoteToken, "/verify", 401, `{"code":"TOKEN_EXPIRED","message":"private auth context"}`, 401, "TOKEN_EXPIRED"},
		{"local expiry", localToken, "/.well-known/jwks.json", 200, string(keys), 401, "TOKEN_EXPIRED"},
		{"remote outage", remoteToken, "/verify", 503, `{"code":"REPOSITORY_UNAVAILABLE","message":"private database hostname"}`, 503, "AUTH_UNAVAILABLE"},
		{"JWKS outage", localToken, "/.well-known/jwks.json", 503, `{"code":"INVALID_TOKEN","message":"private outage"}`, 503, "AUTH_UNAVAILABLE"},
		{"JWKS unauthorized", localToken, "/.well-known/jwks.json", 401, `{"code":"INVALID_TOKEN","message":"private dependency credentials"}`, 500, "INTERNAL_SERVER_ERROR"},
		{"malformed response", remoteToken, "/verify", 200, `private malformed response`, 500, "INTERNAL_SERVER_ERROR"},
		{"malformed gateway response", remoteToken, "/verify", 502, `private gateway HTML`, 503, "AUTH_UNAVAILABLE"},
		{"unknown upstream code", remoteToken, "/verify", 401, `{"code":"FUTURE_PRIVATE_CODE","message":"private reason"}`, 401, "AUTH_FAILED"},
		{"missing authorization", "", "", 200, "", 401, "MISSING_AUTHORIZATION"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.path {
					t.Errorf("unexpected upstream path %q", r.URL.Path)
				}
				w.WriteHeader(tt.upstreamStatus)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
			handler := NewHTTPHandler(nil, adapters.NewAuthClient(server.URL, "", ""), logger)
			request := httptest.NewRequest(http.MethodGet, "/workspaces", nil)
			if tt.token != "" {
				request.Header.Set("Authorization", "Bearer "+tt.token)
			}
			recorder := httptest.NewRecorder()
			handler.GetAllPublicWorkspaces(recorder, request)
			assertHTTPError(t, recorder, tt.status, tt.code)
		})
	}
}
