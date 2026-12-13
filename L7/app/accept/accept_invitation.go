package accept

import (
	"L7/app"
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
)

type InvitationService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.InvitationRepo
	publisher   contracts.ParticipantPublisher
}

func NewAcceptInvitationService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationRepo,
	publisher contracts.ParticipantPublisher,
) *InvitationService {
	return &InvitationService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		publisher:   publisher,
	}
}
func (s *InvitationService) Execute(invID domain.InvitationID) error {
	currUserID, currentEmail := s.identity.CurrentUser()
	inv, err := s.invitations.FindByID(invID)
	if err != nil {
		return err
	}
	if inv == nil {
		return app.ErrNotFound
	}
	if inv.Email() != currentEmail {
		return app.ErrForbidden
	}
	ref, err := s.events.GetEventRef(inv.EventID())
	if err != nil {
		return err
	}
	if ref.State != access.StatusActive {
		return app.ErrEventCancelled
	}
	newInv, err := inv.Accept(currUserID)
	if err != nil {
		return err
	}

	if err = s.invitations.Save(&newInv); err != nil {
		return err
	}

	acceptedInvs, _ := s.invitations.FindAcceptedByEvent(newInv.EventID())

	var participantIDs []domain.UserID
	for _, a := range acceptedInvs {
		participantIDs = append(participantIDs, domain.UserID(a.Email()))
	}

	_ = s.publisher.Publish(newInv.EventID(), participantIDs)

	return nil
}
