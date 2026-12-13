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

	allow := access.Decision{Allow: true}
	newDisc, err := disc.Post(msg, allow)
	require.NoError(t, err)

	messages, err := newDisc.Read(allow)
	require.NoError(t, err)
	assert.Len(t, messages, 1)
	assert.Equal(t, "Привет!", messages[0].Text)

	oldMessages, _ := disc.Read(allow)
	assert.Empty(t, oldMessages)
}

func TestDiscussion_Post_Denied(t *testing.T) {
	disc := NewDiscussion("event-1")
	msg := Message{ID: "msg-1", AuthorID: "user-1", EventID: "event-1", Text: "hi"}

	deny := access.Decision{Allow: false, Reason: "not accepted"}
	_, err := disc.Post(msg, deny)
	assert.ErrorIs(t, err, ErrAccessDenied)

	allow := access.Decision{Allow: true}
	messages, _ := disc.Read(allow)
	assert.Empty(t, messages)
}

func TestDiscussion_Post_WrongEvent(t *testing.T) {
	disc := NewDiscussion("event-1")
	msg := Message{ID: "msg-1", AuthorID: "user-1", EventID: "event-2", Text: "hi"}

	_, err := disc.Post(msg, access.Decision{Allow: true})
	assert.ErrorIs(t, err, ErrMsgNotBelongsEvent)
}

func TestDiscussion_Read_Denied(t *testing.T) {
	disc := NewDiscussion("event-1")
	_, err := disc.Read(access.Decision{Allow: false})
	assert.ErrorIs(t, err, ErrAccessDenied)
}
