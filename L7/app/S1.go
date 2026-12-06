package app

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/invitation"
	"context"
	"errors"
)

var (
	ErrForbidden        = errors.New("forbidden: only organizer can perform this action")
	ErrEventCancelled   = errors.New("event is cancelled")
	ErrCannotInviteSelf = errors.New("cannot invite yourself")
)

type InviteGuestService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.InvitationRepo
}

func NewInviteGuestService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationRepo,
) *InviteGuestService {
	return &InviteGuestService{
		events:      events,
		identity:    identity,
		invitations: invitations,
	}
}

func (s *InviteGuestService) Execute(ctx context.Context, eventID domain.EventID, email string) (*invitation.Invitation, error) {
	currentUserID, currentEmail := s.identity.CurrentUser(ctx)
	ref, err := s.events.GetEventRef(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if currentUserID != ref.OrganizerID {
		return nil, ErrForbidden
	}
	if ref.State != access.StatusActive {
		return nil, ErrEventCancelled
	}
	if email == currentEmail {
		return nil, ErrCannotInviteSelf
	}
	existing, err := s.invitations.FindByEventAndEmail(ctx, eventID, email)
	if err == nil && existing != nil {
		return existing, nil
	}
	newInv := invitation.NewInvitation(domain.InvitationID("inv-"+email), eventID, email)

	err = s.invitations.Save(ctx, &newInv)
	if err != nil {
		return nil, err
	}

	return &newInv, nil
}
