package adapters

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-chat/internal/ports"
)

func TestMapAuthClientError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want error
	}{
		{
			name: "signing key outage",
			err: &authclient.ClientError{
				Operation: authclient.OperationFetchJWKS, StatusCode: http.StatusServiceUnavailable, Cause: authclient.ErrAuthFailed,
			},
			want: ports.ErrAuthUnavailable,
		},
		{
			name: "signing key request timeout",
			err:  &authclient.ClientError{Operation: authclient.OperationFetchJWKS, Cause: context.DeadlineExceeded},
			want: ports.ErrAuthUnavailable,
		},
		{
			name: "rejected token",
			err: &authclient.ClientError{
				Operation: authclient.OperationVerifyToken, StatusCode: http.StatusUnauthorized, Cause: authclient.ErrAuthFailed,
			},
			want: ports.ErrAuthFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mapAuthClientError(tt.err); got != tt.want {
				t.Fatalf("mapAuthClientError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMapAuthPrincipal(t *testing.T) {
	scopes := []string{"chat:users:create"}
	tests := []struct {
		name      string
		principal authclient.Principal
		want      ports.AuthPrincipal
		wantErr   error
	}{
		{
			name:      "user",
			principal: authclient.Principal{Subject: "user-1", Type: authclient.PrincipalTypeUser},
			want:      ports.AuthPrincipal{ID: "user-1", Type: ports.AuthPrincipalTypeUser},
		},
		{
			name:      "service account with scopes",
			principal: authclient.Principal{Subject: "auth-service", Type: authclient.PrincipalTypeServiceAccount, Scopes: scopes},
			want:      ports.AuthPrincipal{ID: "auth-service", Type: ports.AuthPrincipalTypeServiceAccount, Scopes: scopes},
		},
		{
			name:      "unknown type",
			principal: authclient.Principal{Subject: "unknown", Type: "unknown"},
			wantErr:   ports.ErrInvalidToken,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mapAuthPrincipal(tt.principal)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("mapAuthPrincipal() error = %v, want %v", err, tt.wantErr)
			}
			if got.ID != tt.want.ID || got.Type != tt.want.Type || !slices.Equal(got.Scopes, tt.want.Scopes) {
				t.Fatalf("mapAuthPrincipal() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
