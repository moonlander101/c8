package authclient

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestResponseErrorsPreserveMetadata(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body, code string
		legacy     bool
	}{
		{"expired", 401, `{"code":"TOKEN_EXPIRED","message":"token expired"}`, "TOKEN_EXPIRED", true},
		{"unavailable", 503, `{"code":"REPOSITORY_UNAVAILABLE","message":"repository unavailable"}`, "REPOSITORY_UNAVAILABLE", true},
		{"unknown code", 401, `{"code":"FUTURE_CODE","message":"future rejection"}`, "FUTURE_CODE", true},
		{"malformed error", 502, `<html>bad gateway</html>`, "", true},
		{"malformed success", 200, `{`, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			client := New(server.URL, "", "")
			_, err := client.ClaimTicket(context.Background(), "ticket")
			var detail *ClientError
			if !errors.As(err, &detail) {
				t.Fatalf("expected ClientError, got %v", err)
			}
			if detail.Operation != OperationClaimTicket || detail.StatusCode != tt.status || detail.Code != tt.code {
				t.Fatalf("metadata lost: %+v", detail)
			}
			if errors.Is(err, ErrAuthFailed) != tt.legacy {
				t.Fatalf("legacy classification changed: %v", err)
			}
			if tt.code != "" {
				var expected authClientError
				_ = json.Unmarshal([]byte(tt.body), &expected)
				if detail.Message != expected.Message {
					t.Fatalf("message lost: %+v", detail)
				}
			} else if detail.Cause == nil {
				t.Fatal("decoding cause lost")
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestTransportErrorPreservesCause(t *testing.T) {
	cause := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	client := New("http://auth.test", "", "")
	client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, cause })
	_, err := client.ClaimTicket(context.Background(), "ticket")
	var detail *ClientError
	if !errors.As(err, &detail) || detail.Operation != OperationClaimTicket || detail.StatusCode != 0 || !errors.Is(err, cause) {
		t.Fatalf("transport cause or metadata lost: %v", err)
	}
}

func TestLocalTokenErrors(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, wrongPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sign := func(key ed25519.PrivateKey, expiry int64) string {
		token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{"sub": "user-1", "exp": expiry})
		token.Header["kid"] = "test-key"
		value, signErr := token.SignedString(key)
		if signErr != nil {
			t.Fatal(signErr)
		}
		return "Bearer " + value
	}
	tests := []struct {
		name, header, code string
		legacy, cause      error
	}{
		{"missing", "", "MISSING_AUTHORIZATION", ErrMissingAuthorization, nil},
		{"malformed", "Bearer not-a-token", "INVALID_TOKEN", ErrInvalidToken, jwt.ErrTokenMalformed},
		{"expired", sign(private, time.Now().Add(-time.Hour).Unix()), "TOKEN_EXPIRED", ErrInvalidToken, jwt.ErrTokenExpired},
		{"bad signature", sign(wrongPrivate, time.Now().Add(time.Hour).Unix()), "INVALID_TOKEN", ErrAuthFailed, jwt.ErrTokenSignatureInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := New("http://unused.test", "", "")
			client.jwks.keys = map[string]ed25519.PublicKey{"test-key": public}
			client.jwks.fetchedAt = time.Now()
			_, got := client.VerifyToken(context.Background(), tt.header)
			var detail *ClientError
			if !errors.As(got, &detail) || detail.Operation != OperationVerifyToken || detail.StatusCode != 401 || detail.Code != tt.code {
				t.Fatalf("unexpected local error: %v", got)
			}
			if !errors.Is(got, tt.legacy) || (tt.cause != nil && !errors.Is(got, tt.cause)) {
				t.Fatalf("cause or compatibility lost: %v", got)
			}
		})
	}
}

func TestJWKSFailuresKeepTheirOperation(t *testing.T) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{"sub": "user"})
	token.Header["kid"] = "test-key"
	value, err := token.SignedString(private)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{401, 503, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"code":"INVALID_TOKEN","message":"upstream failure"}`))
			}))
			defer server.Close()
			_, got := New(server.URL, "", "").VerifyToken(context.Background(), "Bearer "+value)
			var detail *ClientError
			if !errors.As(got, &detail) || detail.Operation != OperationFetchJWKS || detail.StatusCode != status {
				t.Fatalf("JWKS failure confused with token rejection: %v", got)
			}
		})
	}
}

func TestEmptySuccessResponsesAreErrors(t *testing.T) {
	for _, body := range []string{`{}`, `null`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) }))
			defer server.Close()
			client := New(server.URL, "client", "secret")
			_, err := client.ClaimTicket(context.Background(), "ticket")
			var detail *ClientError
			if !errors.As(err, &detail) || detail.StatusCode != 200 {
				t.Fatalf("empty success accepted: %v", err)
			}
			_, err = client.loginServiceAccount(context.Background())
			if !errors.As(err, &detail) || detail.Operation != OperationLoginServiceAccount {
				t.Fatalf("empty login accepted: %v", err)
			}
		})
	}
}

func TestMissingConfigCompatibility(t *testing.T) {
	_, err := New("http://unused.test", "", "").loginServiceAccount(context.Background())
	if !errors.Is(err, ErrConfigMissing) {
		t.Fatalf("configuration sentinel lost: %v", err)
	}
}
