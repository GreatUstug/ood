package invitation

import (
	"time"
)

type InvitationID string
type EventID string
type UserID string

type Invitation struct {
	id        InvitationID
	eventID   EventID
	email     string
	status    InvitationStatus
	createdAt time.Time
}

// NewInvitation / Время создается в конструкторе, так как не реализуется внешний клиент
func NewInvitation(id InvitationID, eventID EventID, email string) *Invitation {
	return &Invitation{
		id:        id,
		eventID:   eventID,
		email:     email,
		status:    StatusPending,
		createdAt: time.Now(),
	}
}

func (i *Invitation) ID() InvitationID {
	return i.id
}

func (i *Invitation) EventID() EventID {
	return i.eventID
}

func (i *Invitation) Email() string {
	return i.email
}

func (i *Invitation) Status() InvitationStatus {
	return i.status
}

func (i *Invitation) Accept() error {
	if i.status == StatusAccepted {
		return ErrAlreadyAccepted
	}
	if i.status == StatusRevoked {
		return ErrAlreadyRevoked
	}
	i.status = StatusAccepted
	return nil
}

func (i *Invitation) Revoke() error {
	if i.status == StatusRevoked {
		return ErrAlreadyRevoked
	}
	i.status = StatusRevoked
	return nil
}
