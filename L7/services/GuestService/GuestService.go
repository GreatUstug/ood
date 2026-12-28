package GuestService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/invitation"
	"L7/services"
)

type GuestService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.GuestInvitations
}

func NewGuestService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.GuestInvitations,
) *GuestService {
	return &GuestService{
		events:      events,
		identity:    identity,
		invitations: invitations,
	}
}

func (s *GuestService) InviteGuest(eventID domain.EventID, email string) (*invitation.Invitation, error) {
	currentUserID, currentEmail := s.identity.CurrentUser()
	ref, err := s.events.GetEventRef(eventID)
	if err != nil {
		return nil, err
	}
	if currentUserID != ref.OrganizerID {
		return nil, services.ErrForbidden
	}
	if ref.State != access.EventActive {
		return nil, services.ErrEventCancelled
	}
	if email == currentEmail {
		return nil, services.ErrCannotInviteSelf
	}
	existing, err := s.invitations.FindByEventAndEmail(eventID, email)
	if err == nil && existing != nil {
		return existing, nil
	}
	newInv := invitation.NewInvitation(domain.InvitationID("inv-"+string(eventID)+"-"+email), eventID, email)

	if err = s.invitations.Save(&newInv); err != nil {
		return nil, err
	}

	return &newInv, nil
}
