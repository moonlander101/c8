package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

func TestErrorResponses(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrWorkspaceNotFound, 404, "WORKSPACE_NOT_FOUND"},
		{domain.ErrMediaNotFound, 404, "MEDIA_NOT_FOUND"},
		{domain.ErrAccessDenied, 403, "ACCESS_DENIED"},
		{domain.ErrUnauthorized, 403, "UNAUTHORIZED"},
		{domain.ErrForbidden, 403, "FORBIDDEN"},
		{domain.ErrWorkspaceNotPublic, 403, "WORKSPACE_NOT_PUBLIC"},
		{domain.ErrMissingAuthorization, 401, "MISSING_AUTHORIZATION"},
		{domain.ErrTokenExpired, 401, "TOKEN_EXPIRED"},
		{domain.ErrUnexpectedSigning, 401, "UNEXPECTED_SIGNING_METHOD"},
		{domain.ErrInvalidClaims, 401, "INVALID_CLAIMS"},
		{domain.ErrInvalidToken, 401, "INVALID_TOKEN"},
		{domain.ErrAuthFailed, 401, "AUTH_FAILED"},
		{domain.ErrInvalidInput, 400, "INVALID_INPUT"},
		{domain.ErrUnsupportedFileType, 400, "UNSUPPORTED_FILE_TYPE"},
		{domain.ErrInvalidAccess, 400, "INVALID_ACCESS"},
		{domain.ErrInvalidIconURN, 400, "INVALID_ICON_URN"},
		{domain.ErrMemberExists, 400, "MEMBER_EXISTS"},
		{domain.ErrNameRequired, 400, "NAME_REQUIRED"},
		{domain.ErrIconMutuallyExclusive, 400, "ICON_MUTUALLY_EXCLUSIVE"},
		{domain.ErrIconRequired, 400, "ICON_REQUIRED"},
		{domain.ErrIconColorNeedsPreset, 400, "ICON_COLOR_REQUIRES_PRESET"},
		{domain.ErrRepositoryTransient, 503, "REPOSITORY_UNAVAILABLE"},
		{domain.ErrAuthUnavailable, 503, "AUTH_UNAVAILABLE"},
		{domain.ErrMediaStoreTransient, 503, "MEDIA_UNAVAILABLE"},
		{domain.ErrRepository, 500, "INTERNAL_SERVER_ERROR"},
		{domain.ErrInternal, 500, "INTERNAL_SERVER_ERROR"},
		{domain.ErrAuthProvider, 500, "INTERNAL_SERVER_ERROR"},
		{domain.ErrMediaStore, 500, "INTERNAL_SERVER_ERROR"},
		{errors.New("private database hostname"), 500, "INTERNAL_SERVER_ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			for _, wrapped := range []bool{false, true} {
				err := tt.err
				if wrapped {
					err = fmt.Errorf("private dependency detail: %w", err)
				}
				var logs bytes.Buffer
				logger := slog.New(slog.NewJSONHandler(&logs, nil))
				recorder := httptest.NewRecorder()
				writeError(recorder, context.Background(), err, logger)
				if recorder.Code != tt.status {
					t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
				}
				if got := recorder.Header().Get("Content-Type"); got != "application/json" {
					t.Fatalf("Content-Type = %q", got)
				}
				var response ErrorResponse
				if decodeErr := json.Unmarshal(recorder.Body.Bytes(), &response); decodeErr != nil {
					t.Fatal(decodeErr)
				}
				if response.Code != tt.code || response.Message == "" {
					t.Fatalf("response = %+v, want code %q and a message", response, tt.code)
				}
				if strings.Contains(recorder.Body.String(), "private dependency detail") || strings.Contains(recorder.Body.String(), "private database hostname") {
					t.Fatalf("response leaked error details: %s", recorder.Body.String())
				}
				if tt.status >= 500 {
					if strings.Count(strings.TrimSpace(logs.String()), "\n") != 0 || logs.Len() == 0 {
						t.Fatalf("expected one error log, got %q", logs.String())
					}
					if !strings.Contains(logs.String(), err.Error()) {
						t.Fatalf("log lost original error: %s", logs.String())
					}
				} else if logs.Len() != 0 {
					t.Fatalf("unexpected error log: %s", logs.String())
				}
			}
		})
	}
}

func TestDuplicateKeyDetailsArePrivate(t *testing.T) {
	err := fmt.Errorf("%w: E11000 workspace_members private_user_id value secret", domain.ErrMemberExists)
	wantStatus, wantCode := 400, "MEMBER_EXISTS"
	status, response := classifyError(err)
	if status != wantStatus || response.Code != wantCode || strings.Contains(response.Message, "E11000") || strings.Contains(response.Message, "secret") {
		t.Fatalf("duplicate error exposed details or changed status: %d %+v", status, response)
	}
}
