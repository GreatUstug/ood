package invitation

type InvitationStatus int

const (
	StatusPending InvitationStatus = iota
	StatusAccepted
	StatusRevoked
)
