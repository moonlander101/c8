package web

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/moonlander101/c8-auth/internal/adapters/tokens"
	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
)

func TestHandlerErrorsUseErrorContract(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	provider := tokens.NewJWTProvider("secret", nil, nil, "")
	handler := NewHTTPHandler(nil, nil, provider, logger)
	expired, err := provider.GenerateToken(domain.AuthToken{Subject: "user", ExpiresAt: time.Now().Add(-time.Hour).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	invalidSignature, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "user"}).SignedString([]byte("wrong-secret"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name         string
		handle       http.HandlerFunc
		body, header string
		status       int
		code         string
	}{
		{"register body", handler.Register, `{`, "", 400, "INVALID_INPUT"},
		{"login body", handler.Login, `{`, "", 400, "INVALID_INPUT"},
		{"service login body", handler.LoginServiceAccount, `{`, "", 400, "INVALID_INPUT"},
		{"claim body", handler.ClaimTicket, `{`, "", 400, "INVALID_INPUT"},
		{"verify missing header", handler.VerifyToken, "", "", 401, "MISSING_AUTHORIZATION"},
		{"issue missing header", handler.IssueTicket, "", "", 401, "MISSING_AUTHORIZATION"},
		{"verify malformed header", handler.VerifyToken, "", "Basic secret", 401, "INVALID_TOKEN"},
		{"issue malformed header", handler.IssueTicket, "", "Basic secret", 401, "INVALID_TOKEN"},
		{"expired", handler.VerifyToken, "", "Bearer " + expired, 401, "TOKEN_EXPIRED"},
		{"invalid signature", handler.VerifyToken, "", "Bearer " + invalidSignature, 401, "INVALID_TOKEN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}
			recorder := httptest.NewRecorder()
			tt.handle(recorder, request)
			var response ErrorResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != tt.status || response.Code != tt.code || response.Message == "" || recorder.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected error response: %d %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

type usernameServiceStub struct {
	ports.AuthService
	requestedID string
}

func (s *usernameServiceStub) GetUsername(_ context.Context, userID string) (string, error) {
	s.requestedID = userID
	return "mira", nil
}

func TestGetUsernameRequiresServiceAccount(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	provider := tokens.NewJWTProvider("secret", private, public, "service-key")
	claims := domain.AuthToken{Subject: "workspace-caller", ExpiresAt: time.Now().Add(time.Minute).Unix()}
	serviceToken, err := provider.GenerateServiceAccountToken(domain.ServiceAccountToken{AuthToken: claims})
	if err != nil {
		t.Fatal(err)
	}
	userToken, err := provider.GenerateToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, token string
		status      int
	}{
		{"missing", "", http.StatusUnauthorized},
		{"user", userToken, http.StatusUnauthorized},
		{"service account", serviceToken, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			service := &usernameServiceStub{}
			handler := NewHTTPHandler(service, nil, provider, nil)
			req := httptest.NewRequest(http.MethodGet, "/users/auth-user-1/username", nil)
			req.SetPathValue("user_id", "auth-user-1")
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			response := httptest.NewRecorder()
			handler.GetUsername(response, req)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d", response.Code, tt.status)
			}
			if tt.status == http.StatusOK {
				if service.requestedID != "auth-user-1" || strings.TrimSpace(response.Body.String()) != `{"username":"mira"}` {
					t.Fatalf("lookup ID = %q, body = %s", service.requestedID, response.Body.String())
				}
			} else if service.requestedID != "" {
				t.Fatalf("unauthorized lookup for %q", service.requestedID)
			}
		})
	}
}
