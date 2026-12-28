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
	invitations contracts.InvitationRepo
	publisher   contracts.ParticipantPublisher
}

func NewRevokeService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationRepo,
	publisher contracts.ParticipantPublisher,
) *RevokeService {
	return &RevokeService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		publisher:   publisher,
	}
}

// todo: Разобраться. Можно ли прийти на отмененное мероприятие
// todo: Разобраться с пользователями
// todo: Именование отработать
func (s *RevokeService) RevokeInvitation(invID domain.InvitationID) error {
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
	if ref.Status != access.StatusActive {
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
