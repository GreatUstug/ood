package discussion

import (
	"L7/domain"
	"L7/domain/access"
	"time"
)

type Message struct {
	ID        string
	AuthorID  domain.UserID
	EventID   domain.EventID
	Text      string
	CreatedAt time.Time
}

type Discussion struct {
	eventID  domain.EventID
	messages []Message
}

func NewDiscussion(eventID domain.EventID) *Discussion {
	return &Discussion{
		eventID:  eventID,
		messages: make([]Message, 0),
	}
}

func (d *Discussion) EventID() domain.EventID {
	return d.eventID
}
func (d *Discussion) Post(msg Message, decision access.Decision) error {
	if !decision.Allow {
		return ErrAccessDenied
	}
	if msg.Text == "" {
		return ErrEmptyMessage
	}
	if msg.EventID != d.eventID {
		return ErrMsgNotBelongsEvent
	}
	d.messages = append(d.messages, msg)
	return nil
}

func (d *Discussion) Read(decision access.Decision) ([]Message, error) {
	if !decision.Allow {
		return nil, ErrAccessDenied
	}
	result := make([]Message, len(d.messages))
	copy(result, d.messages)
	return d.messages, nil
}
