package GuestService

import (
	"L7/domain"
	"L7/domain/access"
	"L7/services"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInviteGuestService(t *testing.T) {
	organizerID := domain.UserID("user-organizer")
	organizerEmail := "organizer@example.com"

	activeEvent := access.EventRef{ID: "event-1", OrganizerID: organizerID, Status: access.StatusActive}

	tests := []struct {
		name          string
		userID        domain.UserID
		userEmail     string
		targetEmail   string
		eventRef      access.EventRef
		expectedError error
	}{
		{
			name:        "Успешное приглашение гостя",
			userID:      organizerID,
			userEmail:   organizerEmail,
			targetEmail: "guest@example.com",
			eventRef:    activeEvent,
		},
		{
			name:          "Ошибка: приглашает не организатор",
			userID:        "other-user",
			userEmail:     "other@example.com",
			targetEmail:   "guest@example.com",
			eventRef:      activeEvent,
			expectedError: services.ErrForbidden,
		},
		{
			name:          "Ошибка: событие отменено",
			userID:        organizerID,
			userEmail:     organizerEmail,
			targetEmail:   "guest@example.com",
			eventRef:      access.EventRef{ID: "event-1", OrganizerID: organizerID, Status: access.StatusCancelled},
			expectedError: services.ErrEventCancelled,
		},
		{
			name:          "Ошибка: приглашение самого себя",
			userID:        organizerID,
			userEmail:     organizerEmail,
			targetEmail:   organizerEmail,
			eventRef:      activeEvent,
			expectedError: services.ErrCannotInviteSelf,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &services.MockInvitationRepo{}
			identity := &services.MockIdentity{UserID: tt.userID, Email: tt.userEmail}
			eventQuery := &services.MockEventQuery{Refs: map[domain.EventID]access.EventRef{
				"event-1": tt.eventRef,
			}}

			service := NewGuestService(eventQuery, identity, repo)
			inv, err := service.InviteGuest("event-1", tt.targetEmail)

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, inv)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, inv)
				assert.Equal(t, tt.targetEmail, inv.Email())
				assert.Len(t, repo.Saved, 1)
			}
		})
	}
}

func TestInviteGuest_Idempotent(t *testing.T) {
	organizerID := domain.UserID("org-1")
	organizerEmail := "org@example.com"

	repo := &services.MockInvitationRepo{}
	identity := &services.MockIdentity{UserID: organizerID, Email: organizerEmail}
	eventQuery := &services.MockEventQuery{Refs: map[domain.EventID]access.EventRef{
		"event-1": {ID: "event-1", OrganizerID: organizerID, Status: access.StatusActive},
	}}

	service := NewGuestService(eventQuery, identity, repo)

	inv1, err := service.InviteGuest("event-1", "guest@example.com")
	require.NoError(t, err)

	inv2, err := service.InviteGuest("event-1", "guest@example.com")
	require.NoError(t, err)

	assert.Equal(t, inv1.ID(), inv2.ID(), "повторное приглашение возвращает существующее")
	assert.Len(t, repo.Saved, 1, "дубликат не создаётся")
}
