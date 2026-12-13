package discussion

import "errors"

var (
	ErrAccessDenied       = errors.New("access denied for discussion operation")
	ErrEmptyMessage       = errors.New("message text cannot be empty")
	ErrMsgNotBelongsEvent = errors.New("message belongs to another event")
)
