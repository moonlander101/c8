package web

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func classifyError(err error) (int, ErrorResponse) {
	mappings := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrWorkspaceNotFound, http.StatusNotFound, "WORKSPACE_NOT_FOUND"},
		{domain.ErrMediaNotFound, http.StatusNotFound, "MEDIA_NOT_FOUND"},
		{domain.ErrAccessDenied, http.StatusForbidden, "ACCESS_DENIED"},
		{domain.ErrUnauthorized, http.StatusForbidden, "UNAUTHORIZED"},
		{domain.ErrForbidden, http.StatusForbidden, "FORBIDDEN"},
		{domain.ErrWorkspaceNotPublic, http.StatusForbidden, "WORKSPACE_NOT_PUBLIC"},
		{domain.ErrMissingAuthorization, http.StatusUnauthorized, "MISSING_AUTHORIZATION"},
		{domain.ErrTokenExpired, http.StatusUnauthorized, "TOKEN_EXPIRED"},
		{domain.ErrUnexpectedSigning, http.StatusUnauthorized, "UNEXPECTED_SIGNING_METHOD"},
		{domain.ErrInvalidClaims, http.StatusUnauthorized, "INVALID_CLAIMS"},
		{domain.ErrInvalidToken, http.StatusUnauthorized, "INVALID_TOKEN"},
		{domain.ErrAuthFailed, http.StatusUnauthorized, "AUTH_FAILED"},
		{domain.ErrInvalidInput, http.StatusBadRequest, "INVALID_INPUT"},
		{domain.ErrUnsupportedFileType, http.StatusBadRequest, "UNSUPPORTED_FILE_TYPE"},
		{domain.ErrInvalidAccess, http.StatusBadRequest, "INVALID_ACCESS"},
		{domain.ErrInvalidIconURN, http.StatusBadRequest, "INVALID_ICON_URN"},
		{domain.ErrMemberExists, http.StatusBadRequest, "MEMBER_EXISTS"},
		{domain.ErrJoinUnconfirmed, http.StatusServiceUnavailable, "JOIN_UNCONFIRMED"},
		{domain.ErrChatUnavailable, http.StatusServiceUnavailable, "CHAT_UNAVAILABLE"},
		{domain.ErrNameRequired, http.StatusBadRequest, "NAME_REQUIRED"},
		{domain.ErrIconMutuallyExclusive, http.StatusBadRequest, "ICON_MUTUALLY_EXCLUSIVE"},
		{domain.ErrIconRequired, http.StatusBadRequest, "ICON_REQUIRED"},
		{domain.ErrIconColorNeedsPreset, http.StatusBadRequest, "ICON_COLOR_REQUIRES_PRESET"},
		{domain.ErrRepositoryTransient, http.StatusServiceUnavailable, "REPOSITORY_UNAVAILABLE"},
		{domain.ErrAuthUnavailable, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE"},
		{domain.ErrMediaStoreTransient, http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE"},
	}
	for _, mapping := range mappings {
		if errors.Is(err, mapping.err) {
			return mapping.status, ErrorResponse{Code: mapping.code, Message: mapping.err.Error()}
		}
	}
	return http.StatusInternalServerError, ErrorResponse{Code: "INTERNAL_SERVER_ERROR", Message: domain.ErrInternal.Error()}
}

func writeErrorResponse(w http.ResponseWriter, status int, response ErrorResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response)
}

func writeError(w http.ResponseWriter, ctx context.Context, err error, logger *slog.Logger) {
	status, response := classifyError(err)
	if status >= http.StatusInternalServerError {
		if logger == nil {
			logger = slog.Default()
		}
		logger.ErrorContext(ctx, "request failed", slog.String("code", response.Code), slog.Any("err", err))
	}
	writeErrorResponse(w, status, response)
}

func writeJSON(w http.ResponseWriter, msg string, status int) {
	res := NewGenericResponse(msg, "", status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	_, _ = w.Write(res.Response)
}
