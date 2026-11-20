package tokens

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/moonlander101/c8-auth/internal/domain"
)

func TestTokenErrorTranslation(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, wrongPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	provider := NewJWTProvider("secret", private, public, "test-key")
	sign := func(method jwt.SigningMethod, key any, exp any) string {
		value, signErr := jwt.NewWithClaims(method, jwt.MapClaims{"sub": "user", "exp": exp}).SignedString(key)
		if signErr != nil {
			t.Fatal(signErr)
		}
		return value
	}
	future := time.Now().Add(time.Hour).Unix()
	past := time.Now().Add(-time.Hour).Unix()
	tests := []struct {
		name, token     string
		service         bool
		sentinel, cause error
	}{
		{"malformed", "not-a-token", false, domain.ErrInvalidToken, jwt.ErrTokenMalformed},
		{"expired user", sign(jwt.SigningMethodHS256, []byte("secret"), past), false, domain.ErrTokenExpired, jwt.ErrTokenExpired},
		{"invalid user signature", sign(jwt.SigningMethodHS256, []byte("wrong"), future), false, domain.ErrInvalidToken, jwt.ErrTokenSignatureInvalid},
		{"expired untrusted user", sign(jwt.SigningMethodHS256, []byte("wrong"), past), false, domain.ErrInvalidToken, jwt.ErrTokenSignatureInvalid},
		{"wrong user method", sign(jwt.SigningMethodEdDSA, private, future), false, domain.ErrUnexpectedSigning, domain.ErrUnexpectedSigning},
		{"invalid claims", sign(jwt.SigningMethodHS256, []byte("secret"), "tomorrow"), false, domain.ErrInvalidClaims, jwt.ErrTokenInvalidClaims},
		{"expired service", sign(jwt.SigningMethodEdDSA, private, past), true, domain.ErrTokenExpired, jwt.ErrTokenExpired},
		{"invalid service signature", sign(jwt.SigningMethodEdDSA, wrongPrivate, future), true, domain.ErrInvalidToken, jwt.ErrTokenSignatureInvalid},
		{"wrong service method", sign(jwt.SigningMethodHS256, []byte("secret"), future), true, domain.ErrUnexpectedSigning, domain.ErrUnexpectedSigning},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got error
			if tt.service {
				_, got = provider.ValidateServiceAccountToken(tt.token)
			} else {
				_, got = provider.ValidateToken(tt.token)
			}
			if !errors.Is(got, tt.sentinel) || !errors.Is(got, tt.cause) {
				t.Fatalf("classification or cause lost: %v", got)
			}
		})
	}
}
