package invitation

import (
	"L7/app"
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
)

type AcceptInvitationService struct {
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
) *AcceptInvitationService {
	return &AcceptInvitationService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		publisher:   publisher,
	}
}
func (s *AcceptInvitationService) Execute(invID domain.InvitationID) error {
	_, currentEmail := s.identity.CurrentUser()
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
	err = inv.Accept()
	if err != nil {
		return err
	}

	err = s.invitations.Save(inv)
	if err != nil {
		return err
	}

	acceptedInvs, _ := s.invitations.FindAcceptedByEvent(inv.EventID())

	var participantIDs []domain.UserID
	for _, a := range acceptedInvs {
		participantIDs = append(participantIDs, domain.UserID(a.Email())) // Упрощение для лабы
	}

	_ = s.publisher.Publish(inv.EventID(), participantIDs)

	return nil
}
