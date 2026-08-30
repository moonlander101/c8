package domain

import "errors"

var (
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
)
