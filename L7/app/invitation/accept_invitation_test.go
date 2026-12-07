package invitation

import (
	"L7/app"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/invitation"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAcceptInvitationService(t *testing.T) {
	guestID := domain.UserID("guest-1")
	guestEmail := "guest@example.com"
	organizerID := domain.UserID("org-1")

	inv := invitation.NewInvitation("inv-1", "event-1", guestEmail)
	repo := &app.mockInvitationRepo{
		items: map[domain.InvitationID]*invitation.Invitation{
			"inv-1": inv,
		},
	}

	tests := []struct {
		name          string
		currentUserID domain.UserID
		currentEmail  string
		eventRef      access.EventRef
		invID         domain.InvitationID
		expectedError error
		checkStatus   func(t *testing.T, inv *invitation.Invitation)
		checkPublish  bool
	}{
		{
			name:          "Успешное принятие приглашения",
			currentUserID: guestID,
			currentEmail:  guestEmail,
			eventRef:      access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusActive},
			invID:         "inv-1",
			expectedError: nil,
			checkStatus: func(t *testing.T, inv *invitation.Invitation) {
				assert.Equal(t, invitation.StatusAccepted, inv.Status())
			},
			checkPublish: true,
		},
		{
			name:          "Отказ: чужое приглашение",
			currentUserID: "other-user",
			currentEmail:  "other@example.com",
			eventRef:      access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusActive},
			invID:         "inv-1",
			expectedError: app.ErrForbidden,
			checkStatus: func(t *testing.T, inv *invitation.Invitation) {
				assert.Equal(t, invitation.StatusPending, inv.Status())
			},
			checkPublish: false,
		},
		{
			name:          "Отказ: событие отменено",
			currentUserID: guestID,
			currentEmail:  guestEmail,
			eventRef:      access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusCancelled},
			invID:         "inv-1",
			expectedError: app.ErrEventCancelled,
			checkStatus: func(t *testing.T, inv *invitation.Invitation) {
				assert.Equal(t, invitation.StatusPending, inv.Status())
			},
			checkPublish: false,
		},
		{
			name:          "Отказ: приглашение не найдено",
			currentUserID: guestID,
			currentEmail:  guestEmail,
			eventRef:      access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusActive},
			invID:         "non-existent-id",
			expectedError: app.ErrNotFound,
			checkStatus:   nil,
			checkPublish:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			identity := &app.mockIdentity{userID: tt.currentUserID, email: tt.currentEmail}
			eventQuery := &app.mockEventQuery{ref: tt.eventRef}
			publisher := &app.mockPublisher{}

			_ = inv.Revoke()
			inv = invitation.NewInvitation("inv-1", "event-1", guestEmail)
			repo.items["inv-1"] = inv

			service := NewAcceptInvitationService(eventQuery, identity, repo, publisher)

			err := service.Execute(tt.invID)

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				require.NoError(t, err)
			}

			if tt.checkStatus != nil {
				tt.checkStatus(t, repo.items["inv-1"])
			}

			if tt.checkPublish {
				assert.Equal(t, domain.EventID("event-1"), publisher.publishedEventID)
				assert.Contains(t, publisher.participants, domain.UserID(guestEmail))
			} else {
				assert.Empty(t, publisher.publishedEventID)
			}
		})
	}
}
