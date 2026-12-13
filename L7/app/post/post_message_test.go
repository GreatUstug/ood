package post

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

func TestPostMessageService(t *testing.T) {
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
			name:          "Успешное написание сообщения",
			userID:        guestID,
			userEmail:     guestEmail,
			eventRef:      activeEvent,
			inv:           acceptedInv,
			expectedError: nil,
		},
		{
			name:          "Отказ: гость не принял приглашение (Pending)",
			userID:        guestID,
			userEmail:     guestEmail,
			eventRef:      activeEvent,
			inv:           invitation.NewInvitation("inv-2", "event-1", guestEmail),
			expectedError: app.ErrAccessDenied,
		},
		{
			name:          "Отказ: организатор пытается писать в свое обсуждение",
			userID:        organizerID,
			userEmail:     "org@example.com",
			eventRef:      activeEvent,
			inv:           invitation.NewInvitation("inv-3", "event-1", "org@example.com"), // даже если приглашение есть
			expectedError: app.ErrAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoInv := &app.MockInvitationRepo{
				Items: map[domain.InvitationID]*invitation.Invitation{
					tt.inv.ID(): tt.inv,
				},
			}
			repoDisc := &app.MockDiscussionRepo{Items: make(map[domain.EventID]*discussion.Discussion)}
			identity := &app.MockIdentity{UserID: tt.userID, Email: tt.userEmail}
			eventQuery := &app.MockEventQuery{Ref: tt.eventRef}
			policy := access.NewGuestAccessPolicy()

			service := NewPostMessageService(eventQuery, identity, repoInv, repoDisc, policy)

			err := service.Execute("event-1", "Привет!")

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)

				disc := repoDisc.Items["event-1"]
				if disc != nil {
					msgs, _ := disc.Read(access.Decision{Allow: true})
					assert.Empty(t, msgs)
				}
			} else {
				require.NoError(t, err)

				disc := repoDisc.Items["event-1"]
				require.NotNil(t, disc)
				messages, _ := disc.Read(access.Decision{Allow: true})
				assert.Len(t, messages, 1)
				assert.Equal(t, "Привет!", messages[0].Text)
			}
		})
	}
}
