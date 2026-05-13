package web

import (
	"errors"
	"net/http"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

func writeJSON(w http.ResponseWriter, msg string, status int) {
	res := NewGenericResponse(msg, "", status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	w.Write(res.Response)
}

func writeError(w http.ResponseWriter, err error) {
	status := mapErrorToStatus(err)
	code := mapErrorToCode(err)
	message := err.Error()
	res := NewGenericResponse(message, code, status)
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
		errors.Is(err, domain.ErrUnauthorized),
		errors.Is(err, domain.ErrForbidden),
		errors.Is(err, domain.ErrWorkspaceNotPublic):
		return http.StatusForbidden
	case errors.Is(err, ports.ErrMissingAuthorization),
		errors.Is(err, ports.ErrInvalidToken),
		errors.Is(err, ports.ErrAuthFailed):
		return http.StatusUnauthorized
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

func mapErrorToCode(err error) string {
	switch {
	case errors.Is(err, domain.ErrWorkspaceNotFound):
		return "WORKSPACE_NOT_FOUND"
	case errors.Is(err, domain.ErrMediaNotFound):
		return "MEDIA_NOT_FOUND"
	case errors.Is(err, domain.ErrAccessDenied):
		return "ACCESS_DENIED"
	case errors.Is(err, domain.ErrUnauthorized):
		return "UNAUTHORIZED"
	case errors.Is(err, domain.ErrForbidden):
		return "FORBIDDEN"
	case errors.Is(err, domain.ErrWorkspaceNotPublic):
		return "WORKSPACE_NOT_PUBLIC"
	case errors.Is(err, ports.ErrMissingAuthorization):
		return "MISSING_AUTHORIZATION"
	case errors.Is(err, ports.ErrInvalidToken):
		return "INVALID_TOKEN"
	case errors.Is(err, ports.ErrAuthFailed):
		return "AUTH_FAILED"
	case errors.Is(err, domain.ErrInvalidInput):
		return "INVALID_INPUT"
	case errors.Is(err, domain.ErrUnsupportedFileType):
		return "UNSUPPORTED_FILE_TYPE"
	case errors.Is(err, domain.ErrInvalidAccess):
		return "INVALID_ACCESS"
	case errors.Is(err, domain.ErrInvalidIconURN):
		return "INVALID_ICON_URN"
	case errors.Is(err, domain.ErrMemberExists):
		return "MEMBER_EXISTS"
	case errors.Is(err, domain.ErrNameRequired):
		return "NAME_REQUIRED"
	case errors.Is(err, domain.ErrIconMutuallyExclusive):
		return "ICON_MUTUALLY_EXCLUSIVE"
	case errors.Is(err, domain.ErrIconRequired):
		return "ICON_REQUIRED"
	default:
		return "INTERNAL_SERVER_ERROR"
	}
}
