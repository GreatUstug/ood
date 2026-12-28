package access

import (
	"L7/domain"
	"L7/domain/invitation"
)

type EventRef struct {
	ID          domain.EventID
	OrganizerID domain.UserID
	State       domain.EventState
}

type Decision struct {
	Allow  bool
	Reason string
}

type GuestAccessPolicy struct{}

func NewGuestAccessPolicy() *GuestAccessPolicy {
	return &GuestAccessPolicy{}
}

func (p *GuestAccessPolicy) CanReadDiscussion(ref EventRef, inv *invitation.Invitation, currUser domain.UserID, currEmail string) Decision {
	return p.checkAccess(ref, inv, currUser, currEmail, true)
}

func (p *GuestAccessPolicy) CanPostMessage(ref EventRef, inv *invitation.Invitation, currUser domain.UserID, currEmail string) Decision {
	return p.checkAccess(ref, inv, currUser, currEmail, true)
}

func (p *GuestAccessPolicy) CanReadGiftList(ref EventRef, inv *invitation.Invitation, currUser domain.UserID, currEmail string) Decision {
	return p.checkAccess(ref, inv, currUser, currEmail, false)
}

func (p *GuestAccessPolicy) checkAccess(ref EventRef, inv *invitation.Invitation, currUser domain.UserID, currEmail string, isDiscussion bool) Decision {
	if ref.State != EventActive {
		return Decision{Allow: false, Reason: "event is cancelled"}
	}

	if currUser == ref.OrganizerID {
		if isDiscussion {
			return Decision{Allow: false, Reason: "organizer cannot access discussion"}
		}
		return Decision{Allow: true}
	}

	if inv == nil {
		return Decision{Allow: false, Reason: "no invitation for current user"}
	}

	if inv.EventID() != ref.ID {
		return Decision{Allow: false, Reason: "inv belongs to another event"}
	}

	if inv.Status() != invitation.StatusAccepted {
		return Decision{Allow: false, Reason: "inv is not accepted"}
	}

	if inv.Email() != currEmail {
		return Decision{Allow: false, Reason: "inv belongs to another user"}
	}
	return Decision{Allow: true}
}
