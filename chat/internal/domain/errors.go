package domain

import "errors"

var (
	ErrUserCannotJoinChannel = errors.New("User cannot join channel")
	ErrNotMember             = errors.New("user is not a member of this server")
)
