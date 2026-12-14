package GuestService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/invitation"
	"L7/services"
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

func (s *InviteGuestService) Execute(eventID domain.EventID, email string) (*invitation.Invitation, error) {
	currentUserID, currentEmail := s.identity.CurrentUser()
	ref, err := s.events.GetEventRef(eventID)
	if err != nil {
		return nil, err
	}
	if currentUserID != ref.OrganizerID {
		return nil, services.ErrForbidden
	}
	if ref.State != access.StatusActive {
		return nil, services.ErrEventCancelled
	}
	if email == currentEmail {
		return nil, services.ErrCannotInviteSelf
	}
	existing, err := s.invitations.FindByEventAndEmail(eventID, email)
	if err == nil && existing != nil {
		return existing, nil
	}
	newInv := invitation.NewInvitation(domain.InvitationID("inv-"+email), eventID, email)

	if err = s.invitations.Save(&newInv); err != nil {
		return nil, err
	}

	return &newInv, nil
}
