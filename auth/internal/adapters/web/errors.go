package web

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/moonlander101/c8-auth/internal/domain"
)

func writeJSON(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"message": msg})
}

func writeInternalError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{
		"code":    "INTERNAL_SERVER_ERROR",
		"message": "internal server error",
	})
}

func writeError(w http.ResponseWriter, ctx context.Context, err error, logger *slog.Logger) {
	status := mapErrorToStatus(err)

	if status == http.StatusInternalServerError {
		logger.ErrorContext(ctx, "unhandled error", slog.Any("err", err))
		writeInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"code":    mapErrorToCode(err),
		"message": err.Error(),
	})
}

func mapErrorToStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrTicketNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrTicketExpired),
		errors.Is(err, domain.ErrTicketClaimed):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidToken),
		errors.Is(err, domain.ErrTokenExpired),
		errors.Is(err, domain.ErrUnexpectedSigning),
		errors.Is(err, domain.ErrInvalidClaims),
		errors.Is(err, domain.ErrMissingAuthHeader):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrUsernameExists),
		errors.Is(err, domain.ErrClientIDExists):
		return http.StatusConflict
	case errors.Is(err, domain.ErrRepositoryTransient):
		return http.StatusServiceUnavailable
	case errors.Is(err, domain.ErrRepository):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

func mapErrorToCode(err error) string {
	switch {
	case errors.Is(err, domain.ErrTicketNotFound):
		return "TICKET_NOT_FOUND"
	case errors.Is(err, domain.ErrTicketExpired):
		return "TICKET_EXPIRED"
	case errors.Is(err, domain.ErrTicketClaimed):
		return "TICKET_CLAIMED"
	case errors.Is(err, domain.ErrInvalidToken):
		return "INVALID_TOKEN"
	case errors.Is(err, domain.ErrTokenExpired):
		return "TOKEN_EXPIRED"
	case errors.Is(err, domain.ErrUnexpectedSigning):
		return "UNEXPECTED_SIGNING_METHOD"
	case errors.Is(err, domain.ErrInvalidClaims):
		return "INVALID_CLAIMS"
	case errors.Is(err, domain.ErrMissingAuthHeader):
		return "MISSING_AUTHORIZATION"
	case errors.Is(err, domain.ErrUsernameExists):
		return "USERNAME_EXISTS"
	case errors.Is(err, domain.ErrClientIDExists):
		return "CLIENT_ID_EXISTS"
	case errors.Is(err, domain.ErrInvalidCredentials):
		return "INVALID_CREDENTIALS"
	case errors.Is(err, domain.ErrRepositoryTransient):
		return "REPOSITORY_UNAVAILABLE"
	case errors.Is(err, domain.ErrRepository):
		return "REPOSITORY_ERROR"
	default:
		return "INTERNAL_SERVER_ERROR"
	}
}
