package discussion

import (
	"L7/domain"
	"L7/domain/access"
	"slices"
)

type Discussion struct {
	eventID  domain.EventID
	messages []Message
}

func NewDiscussion(eventID domain.EventID) Discussion {
	return Discussion{eventID: eventID}
}

func (d Discussion) EventID() domain.EventID {
	return d.eventID
}

// todo: почему все-таки копирование
// Post возвращает новое обсуждение, исходное не меняется.
func (d Discussion) Post(msg Message, decision access.Decision) (Discussion, error) {
	if !decision.Allow {
		return d, ErrAccessDenied
	}
	if msg.Text() == "" {
		return d, ErrEmptyMessage
	}
	if msg.EventID() != d.eventID {
		return d, ErrMsgNotBelongsEvent
	}

	return Discussion{
		eventID:  d.eventID,
		messages: slices.Concat(d.messages, []Message{msg}),
	}, nil
}

func (d Discussion) Read(decision access.Decision) ([]Message, error) {
	if !decision.Allow {
		return nil, ErrAccessDenied
	}
	return slices.Clone(d.messages), nil
}
