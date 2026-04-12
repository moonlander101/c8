package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/moonlander101/c8-auth/internal/domain"
)

func writeJSON(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"message": msg})
}

func writeError(w http.ResponseWriter, err error) {
	status := mapErrorToStatus(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
}

func mapErrorToStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrTicketNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrTicketExpired),
		errors.Is(err, domain.ErrTicketClaimed):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidToken),
		errors.Is(err, domain.ErrUnexpectedSigning),
		errors.Is(err, domain.ErrInvalidClaims):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrUsernameExists),
		errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
