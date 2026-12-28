package contracts

import (
	"L7/domain"
	"L7/domain/access"
)

type EventQueryService interface {
	GetEventRef(eventID domain.EventID) (access.EventRef, error)
}

type ParticipantPublisher interface {
	Publish(eventID domain.EventID, participantIDs []domain.UserID) error
}
