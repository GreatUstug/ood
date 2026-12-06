package invitation

import "L7/domain"

const (
	StatusPending domain.InvitationStatus = iota
	StatusAccepted
	StatusRevoked
)
