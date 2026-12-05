package mongo

import (
	"context"
	"errors"
	"fmt"

	"github.com/moonlander101/c8-chat/internal/ports"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var errOwnerProfileConflict = errors.New("owner profile insert conflicted")

func mapInfraError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case mongo.IsNetworkError(err),
		mongo.IsTimeout(err),
		errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, context.Canceled):
		return fmt.Errorf("%w: %w", ports.ErrRepositoryTransient, err)
	default:
		return fmt.Errorf("%w: %w", ports.ErrRepository, err)
	}
}
