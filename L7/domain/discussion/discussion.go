package discussion

import (
	"L7/domain"
	"L7/domain/access"
	"time"
)

// incapsule fields of struct
type Message struct {
	ID        string
	AuthorID  domain.UserID
	EventID   domain.EventID
	Text      string
	CreatedAt time.Time
}

// todo: вариация ввиде обсуждения
type Discussion struct {
	eventID  domain.EventID
	messages []Message
}

func NewDiscussion(eventID domain.EventID) Discussion {
	return Discussion{
		eventID:  eventID,
		messages: make([]Message, 0),
	}
}

func (d Discussion) EventID() domain.EventID {
	return d.eventID
}

// убрать копирование
func (d Discussion) Post(msg Message, decision access.Decision) (Discussion, error) {
	if !decision.Allow {
		return d, ErrAccessDenied
	}
	if msg.Text == "" {
		return d, ErrEmptyMessage
	}
	if msg.EventID != d.eventID {
		return d, ErrMsgNotBelongsEvent
	}
	newMessages := make([]Message, len(d.messages)+1)
	copy(newMessages, d.messages)
	newMessages[len(d.messages)] = msg

	return Discussion{
		eventID:  d.eventID,
		messages: newMessages,
	}, nil
}

// доступ к рид ограничить
func (d Discussion) Read(decision access.Decision) ([]Message, error) {
	if !decision.Allow {
		return nil, ErrAccessDenied
	}
	result := make([]Message, len(d.messages))
	copy(result, d.messages)
	return result, nil
}
