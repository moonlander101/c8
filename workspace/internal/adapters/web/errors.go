package web

import (
	"errors"
	"net/http"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

func writeJSON(w http.ResponseWriter, msg string, status int) {
	res := NewGenericResponse(msg, status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	w.Write(res.Response)
}

func writeError(w http.ResponseWriter, err error) {
	status := mapErrorToStatus(err)
	res := NewGenericResponse(err.Error(), status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	w.Write(res.Response)
}

func mapErrorToStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrWorkspaceNotFound),
		errors.Is(err, domain.ErrMediaNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrAccessDenied),
		errors.Is(err, domain.ErrUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrInvalidInput),
		errors.Is(err, domain.ErrUnsupportedFileType),
		errors.Is(err, domain.ErrInvalidAccess),
		errors.Is(err, domain.ErrInvalidIconURN),
		errors.Is(err, domain.ErrMemberExists),
		errors.Is(err, domain.ErrNameRequired),
		errors.Is(err, domain.ErrIconMutuallyExclusive),
		errors.Is(err, domain.ErrIconRequired):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
