package services

import (
	"L7/domain"
	"L7/domain/invitation"
)

// ParticipantIDs собирает снимок участников из принятых приглашений.
func ParticipantIDs(accepted []*invitation.Invitation) []domain.UserID {
	ids := make([]domain.UserID, 0, len(accepted))
	for _, inv := range accepted {
		ids = append(ids, inv.AcceptedUserID())
	}
	return ids
}
