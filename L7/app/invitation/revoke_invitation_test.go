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

func TestRevokeInvitationService(t *testing.T) {
	organizerID := domain.UserID("org-1")
	otherUserID := domain.UserID("other-1")

	activeEvent := access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusActive}

	tests := []struct {
		name          string
		currentUserID domain.UserID
		eventRef      access.EventRef
		inv           *invitation.Invitation
		expectedError error
		checkStatus   domain.InvitationStatus
		checkPublish  bool
	}{
		{
			name:          "Успешный отзыв организатором",
			currentUserID: organizerID,
			eventRef:      activeEvent,
			inv:           invitation.NewInvitation("inv-1", "event-1", "guest@mail.ru"),
			expectedError: nil,
			checkStatus:   invitation.StatusRevoked,
			checkPublish:  true,
		},
		{
			name:          "Отказ: отзывает не организатор",
			currentUserID: otherUserID,
			eventRef:      activeEvent,
			inv:           invitation.NewInvitation("inv-1", "event-1", "guest@mail.ru"),
			expectedError: app.ErrForbidden,
			checkStatus:   invitation.StatusPending,
			checkPublish:  false,
		},
		{
			name:          "Отказ: отзыв уже отозванного",
			currentUserID: organizerID,
			eventRef:      activeEvent,
			inv: func() *invitation.Invitation {
				i := invitation.NewInvitation("inv-1", "event-1", "guest@mail.ru")
				_ = i.Revoke()
				return i
			}(),
			expectedError: invitation.ErrAlreadyRevoked,
			checkStatus:   invitation.StatusRevoked,
			checkPublish:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &app.mockInvitationRepo{
				items: map[domain.InvitationID]*invitation.Invitation{
					tt.inv.ID(): tt.inv,
				},
			}
			identity := &app.mockIdentity{userID: tt.currentUserID, email: "any@mail.ru"}
			eventQuery := &app.mockEventQuery{ref: tt.eventRef}
			publisher := &app.mockPublisher{}

			service := NewRevokeInvitationService(eventQuery, identity, repo, publisher)

			err := service.Execute("inv-1")

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.checkStatus, repo.items["inv-1"].Status())

			if tt.checkPublish {
				assert.Equal(t, domain.EventID("event-1"), publisher.publishedEventID)
			} else {
				assert.Empty(t, publisher.publishedEventID)
			}
		})
	}
}
