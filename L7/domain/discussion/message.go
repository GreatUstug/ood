package discussion

import (
	"L7/domain"
	"time"
)

// Message неизменяемо: поля задаются только при создании.
type Message struct {
	id        string
	authorID  domain.UserID
	eventID   domain.EventID
	text      string
	createdAt time.Time
}

func NewMessage(id string, authorID domain.UserID, eventID domain.EventID, text string, createdAt time.Time) Message {
	return Message{
		id:        id,
		authorID:  authorID,
		eventID:   eventID,
		text:      text,
		createdAt: createdAt,
	}
}

func (m Message) ID() string              { return m.id }
func (m Message) AuthorID() domain.UserID { return m.authorID }
func (m Message) EventID() domain.EventID { return m.eventID }
func (m Message) Text() string            { return m.text }
func (m Message) CreatedAt() time.Time    { return m.createdAt }
