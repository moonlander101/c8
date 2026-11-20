package adapters

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-workspace/internal/domain"
)

func TestAuthErrorTranslation(t *testing.T) {
	tests := []struct {
		name, operation string
		status          int
		code            string
		cause, sentinel error
	}{
		{"missing", authclient.OperationVerifyToken, 401, "MISSING_AUTHORIZATION", authclient.ErrMissingAuthorization, domain.ErrMissingAuthorization},
		{"expired", authclient.OperationVerifyToken, 401, "TOKEN_EXPIRED", authclient.ErrInvalidToken, domain.ErrTokenExpired},
		{"invalid", authclient.OperationVerifyToken, 401, "INVALID_TOKEN", authclient.ErrAuthFailed, domain.ErrInvalidToken},
		{"claims", authclient.OperationVerifyToken, 401, "INVALID_CLAIMS", authclient.ErrAuthFailed, domain.ErrInvalidClaims},
		{"signing", authclient.OperationVerifyToken, 401, "UNEXPECTED_SIGNING_METHOD", authclient.ErrAuthFailed, domain.ErrUnexpectedSigning},
		{"rejected", authclient.OperationVerifyToken, 401, "AUTH_FAILED", authclient.ErrAuthFailed, domain.ErrAuthFailed},
		{"unknown code", authclient.OperationVerifyToken, 401, "FUTURE_PRIVATE_CODE", authclient.ErrAuthFailed, domain.ErrAuthFailed},
		{"upstream outage", authclient.OperationVerifyToken, 503, "INVALID_TOKEN", authclient.ErrAuthFailed, domain.ErrAuthUnavailable},
		{"rate limited", authclient.OperationVerifyToken, 429, "", authclient.ErrAuthFailed, domain.ErrAuthUnavailable},
		{"timeout", authclient.OperationVerifyToken, 0, "", context.DeadlineExceeded, domain.ErrAuthUnavailable},
		{"connection refused", authclient.OperationVerifyToken, 0, "", &net.OpError{Op: "dial", Err: errors.New("refused")}, domain.ErrAuthUnavailable},
		{"response body timeout", authclient.OperationVerifyToken, 200, "", context.DeadlineExceeded, domain.ErrAuthUnavailable},
		{"response body canceled", authclient.OperationVerifyToken, 200, "", context.Canceled, domain.ErrAuthUnavailable},
		{"response body connection reset", authclient.OperationVerifyToken, 200, "", &net.OpError{Op: "read", Err: errors.New("connection reset")}, domain.ErrAuthUnavailable},
		{"response body transport truncation", authclient.OperationVerifyToken, 200, "", &net.OpError{Op: "read", Err: io.ErrUnexpectedEOF}, domain.ErrAuthUnavailable},
		{"rejection body timeout", authclient.OperationVerifyToken, 401, "INVALID_TOKEN", context.DeadlineExceeded, domain.ErrAuthUnavailable},
		{"connection closed before headers", authclient.OperationVerifyToken, 0, "", io.EOF, domain.ErrAuthUnavailable},
		{"empty response body", authclient.OperationVerifyToken, 200, "", io.EOF, domain.ErrAuthProvider},
		{"truncated JSON body", authclient.OperationVerifyToken, 200, "", io.ErrUnexpectedEOF, domain.ErrAuthProvider},
		{"malformed success", authclient.OperationVerifyToken, 200, "", errors.New("bad response"), domain.ErrAuthProvider},
		{"configuration", authclient.OperationLoginServiceAccount, 0, "", authclient.ErrConfigMissing, domain.ErrAuthProvider},
		{"JWKS rejected", authclient.OperationFetchJWKS, 401, "INVALID_TOKEN", authclient.ErrAuthFailed, domain.ErrAuthProvider},
		{"JWKS unavailable", authclient.OperationFetchJWKS, 503, "", authclient.ErrAuthFailed, domain.ErrAuthUnavailable},
		{"JWKS body timeout", authclient.OperationFetchJWKS, 200, "", context.DeadlineExceeded, domain.ErrAuthUnavailable},
	}
	if mapAuthClientError(nil) != nil {
		t.Fatal("nil error must remain nil")
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream := &authclient.ClientError{Operation: tt.operation, StatusCode: tt.status, Code: tt.code, Cause: tt.cause}
			got := mapAuthClientError(fmt.Errorf("auth adapter: %w", upstream))
			var detail *authclient.ClientError
			if !errors.Is(got, tt.sentinel) || !errors.Is(got, tt.cause) || !errors.As(got, &detail) || detail != upstream {
				t.Fatalf("classification or cause lost: %v", got)
			}
		})
	}
	for _, tt := range []struct{ source, target error }{
		{authclient.ErrMissingAuthorization, domain.ErrMissingAuthorization},
		{authclient.ErrInvalidToken, domain.ErrInvalidToken},
		{authclient.ErrAuthFailed, domain.ErrAuthFailed},
		{errors.New("unexpected failure"), domain.ErrAuthProvider},
	} {
		got := mapAuthClientError(tt.source)
		if !errors.Is(got, tt.source) || !errors.Is(got, tt.target) {
			t.Fatalf("legacy error translation failed: %v", got)
		}
	}
}
