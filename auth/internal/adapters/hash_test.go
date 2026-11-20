package adapters

import (
	"errors"
	"testing"

	"github.com/moonlander101/c8-auth/internal/domain"
)

func TestEmptyPasswordIsInvalidInput(t *testing.T) {
	_, err := NewPasswordHasher(DefaultParams).Hash("")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("empty password must be a domain validation error: %v", err)
	}
}
