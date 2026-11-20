package adapters

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

// MediaStore translates storage errors without coupling the shared S3 client to
// workspace's domain.
type MediaStore struct{ store ports.MediaPort }

func NewMediaStore(store ports.MediaPort) *MediaStore { return &MediaStore{store: store} }

func (m *MediaStore) UploadMedia(ctx context.Context, bucket string, data []byte, name string) (string, error) {
	path, err := m.store.UploadMedia(ctx, bucket, data, name)
	return path, classifyMediaError(err)
}

func (m *MediaStore) GetMedia(ctx context.Context, bucket, path string, expiresIn int) (string, error) {
	url, err := m.store.GetMedia(ctx, bucket, path, expiresIn)
	return url, classifyMediaError(err)
}

func classifyMediaError(err error) error {
	if err == nil {
		return nil
	}
	sentinel := domain.ErrMediaStore
	var response interface{ HTTPStatusCode() int }
	if isTransientTransportError(err) || (errors.As(err, &response) &&
		(response.HTTPStatusCode() >= http.StatusInternalServerError || response.HTTPStatusCode() == http.StatusTooManyRequests)) {
		sentinel = domain.ErrMediaStoreTransient
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}

func isTransientTransportError(err error) bool {
	var opErr *net.OpError
	var dnsErr *net.DNSError
	var netErr net.Error
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.As(err, &opErr) || errors.As(err, &dnsErr) ||
		(errors.As(err, &netErr) && netErr.Timeout())
}
