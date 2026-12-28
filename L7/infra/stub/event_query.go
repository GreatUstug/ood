package stub

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
)

type EventQuery struct {
	events map[domain.EventID]access.EventRef
}

func NewEventQuery() *EventQuery {
	return &EventQuery{events: make(map[domain.EventID]access.EventRef)}
}

func (q *EventQuery) AddEvent(ref access.EventRef) {
	q.events[ref.ID] = ref
}

func (q *EventQuery) GetEventRef(eventID domain.EventID) (access.EventRef, error) {
	ref, ok := q.events[eventID]
	if !ok {
		return access.EventRef{}, contracts.ErrEventNotFound
	}
	return ref, nil
}
