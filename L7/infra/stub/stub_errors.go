package stub

import "errors"

var (
	ErrEventNotFound  = errors.New("event not found")
	ErrAlreadyRevoked = errors.New("invitation already revoked")
)
