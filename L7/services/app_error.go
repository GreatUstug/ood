package services

import "errors"

var (
	ErrForbidden        = errors.New("forbidden: only organizer can perform this action")
	ErrEventCancelled   = errors.New("event is cancelled")
	ErrCannotInviteSelf = errors.New("cannot invite yourself")
	ErrNotFound         = errors.New("invitation not found")
	ErrAccessDenied     = errors.New("access denied for discussion operation")
	ErrEventNotFound    = errors.New("event not found")
)
