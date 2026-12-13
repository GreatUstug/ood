package contracts

import (
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/domain/invitation"
)

type InvitationRepo interface {
	Save(inv *invitation.Invitation) error
	FindByID(id domain.InvitationID) (*invitation.Invitation, error)
	FindByEventAndEmail(eventID domain.EventID, email string) (*invitation.Invitation, error)
	FindAcceptedByEvent(eventID domain.EventID) ([]*invitation.Invitation, error)
}

type DiscussionRepo interface {
	Save(disc *discussion.Discussion) error
	FindByEvent(eventID domain.EventID) (*discussion.Discussion, error)
	GetOrCreate(eventID domain.EventID) (*discussion.Discussion, error)
}

type EventQueryService interface {
	GetEventRef(eventID domain.EventID) (access.EventRef, error)
}

type IdentityProvider interface {
	SetCurrUser(id domain.UserID, email string)
	CurrentUser() (domain.UserID, string)
}

type ParticipantPublisher interface {
	Publish(eventID domain.EventID, participantIDs []domain.UserID) error
}
