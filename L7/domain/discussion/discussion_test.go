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
	msg := NewMessage("msg-1", "user-1", "event-1", "Привет!", time.Now())

	allow := access.Decision{Allow: true}
	newDisc, err := disc.Post(msg, allow)
	require.NoError(t, err)

	messages, err := newDisc.Read(allow)
	require.NoError(t, err)
	assert.Len(t, messages, 1)
	assert.Equal(t, "Привет!", messages[0].Text())

	oldMessages, _ := disc.Read(allow)
	assert.Empty(t, oldMessages)
}

func TestDiscussion_Post_Denied(t *testing.T) {
	disc := NewDiscussion("event-1")
	msg := NewMessage("msg-1", "user-1", "event-1", "hi", time.Now())

	deny := access.Decision{Allow: false, Reason: "not accepted"}
	_, err := disc.Post(msg, deny)
	assert.ErrorIs(t, err, ErrAccessDenied)

	allow := access.Decision{Allow: true}
	messages, _ := disc.Read(allow)
	assert.Empty(t, messages)
}

func TestDiscussion_Post_WrongEvent(t *testing.T) {
	disc := NewDiscussion("event-1")
	msg := NewMessage("msg-1", "user-1", "event-2", "hi", time.Now())

	_, err := disc.Post(msg, access.Decision{Allow: true})
	assert.ErrorIs(t, err, ErrMsgNotBelongsEvent)
}

func TestDiscussion_Read_Denied(t *testing.T) {
	disc := NewDiscussion("event-1")
	_, err := disc.Read(access.Decision{Allow: false})
	assert.ErrorIs(t, err, ErrAccessDenied)
}
