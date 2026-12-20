package RevokeService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/services"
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

// Разобраться. Можно ли прийти на отмененное мероприятие
// Разобраться с пользователями
// Именование отработать
func (s *RevokeInvitationService) Execute(invID domain.InvitationID) error {
	currUserID, _ := s.identity.CurrentUser()

	inv, err := s.invitations.FindByID(invID)
	if err != nil {
		return err
	}
	if inv == nil {
		return services.ErrNotFound
	}

	ref, err := s.events.GetEventRef(inv.EventID())
	if err != nil {
		return err
	}
	if currUserID != ref.OrganizerID {
		return services.ErrForbidden
	}
	if ref.State != access.StatusActive {
		return services.ErrEventCancelled
	}

	newInv, err := inv.Revoke()
	if err != nil {
		return err
	}

	if err := s.invitations.Save(&newInv); err != nil {
		return err
	}

	acceptedInvs, _ := s.invitations.FindAcceptedByEvent(newInv.EventID())
	var participantIDs []domain.UserID
	for _, a := range acceptedInvs {
		participantIDs = append(participantIDs, a.AcceptedUserID())
	}
	return s.publisher.Publish(newInv.EventID(), participantIDs)
}
