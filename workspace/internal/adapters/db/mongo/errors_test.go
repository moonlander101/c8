package mongo

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestClassifyInfraErr(t *testing.T) {
	tests := []struct {
		name     string
		cause    error
		sentinel error
	}{
		{"deadline", context.DeadlineExceeded, domain.ErrRepositoryTransient},
		{"canceled", context.Canceled, domain.ErrRepositoryTransient},
		{"network", &mongo.CommandError{Labels: []string{"NetworkError"}, Message: "private network detail"}, domain.ErrRepositoryTransient},
		{"driver timeout", mongo.CommandError{Code: 50, Message: "private timeout detail"}, domain.ErrRepositoryTransient},
		{"other failure", errors.New("private database failure"), domain.ErrRepository},
	}
	if classifyInfraErr(nil) != nil {
		t.Fatal("nil error must remain nil")
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cause := fmt.Errorf("operation: %w", tt.cause)
			got := classifyInfraErr(cause)
			if !errors.Is(got, tt.sentinel) || !errors.Is(got, cause) {
				t.Fatalf("classification or original cause lost: %v", got)
			}
		})
	}
}
