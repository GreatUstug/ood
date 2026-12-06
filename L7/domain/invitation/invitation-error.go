package invitation

import "errors"

var (
	ErrAlreadyAccepted = errors.New("invitation already accepted")
	ErrAlreadyRevoked  = errors.New("invitation already revoked")
)
