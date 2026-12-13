package read

import (
	"L7/app"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/domain/invitation"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadDiscussionService(t *testing.T) {
	guestID := domain.UserID("guest-1")
	guestEmail := "guest@example.com"
	organizerID := domain.UserID("org-1")

	activeEvent := access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusActive}

	acceptedInv := invitation.NewInvitation("inv-1", "event-1", guestEmail)
	_ = acceptedInv.Accept()

	tests := []struct {
		name          string
		userID        domain.UserID
		userEmail     string
		eventRef      access.EventRef
		inv           *invitation.Invitation
		expectedError error
	}{
		{
			name:          "Успешное чтение обсуждения",
			userID:        guestID,
			userEmail:     guestEmail,
			eventRef:      activeEvent,
			inv:           acceptedInv,
			expectedError: nil,
		},
		{
			name:          "Отказ: гость не принял приглашение",
			userID:        guestID,
			userEmail:     guestEmail,
			eventRef:      activeEvent,
			inv:           invitation.NewInvitation("inv-2", "event-1", guestEmail),
			expectedError: app.ErrAccessDenied,
		},
		{
			name:          "Отказ: организатор читает свое обсуждение",
			userID:        organizerID,
			userEmail:     "org@example.com",
			eventRef:      activeEvent,
			inv:           nil,
			expectedError: app.ErrAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			disc := discussion.NewDiscussion("event-1")
			_ = disc.Post(discussion.Message{
				ID: "msg-1", AuthorID: guestID, EventID: "event-1", Text: "Привет!",
			}, access.Decision{Allow: true})

			repoInv := &app.MockInvitationRepo{
				Items: map[domain.InvitationID]*invitation.Invitation{},
			}
			if tt.inv != nil {
				repoInv.Items[tt.inv.ID()] = tt.inv
			}

			repoDisc := &app.MockDiscussionRepo{
				Items: map[domain.EventID]*discussion.Discussion{
					"event-1": disc,
				},
			}

			identity := &app.MockIdentity{UserID: tt.userID, Email: tt.userEmail}
			eventQuery := &app.MockEventQuery{Ref: tt.eventRef}
			policy := access.NewGuestAccessPolicy()

			service := NewReadDiscussionService(eventQuery, identity, repoInv, repoDisc, policy)

			messages, err := service.Execute("event-1")

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, messages)
			} else {
				require.NoError(t, err)
				assert.Len(t, messages, 1)
				assert.Equal(t, "Привет!", messages[0].Text)
			}
		})
	}
}
