package RevokeService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/services"
)

type RevokeService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.ParticipationInvitations
	publisher   contracts.ParticipantPublisher
}

func NewRevokeService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.ParticipationInvitations,
	publisher contracts.ParticipantPublisher,
) *RevokeService {
	return &RevokeService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		publisher:   publisher,
	}
}

func (s *RevokeService) RevokeInvitation(invID domain.InvitationID) error {
	currUserID, _ := s.identity.CurrentUser()

	inv, err := s.invitations.FindByID(invID)
	if err != nil {
		return err
	}
	if inv == nil {
		return services.ErrInvitationNotFound
	}

	ref, err := s.events.GetEventRef(inv.EventID())
	if err != nil {
		return err
	}
	if currUserID != ref.OrganizerID {
		return services.ErrForbidden
	}
	if ref.State != access.EventActive {
		return services.ErrEventCancelled
	}

	newInv, err := inv.Revoke()
	if err != nil {
		return err
	}

	if err := s.invitations.Save(&newInv); err != nil {
		return err
	}

	accepted, err := s.invitations.FindAcceptedByEvent(newInv.EventID())
	if err != nil {
		return err
	}

	return s.publisher.Publish(newInv.EventID(), services.ParticipantIDs(accepted))
}
