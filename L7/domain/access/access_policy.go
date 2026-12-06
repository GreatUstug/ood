package access

import (
	"L7/domain"
	"L7/domain/invitation"
)

type EventRef struct {
	ID          domain.EventID
	OrganizerID domain.UserID
	State       domain.EventStatus
}

type Decision struct {
	Allow  bool
	Reason string
}

type GuestAccessPolicy struct{}

func NewGuestAccessPolicy() *GuestAccessPolicy {
	return &GuestAccessPolicy{}
}

func (p *GuestAccessPolicy) CanReadDiscussion(ref EventRef, inv *invitation.Invitation, currentUser domain.UserID) Decision {
	return p.checkAccess(ref, inv, true)
}

func (p *GuestAccessPolicy) CanPostMessage(ref EventRef, inv *invitation.Invitation, currentUser domain.UserID) Decision {
	return p.checkAccess(ref, inv, true)
}

func (p *GuestAccessPolicy) CanReadGiftList(ref EventRef, inv *invitation.Invitation, currentUser domain.UserID) Decision {
	return p.checkAccess(ref, inv, false)
}

func (p *GuestAccessPolicy) checkAccess(ref EventRef, inv *invitation.Invitation, isDiscussion bool) Decision {
	return Decision{}
}
