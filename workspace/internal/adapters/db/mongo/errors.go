package mongo

import (
	"context"
	"errors"
	"fmt"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func classifyInfraErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case mongo.IsNetworkError(err), mongo.IsTimeout(err),
		errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return fmt.Errorf("%w: %w", domain.ErrRepositoryTransient, err)
	default:
		return fmt.Errorf("%w: %w", domain.ErrRepository, err)
	}
}
