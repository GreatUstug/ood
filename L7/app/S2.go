package app

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"context"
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
func (s *AcceptInvitationService) Execute(ctx context.Context, invID domain.InvitationID) error {
	_, currentEmail := s.identity.CurrentUser(ctx)
	inv, err := s.invitations.FindByID(ctx, invID)
	if err != nil {
		return err
	}
	if inv == nil {
		return ErrNotFound
	}
	if inv.Email() != currentEmail {
		return ErrForbidden
	}
	ref, err := s.events.GetEventRef(ctx, inv.EventID())
	if err != nil {
		return err
	}
	if ref.State != access.StatusActive {
		return ErrEventCancelled
	}
	err = inv.Accept()
	if err != nil {
		return err
	}

	err = s.invitations.Save(ctx, inv)
	if err != nil {
		return err
	}

	acceptedInvs, _ := s.invitations.FindAcceptedByEvent(ctx, inv.EventID())

	var participantIDs []domain.UserID
	for _, a := range acceptedInvs {
		participantIDs = append(participantIDs, domain.UserID(a.Email())) // Упрощение для лабы
	}

	_ = s.publisher.Publish(ctx, inv.EventID(), participantIDs)

	return nil
}
