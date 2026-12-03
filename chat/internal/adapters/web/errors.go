package web

import (
	"errors"
	"net/http"

	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

func writeJSON(w http.ResponseWriter, msg string, status int) {
	res := NewGenericResponse(msg, "", status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	w.Write(res.Response)
}

func writeError(w http.ResponseWriter, err error) {
	status := mapErrorToStatus(err)
	res := NewGenericResponse(err.Error(), "", status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	w.Write(res.Response)
}

func mapErrorToStatus(err error) int {
	switch {
	case isAuthError(err):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrUserCannotJoinChannel):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrNotMember):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrUsernameTaken):
		return http.StatusConflict
	case errors.Is(err, domain.ErrInvalidInput),
		errors.Is(err, domain.ErrCategoryNotInServer),
		errors.Is(err, domain.ErrChannelNotInServer),
		errors.Is(err, domain.ErrMessageNotInChannel),
		errors.Is(err, domain.ErrUnsupportedFileType),
		errors.Is(err, domain.ErrMediaTooLarge),
		errors.Is(err, domain.ErrInvalidMedia):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrMediaNotFound),
		errors.Is(err, domain.ErrCategoryNotFound),
		errors.Is(err, domain.ErrChannelNotFound),
		errors.Is(err, domain.ErrMessageNotFound):
		return http.StatusNotFound
	case errors.Is(err, ports.ErrRepositoryTransient),
		errors.Is(err, ports.ErrAuthUnavailable),
		errors.Is(err, ports.ErrWorkspaceUnavailable):
		return http.StatusServiceUnavailable
	case errors.Is(err, ports.ErrRepository),
		errors.Is(err, ports.ErrWorkspaceConfig):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

func isAuthError(err error) bool {
	return err == ports.ErrMissingAuthorization ||
		err == ports.ErrInvalidToken ||
		err == ports.ErrAuthFailed
}

var (
	ErrInvalidEventJSON = errors.New("invalid event JSON")
)
