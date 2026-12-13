package revoke

import (
	"L7/app"
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
)

type RevokeInvitationService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.InvitationRepo
	publisher   contracts.ParticipantPublisher
}

func NewRevokeInvitationService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationRepo,
	publisher contracts.ParticipantPublisher,
) *RevokeInvitationService {
	return &RevokeInvitationService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		publisher:   publisher,
	}
}

func (s *RevokeInvitationService) Execute(invID domain.InvitationID) error {
	currUserID, _ := s.identity.CurrentUser()

	inv, err := s.invitations.FindByID(invID)
	if err != nil {
		return err
	}
	if inv == nil {
		return app.ErrNotFound
	}

	ref, err := s.events.GetEventRef(inv.EventID())
	if err != nil {
		return err
	}

	if currUserID != ref.OrganizerID {
		return app.ErrForbidden
	}

	if ref.State != access.StatusActive {
		return app.ErrEventCancelled
	}

	newInv, err := inv.Revoke()
	if err != nil {
		return err
	}

	err = s.invitations.Save(inv)
	if err != nil {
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
