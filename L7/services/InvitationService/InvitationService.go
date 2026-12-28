package InvitationService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/services"
)

type InvitationService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.ParticipationInvitations
	publisher   contracts.ParticipantPublisher
}

func NewInvitationService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.ParticipationInvitations,
	publisher contracts.ParticipantPublisher,
) *InvitationService {
	return &InvitationService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		publisher:   publisher,
	}
}
func (s *InvitationService) AcceptInvite(invID domain.InvitationID) error {
	currUserID, currentEmail := s.identity.CurrentUser()
	inv, err := s.invitations.FindByID(invID)
	if err != nil {
		return err
	}
	if inv == nil {
		return services.ErrInvitationNotFound
	}
	if inv.Email() != currentEmail {
		return services.ErrForbidden
	}
	ref, err := s.events.GetEventRef(inv.EventID())
	if err != nil {
		return err
	}
	if ref.State != access.EventActive {
		return services.ErrEventCancelled
	}
	newInv, err := inv.Accept(currUserID)
	if err != nil {
		return err
	}

	if err = s.invitations.Save(&newInv); err != nil {
		return err
	}

	accepted, err := s.invitations.FindAcceptedByEvent(newInv.EventID())
	if err != nil {
		return err
	}

	return s.publisher.Publish(newInv.EventID(), services.ParticipantIDs(accepted))
}
