package InvitationService

import (
	"L7/domain"
	"L7/domain/access"
	"L7/domain/invitation"
	"L7/services"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAcceptInvitationService(t *testing.T) {
	guestID := domain.UserID("guest-1")
	guestEmail := "guest@example.com"
	organizerID := domain.UserID("org-1")

	activeRef := access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.EventActive}
	cancelledRef := access.EventRef{ID: "event-1", OrganizerID: organizerID, State: access.EventCancelled}

	tests := []struct {
		name          string
		currentUserID domain.UserID
		currentEmail  string
		eventRef      access.EventRef
		invID         domain.InvitationID
		putInRepo     bool
		expectedError error
		checkStatus   func(t *testing.T, inv *invitation.Invitation)
		checkPublish  bool
	}{
		{
			name:          "Успешное принятие приглашения",
			currentUserID: guestID,
			currentEmail:  guestEmail,
			eventRef:      activeRef,
			invID:         "inv-1",
			putInRepo:     true,
			checkStatus: func(t *testing.T, inv *invitation.Invitation) {
				assert.Equal(t, invitation.StatusAccepted, inv.Status())
				assert.Equal(t, guestID, inv.AcceptedUserID())
			},
			checkPublish: true,
		},
		{
			name:          "Отказ: чужое приглашение",
			currentUserID: "other-user",
			currentEmail:  "other@example.com",
			eventRef:      activeRef,
			invID:         "inv-1",
			putInRepo:     true,
			expectedError: services.ErrForbidden,
			checkStatus: func(t *testing.T, inv *invitation.Invitation) {
				assert.Equal(t, invitation.StatusPending, inv.Status())
			},
		},
		{
			name:          "Отказ: событие отменено",
			currentUserID: guestID,
			currentEmail:  guestEmail,
			eventRef:      cancelledRef,
			invID:         "inv-1",
			putInRepo:     true,
			expectedError: services.ErrEventCancelled,
			checkStatus: func(t *testing.T, inv *invitation.Invitation) {
				assert.Equal(t, invitation.StatusPending, inv.Status())
			},
		},
		{
			name:          "Отказ: приглашение не найдено",
			currentUserID: guestID,
			currentEmail:  guestEmail,
			eventRef:      activeRef,
			invID:         "non-existent-id",
			putInRepo:     false,
			expectedError: services.ErrInvitationNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &services.MockInvitationRepo{Items: map[domain.InvitationID]*invitation.Invitation{}}
			if tt.putInRepo {
				base := invitation.NewInvitation(tt.invID, "event-1", guestEmail)
				repo.Items[tt.invID] = &base
			}

			identity := &services.MockIdentity{UserID: tt.currentUserID, Email: tt.currentEmail}
			eventQuery := &services.MockEventQuery{Refs: map[domain.EventID]access.EventRef{
				"event-1": tt.eventRef,
			}}
			publisher := &services.MockPublisher{}

			service := NewInvitationService(eventQuery, identity, repo, publisher)
			err := service.AcceptInvite(tt.invID)

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				require.NoError(t, err)
			}

			if tt.checkStatus != nil && repo.Items[tt.invID] != nil {
				tt.checkStatus(t, repo.Items[tt.invID])
			}

			if tt.checkPublish {
				assert.Equal(t, domain.EventID("event-1"), publisher.PublishedEventID)
				assert.Contains(t, publisher.Participants, guestID)
			} else {
				assert.Empty(t, publisher.PublishedEventID)
			}
		})
	}
}
