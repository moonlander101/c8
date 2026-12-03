package domain

import "errors"

var (
	ErrUserCannotJoinChannel = errors.New("User cannot join channel")
	ErrNotMember             = errors.New("user is not a member of this server")
	ErrInvalidInput          = errors.New("invalid input")
	ErrUsernameTaken         = errors.New("chat username is already in use in this workspace")
	ErrCategoryNotFound      = errors.New("category not found")
	ErrCategoryNotInServer   = errors.New("category does not belong to this server")
	ErrChannelNotFound       = errors.New("channel not found")
	ErrChannelNotInServer    = errors.New("channel does not belong to this server")
	ErrMessageNotFound       = errors.New("message not found")
	ErrMessageNotInChannel   = errors.New("message does not belong to this channel")
	ErrUnsupportedFileType   = errors.New("unsupported file type: only png, jpg, gif and webp images are allowed")
	ErrMediaTooLarge         = errors.New("file exceeds the 25MB upload limit")
	ErrMediaNotFound         = errors.New("media file not found")
	ErrInvalidMedia          = errors.New("invalid media reference for image message")
)
