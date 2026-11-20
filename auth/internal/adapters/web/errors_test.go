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

	"github.com/moonlander101/c8-auth/internal/domain"
)

func TestErrorResponses(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrTicketNotFound, 404, "TICKET_NOT_FOUND"},
		{domain.ErrTicketExpired, 400, "TICKET_EXPIRED"},
		{domain.ErrTicketClaimed, 400, "TICKET_CLAIMED"},
		{domain.ErrInvalidInput, 400, "INVALID_INPUT"},
		{domain.ErrMissingAuthorization, 401, "MISSING_AUTHORIZATION"},
		{domain.ErrTokenExpired, 401, "TOKEN_EXPIRED"},
		{domain.ErrUnexpectedSigning, 401, "UNEXPECTED_SIGNING_METHOD"},
		{domain.ErrInvalidClaims, 401, "INVALID_CLAIMS"},
		{domain.ErrInvalidToken, 401, "INVALID_TOKEN"},
		{domain.ErrInvalidCredentials, 401, "INVALID_CREDENTIALS"},
		{domain.ErrUsernameExists, 409, "USERNAME_EXISTS"},
		{domain.ErrClientIDExists, 409, "CLIENT_ID_EXISTS"},
		{domain.ErrRepositoryTransient, 503, "REPOSITORY_UNAVAILABLE"},
		{domain.ErrRepository, 500, "INTERNAL_SERVER_ERROR"},
		{domain.ErrInternal, 500, "INTERNAL_SERVER_ERROR"},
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
	err := fmt.Errorf("%w: E11000 users index private_username value secret", domain.ErrUsernameExists)
	wantStatus, wantCode := 409, "USERNAME_EXISTS"
	status, response := classifyError(err)
	if status != wantStatus || response.Code != wantCode || strings.Contains(response.Message, "E11000") || strings.Contains(response.Message, "secret") {
		t.Fatalf("duplicate error exposed details or changed status: %d %+v", status, response)
	}
}
