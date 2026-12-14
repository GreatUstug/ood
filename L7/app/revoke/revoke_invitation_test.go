package revoke

import (
	"L7/app"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/invitation"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRevokeInvitationService(t *testing.T) {
	organizerID := domain.UserID("org-1")
	otherUserID := domain.UserID("other-1")

	activeEvent := access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusActive}

	tests := []struct {
		name          string
		currentUserID domain.UserID
		eventRef      access.EventRef
		makeInv       func() *invitation.Invitation
		expectedError error
		checkStatus   domain.InvitationStatus
		checkPublish  bool
	}{
		{
			name:          "Успешный отзыв организатором",
			currentUserID: organizerID,
			eventRef:      activeEvent,
			makeInv: func() *invitation.Invitation {
				inv := invitation.NewInvitation("inv-1", "event-1", "guest@mail.ru")
				return &inv
			},
			checkStatus:  invitation.StatusRevoked,
			checkPublish: true,
		},
		{
			name:          "Отказ: отзывает не организатор",
			currentUserID: otherUserID,
			eventRef:      activeEvent,
			makeInv: func() *invitation.Invitation {
				inv := invitation.NewInvitation("inv-1", "event-1", "guest@mail.ru")
				return &inv
			},
			expectedError: app.ErrForbidden,
			checkStatus:   invitation.StatusPending,
		},
		{
			name:          "Отказ: отзыв уже отозванного",
			currentUserID: organizerID,
			eventRef:      activeEvent,
			makeInv: func() *invitation.Invitation {
				base := invitation.NewInvitation("inv-1", "event-1", "guest@mail.ru")
				revoked, _ := base.Revoke()
				return &revoked
			},
			expectedError: invitation.ErrAlreadyRevoked,
			checkStatus:   invitation.StatusRevoked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := tt.makeInv()
			repo := &app.MockInvitationRepo{
				Items: map[domain.InvitationID]*invitation.Invitation{inv.ID(): inv},
			}
			identity := &app.MockIdentity{UserID: tt.currentUserID, Email: "any@mail.ru"}
			eventQuery := &app.MockEventQuery{Refs: map[domain.EventID]access.EventRef{
				"event-1": tt.eventRef,
			}}
			publisher := &app.MockPublisher{}

			service := NewRevokeInvitationService(eventQuery, identity, repo, publisher)
			err := service.Execute("inv-1")

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.checkStatus, repo.Items["inv-1"].Status())

			if tt.checkPublish {
				assert.Equal(t, domain.EventID("event-1"), publisher.PublishedEventID)
			} else {
				assert.Empty(t, publisher.PublishedEventID)
			}
		})
	}
}
