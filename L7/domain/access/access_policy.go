package access

import "L7/domain"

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
