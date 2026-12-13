package discussion

import (
	"testing"
	"time"

	"L7/domain/access"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscussion_Post_Success(t *testing.T) {
	disc := NewDiscussion("event-1")
	msg := Message{
		ID:        "msg-1",
		AuthorID:  "user-1",
		EventID:   "event-1",
		Text:      "Привет!",
		CreatedAt: time.Now(),
	}

	allowDecision := access.Decision{Allow: true}

	err := disc.Post(msg, allowDecision)
	require.NoError(t, err)

	messages, err := disc.Read(allowDecision)
	require.NoError(t, err)
	assert.Len(t, messages, 1)
	assert.Equal(t, "Привет!", messages[0].Text)
}

func TestDiscussion_Post_Denied(t *testing.T) {
	disc := NewDiscussion("event-1")
	msg := Message{
		ID:        "msg-1",
		AuthorID:  "user-1",
		EventID:   "event-1",
		Text:      "Привет!",
		CreatedAt: time.Now(),
	}

	denyDecision := access.Decision{Allow: false, Reason: "not accepted"}

	err := disc.Post(msg, denyDecision)

	assert.ErrorIs(t, err, ErrAccessDenied)

	allowDecision := access.Decision{Allow: true}
	messages, _ := disc.Read(allowDecision)
	assert.Empty(t, messages, "Сообщение не должно добавляться при отказе в доступе")
}

func TestDiscussion_Post_WrongEvent(t *testing.T) {
	disc := NewDiscussion("event-1")

	msg := Message{
		ID:        "msg-1",
		AuthorID:  "user-1",
		EventID:   "event-2",
		Text:      "Привет!",
		CreatedAt: time.Now(),
	}

	err := disc.Post(msg, access.Decision{Allow: true})
	assert.Error(t, err, "Нельзя добавить в обсуждение сообщение от другого события")
}

func TestDiscussion_Read_Denied(t *testing.T) {
	disc := NewDiscussion("event-1")

	_, err := disc.Read(access.Decision{Allow: false})
	assert.ErrorIs(t, err, ErrAccessDenied)
}
