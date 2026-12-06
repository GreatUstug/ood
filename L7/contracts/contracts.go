package contracts

import (
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/domain/invitation"
	"context"
)

type InvitationRepo interface {
	Save(ctx context.Context, inv *invitation.Invitation) error
	FindByID(ctx context.Context, id domain.InvitationID) (*invitation.Invitation, error)
	FindByEventAndEmail(ctx context.Context, eventID domain.EventID, email string) (*invitation.Invitation, error)
	FindAcceptedByEvent(ctx context.Context, eventID domain.EventID) ([]*invitation.Invitation, error)
}

type DiscussionRepo interface {
	Save(ctx context.Context, disc *discussion.Discussion) error
	FindByEvent(ctx context.Context, eventID domain.EventID) (*discussion.Discussion, error)
}

type EventQueryService interface {
	GetEventRef(ctx context.Context, eventID domain.EventID) (access.EventRef, error)
}

type IdentityProvider interface {
	CurrentUser(ctx context.Context) (domain.UserID, string)
}

type ParticipantPublisher interface {
	Publish(ctx context.Context, eventID domain.EventID, participantIDs []domain.UserID) error
}
