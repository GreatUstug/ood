package invitation

import (
	"L7/domain"
	"time"
)

type Invitation struct {
	id        domain.InvitationID
	eventID   domain.EventID
	userID    domain.UserID
	email     string
	status    domain.InvitationStatus
	createdAt time.Time
}

// NewInvitation / Время создается в конструкторе, так как не реализуется внешний клиент
func NewInvitation(id domain.InvitationID, eventID domain.EventID, userId domain.UserID, email string) *Invitation {
	return &Invitation{
		id:        id,
		eventID:   eventID,
		userID:    userId,
		email:     email,
		status:    StatusPending,
		createdAt: time.Now(),
	}
}

func (i *Invitation) ID() domain.InvitationID {
	return i.id
}

func (i *Invitation) EventID() domain.EventID {
	return i.eventID
}

func (i *Invitation) Email() string {
	return i.email
}

func (i *Invitation) Status() domain.InvitationStatus {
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
