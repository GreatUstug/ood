package invitation

import (
	"L7/domain"
	"time"
)

type Invitation struct {
	id             domain.InvitationID
	eventID        domain.EventID
	email          string
	status         domain.InvitationStatus
	acceptedUserID domain.UserID
	createdAt      time.Time
}

// NewInvitation / Время создается в конструкторе, так как не реализуется внешний клиент
func NewInvitation(id domain.InvitationID, eventID domain.EventID, email string) Invitation {
	return Invitation{
		id:        id,
		eventID:   eventID,
		email:     email,
		status:    StatusPending,
		createdAt: time.Now(),
	}
}

func (i Invitation) ID() domain.InvitationID {
	return i.id
}

func (i Invitation) EventID() domain.EventID {
	return i.eventID
}

func (i Invitation) Email() string {
	return i.email
}

// accepted
func (i Invitation) AcceptedUserID() domain.UserID { return i.acceptedUserID }

func (i Invitation) Status() domain.InvitationStatus {
	return i.status
}

func (i Invitation) Accept(userID domain.UserID) (Invitation, error) {
	if i.status == StatusAccepted {
		return i, ErrAlreadyAccepted
	}
	if i.status == StatusRevoked {
		return i, ErrAlreadyRevoked
	}
	i.status = StatusAccepted
	i.acceptedUserID = userID
	return i, nil
}

func (i Invitation) Revoke() (Invitation, error) {
	if i.status == StatusRevoked {
		return i, ErrAlreadyRevoked
	}
	i.status = StatusRevoked
	return i, nil
}
