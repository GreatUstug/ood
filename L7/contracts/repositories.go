package contracts

import (
	"L7/domain"
	"L7/domain/discussion"
	"L7/domain/invitation"
)

type InvitationSaver interface {
	Save(inv *invitation.Invitation) error
}

type InvitationByID interface {
	FindByID(id domain.InvitationID) (*invitation.Invitation, error)
}

type InvitationByEmail interface {
	FindByEventAndEmail(eventID domain.EventID, email string) (*invitation.Invitation, error)
}

type AcceptedInvitations interface {
	FindAcceptedByEvent(eventID domain.EventID) ([]*invitation.Invitation, error)
}

// GuestInvitations — то, что нужно для приглашения гостя.
type GuestInvitations interface {
	InvitationByEmail
	InvitationSaver
}

// ParticipationInvitations — то, что нужно для принятия и отзыва.
type ParticipationInvitations interface {
	InvitationByID
	InvitationSaver
	AcceptedInvitations
}

type DiscussionReader interface {
	FindByEvent(eventID domain.EventID) (*discussion.Discussion, error)
}

type DiscussionWriter interface {
	GetOrCreate(eventID domain.EventID) (*discussion.Discussion, error)
	Save(disc *discussion.Discussion) error
}
