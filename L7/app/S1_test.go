package app

import (
	"context"
	"testing"

	"L7/domain"
	"L7/domain/access"
	"L7/domain/invitation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockIdentity struct {
	userID domain.UserID
	email  string
}

func (m *mockIdentity) CurrentUser(ctx context.Context) (domain.UserID, string) {
	return m.userID, m.email
}

type mockEventQuery struct {
	ref access.EventRef
	err error
}

func (m *mockEventQuery) GetEventRef(ctx context.Context, eventID domain.EventID) (access.EventRef, error) {
	return m.ref, m.err
}

type mockInvitationRepo struct {
	saved []*invitation.Invitation
}

func (m *mockInvitationRepo) Save(ctx context.Context, inv *invitation.Invitation) error {
	m.saved = append(m.saved, inv)
	return nil
}
func (m *mockInvitationRepo) FindByID(ctx context.Context, id domain.InvitationID) (*invitation.Invitation, error) {
	return nil, nil // Не используется в этом тесте
}
func (m *mockInvitationRepo) FindByEventAndEmail(ctx context.Context, eventID domain.EventID, email string) (*invitation.Invitation, error) {
	for _, inv := range m.saved {
		if inv.EventID() == eventID && inv.Email() == email {
			return inv, nil
		}
	}
	return nil, nil
}
func (m *mockInvitationRepo) FindAcceptedByEvent(ctx context.Context, eventID domain.EventID) ([]*invitation.Invitation, error) {
	return nil, nil
}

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
			targetEmail:   organizerEmail, // совпадает с userEmail
			eventRef:      activeEvent,
			expectedError: ErrCannotInviteSelf,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Собираем сервис с моками
			repo := &mockInvitationRepo{}
			identity := &mockIdentity{userID: tt.userID, email: tt.userEmail}
			eventQuery := &mockEventQuery{ref: tt.eventRef}

			service := NewInviteGuestService(eventQuery, identity, repo)

			// Выполняем сценарий
			inv, err := service.Execute(ctx, "event-1", tt.targetEmail)

			// Проверяем результаты
			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, inv)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, inv)
				assert.Equal(t, tt.targetEmail, inv.Email())
				assert.Len(t, repo.saved, 1) // Проверяем, что реально сохранили
			}
		})
	}
}
