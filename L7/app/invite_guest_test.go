package app

import (
	"context"
	"testing"

	"L7/domain"
	"L7/domain/access"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInviteGuestService(t *testing.T) {
	ctx := context.Background()
	organizerID := domain.UserID("user-organizer")
	organizerEmail := "organizer@example.com"

	activeEvent := access.EventRef{
		ID:          "event-1",
		OrganizerID: organizerID,
		State:       access.StatusActive,
	}

	tests := []struct {
		name          string
		userID        domain.UserID
		userEmail     string
		targetEmail   string
		eventRef      access.EventRef
		expectedError error
	}{
		{
			name:          "Успешное приглашение гостя",
			userID:        organizerID,
			userEmail:     organizerEmail,
			targetEmail:   "guest@example.com",
			eventRef:      activeEvent,
			expectedError: nil,
		},
		{
			name:          "Ошибка: приглашает не организатор",
			userID:        "other-user",
			userEmail:     "other@example.com",
			targetEmail:   "guest@example.com",
			eventRef:      activeEvent,
			expectedError: ErrForbidden,
		},
		{
			name:          "Ошибка: событие отменено",
			userID:        organizerID,
			userEmail:     organizerEmail,
			targetEmail:   "guest@example.com",
			eventRef:      access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.StatusCancelled},
			expectedError: ErrEventCancelled,
		},
		{
			name:          "Ошибка: приглашение самого себя",
			userID:        organizerID,
			userEmail:     organizerEmail,
			targetEmail:   organizerEmail,
			eventRef:      activeEvent,
			expectedError: ErrCannotInviteSelf,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockInvitationRepo{}
			identity := &mockIdentity{userID: tt.userID, email: tt.userEmail}
			eventQuery := &mockEventQuery{ref: tt.eventRef}

			service := NewInviteGuestService(eventQuery, identity, repo)

			inv, err := service.Execute(ctx, "event-1", tt.targetEmail)

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, inv)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, inv)
				assert.Equal(t, tt.targetEmail, inv.Email())
				assert.Len(t, repo.saved, 1)
			}
		})
	}
}
