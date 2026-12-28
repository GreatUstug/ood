package services

import "errors"

var (
	ErrForbidden          = errors.New("forbidden: only organizer can perform this action")
	ErrEventCancelled     = errors.New("event is cancelled")
	ErrCannotInviteSelf   = errors.New("cannot invite yourself")
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrAccessDenied       = errors.New("access denied for discussion operation")
)
