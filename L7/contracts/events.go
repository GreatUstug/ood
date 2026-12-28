package contracts

import (
	"errors"

	"L7/domain"
	"L7/domain/access"
)

// ErrEventNotFound — часть контракта EventQueryService.
var ErrEventNotFound = errors.New("event not found")

type EventQueryService interface {
	GetEventRef(eventID domain.EventID) (access.EventRef, error)
}

type ParticipantPublisher interface {
	Publish(eventID domain.EventID, participantIDs []domain.UserID) error
}
