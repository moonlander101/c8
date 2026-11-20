package adapters

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

type storageStub struct{ err error }

func (s storageStub) UploadMedia(context.Context, string, []byte, string) (string, error) {
	return "uploaded-path", s.err
}
func (s storageStub) GetMedia(context.Context, string, string, int) (string, error) {
	return "signed-url", s.err
}

type storageResponseError struct{ status int }

func (e *storageResponseError) Error() string {
	return fmt.Sprintf("private storage detail, status %d", e.status)
}
func (e *storageResponseError) HTTPStatusCode() int { return e.status }

func TestMediaAdapterTranslation(t *testing.T) {
	tests := []struct {
		name            string
		cause, sentinel error
	}{
		{"timeout", context.DeadlineExceeded, domain.ErrMediaStoreTransient},
		{"canceled", context.Canceled, domain.ErrMediaStoreTransient},
		{"server failure", &storageResponseError{503}, domain.ErrMediaStoreTransient},
		{"rate limited", &storageResponseError{429}, domain.ErrMediaStoreTransient},
		{"credentials", &storageResponseError{403}, domain.ErrMediaStore},
		{"other failure", errors.New("private storage failure"), domain.ErrMediaStore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter := NewMediaStore(storageStub{err: tt.cause})
			for _, operation := range []func() (string, error){
				func() (string, error) {
					return adapter.UploadMedia(context.Background(), "bucket", []byte("image"), "name")
				},
				func() (string, error) { return adapter.GetMedia(context.Background(), "bucket", "path", 300) },
			} {
				_, got := operation()
				if !errors.Is(got, tt.sentinel) || !errors.Is(got, tt.cause) {
					t.Fatalf("classification or cause lost: %v", got)
				}
			}
		})
	}
	adapter := NewMediaStore(storageStub{})
	if path, err := adapter.UploadMedia(context.Background(), "bucket", nil, "name"); err != nil || path != "uploaded-path" {
		t.Fatalf("upload result changed: %q %v", path, err)
	}
	if url, err := adapter.GetMedia(context.Background(), "bucket", "path", 300); err != nil || url != "signed-url" {
		t.Fatalf("media URL changed: %q %v", url, err)
	}
}
