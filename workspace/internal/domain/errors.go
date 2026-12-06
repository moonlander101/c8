package domain

import "errors"

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token")
	ErrTokenExpired         = errors.New("token expired")
	ErrInvalidClaims        = errors.New("invalid claims")
	ErrUnexpectedSigning    = errors.New("unexpected signing method")
	ErrAuthFailed           = errors.New("authentication failed")
	ErrAuthUnavailable      = errors.New("auth service unavailable")
	ErrAuthProvider         = errors.New("auth provider error")

	ErrRepository          = errors.New("repository error")
	ErrRepositoryTransient = errors.New("transient repository error")

	ErrMediaStore                 = errors.New("media store error")
	ErrMediaStoreTransient        = errors.New("media service unavailable")
	ErrChatUnavailable            = errors.New("chat service unavailable")
	ErrChatProvisioning           = errors.New("chat profile could not be provisioned")
	ErrChatInitializationRejected = errors.New("chat rejected workspace initialization")
	ErrJoinUnconfirmed            = errors.New("workspace join status could not be confirmed, retry the join")

	ErrInternal              = errors.New("internal server error")
	ErrWorkspaceNotFound     = errors.New("workspace not found")
	ErrWorkspaceNotPublic    = errors.New("workspace is not public")
	ErrAccessDenied          = errors.New("access denied: user is not a member of this workspace")
	ErrInvalidInput          = errors.New("invalid input")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrForbidden             = errors.New("forbidden")
	ErrUnsupportedFileType   = errors.New("unsupported file type: only png and jpg images are allowed")
	ErrInvalidAccess         = errors.New("access must be 'public' or 'private'")
	ErrInvalidIconURN        = errors.New("invalid icon_urn: must be one of the allowed preset icons")
	ErrMediaNotFound         = errors.New("media file not found")
	ErrMemberExists          = errors.New("member already exists in workspace")
	ErrNameRequired          = errors.New("name and owner_id are required")
	ErrIconMutuallyExclusive = errors.New("icon image and icon_urn are mutually exclusive")
	ErrIconRequired          = errors.New("either icon image or icon_urn is required")
	ErrIconColorNeedsPreset  = errors.New("icon background color requires a preset icon")
)
