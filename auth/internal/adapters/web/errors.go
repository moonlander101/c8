package web

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/moonlander101/c8-auth/internal/domain"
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
		{domain.ErrTicketNotFound, http.StatusNotFound, "TICKET_NOT_FOUND"},
		{domain.ErrUserNotFound, http.StatusNotFound, "USER_NOT_FOUND"},
		{domain.ErrTicketExpired, http.StatusBadRequest, "TICKET_EXPIRED"},
		{domain.ErrTicketClaimed, http.StatusBadRequest, "TICKET_CLAIMED"},
		{domain.ErrInvalidInput, http.StatusBadRequest, "INVALID_INPUT"},
		{domain.ErrMissingAuthorization, http.StatusUnauthorized, "MISSING_AUTHORIZATION"},
		{domain.ErrTokenExpired, http.StatusUnauthorized, "TOKEN_EXPIRED"},
		{domain.ErrUnexpectedSigning, http.StatusUnauthorized, "UNEXPECTED_SIGNING_METHOD"},
		{domain.ErrInvalidClaims, http.StatusUnauthorized, "INVALID_CLAIMS"},
		{domain.ErrInvalidToken, http.StatusUnauthorized, "INVALID_TOKEN"},
		{domain.ErrInvalidCredentials, http.StatusUnauthorized, "INVALID_CREDENTIALS"},
		{domain.ErrUsernameExists, http.StatusConflict, "USERNAME_EXISTS"},
		{domain.ErrClientIDExists, http.StatusConflict, "CLIENT_ID_EXISTS"},
		{domain.ErrRepositoryTransient, http.StatusServiceUnavailable, "REPOSITORY_UNAVAILABLE"},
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

func writeInternalError(w http.ResponseWriter) {
	status, response := classifyError(domain.ErrInternal)
	writeErrorResponse(w, status, response)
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
