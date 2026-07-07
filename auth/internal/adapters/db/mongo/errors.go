package mongo

import (
	"context"
	"errors"
	"fmt"

	"github.com/moonlander101/c8-auth/internal/domain"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// classifyInfraErr translates a raw mongo driver error into a domain-level
// infrastructure sentinel, preserving the original via %w wrapping so that
// errors.Is matches the sentinel and the underlying driver error remains
// visible in logs. Duplicate-key errors are operation-specific and handled
// at each call site, not here.
func classifyInfraErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case mongo.IsNetworkError(err),
		mongo.IsTimeout(err),
		errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, context.Canceled):
		return fmt.Errorf("%w: %w", domain.ErrRepositoryTransient, err)
	default:
		return fmt.Errorf("%w: %w", domain.ErrRepository, err)
	}
}
