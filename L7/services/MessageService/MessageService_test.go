package MessageService

import (
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/domain/invitation"
	"L7/services"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostMessageService(t *testing.T) {
	guestID := domain.UserID("guest-1")
	guestEmail := "guest@example.com"
	organizerID := domain.UserID("org-1")

	activeEvent := access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.EventActive}

	tests := []struct {
		name          string
		userID        domain.UserID
		userEmail     string
		eventRef      access.EventRef
		makeInv       func() *invitation.Invitation
		expectedError error
	}{
		{
			name:      "Успешное написание сообщения",
			userID:    guestID,
			userEmail: guestEmail,
			eventRef:  activeEvent,
			makeInv: func() *invitation.Invitation {
				base := invitation.NewInvitation("inv-1", "event-1", guestEmail)
				acc, _ := base.Accept(guestID)
				return &acc
			},
		},
		{
			name:      "Отказ: гость не принял приглашение (Pending)",
			userID:    guestID,
			userEmail: guestEmail,
			eventRef:  activeEvent,
			makeInv: func() *invitation.Invitation {
				inv := invitation.NewInvitation("inv-2", "event-1", guestEmail)
				return &inv
			},
			expectedError: services.ErrAccessDenied,
		},
		{
			name:      "Отказ: организатор пытается писать в свое обсуждение",
			userID:    organizerID,
			userEmail: "org@example.com",
			eventRef:  activeEvent,
			makeInv: func() *invitation.Invitation {
				inv := invitation.NewInvitation("inv-3", "event-1", "org@example.com")
				return &inv
			},
			expectedError: services.ErrAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := tt.makeInv()
			repoInv := &services.MockInvitationRepo{
				Items: map[domain.InvitationID]*invitation.Invitation{inv.ID(): inv},
			}
			repoDisc := &services.MockDiscussionRepo{Items: make(map[domain.EventID]*discussion.Discussion)}
			identity := &services.MockIdentity{UserID: tt.userID, Email: tt.userEmail}
			eventQuery := &services.MockEventQuery{Refs: map[domain.EventID]access.EventRef{
				"event-1": tt.eventRef,
			}}
			policy := access.NewGuestAccessPolicy()

			service := NewPostService(eventQuery, identity, repoInv, repoDisc, policy)
			err := service.PostMessage("event-1", "Привет!")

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
				assert.Equal(t, "Привет!", messages[0].Text())
			}
		})
	}
}
