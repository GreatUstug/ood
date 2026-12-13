package stub

import (
	"L7/domain"
)

type ParticipantPublisher struct {
	PublishedSnapshots map[domain.EventID][]domain.UserID
}

func NewParticipantPublisher() *ParticipantPublisher {
	return &ParticipantPublisher{
		PublishedSnapshots: make(map[domain.EventID][]domain.UserID),
	}
}

func (p *ParticipantPublisher) Publish(eventID domain.EventID, participantIDs []domain.UserID) error {
	p.PublishedSnapshots[eventID] = participantIDs
	return nil
}
