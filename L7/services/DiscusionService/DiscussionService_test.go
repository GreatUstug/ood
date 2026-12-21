package DiscusionService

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

func TestReadDiscussionService(t *testing.T) {
	guestID := domain.UserID("guest-1")
	guestEmail := "guest@example.com"
	organizerID := domain.UserID("org-1")

	activeEvent := access.EventRef{ID: "event-1", OrganizerID: organizerID, Status: access.StatusActive}

	tests := []struct {
		name          string
		userID        domain.UserID
		userEmail     string
		eventRef      access.EventRef
		makeInv       func() *invitation.Invitation
		expectedError error
	}{
		{
			name:      "Успешное чтение обсуждения",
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
			name:      "Отказ: гость не принял приглашение",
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
			name:          "Отказ: организатор читает свое обсуждение",
			userID:        organizerID,
			userEmail:     "org@example.com",
			eventRef:      activeEvent,
			makeInv:       func() *invitation.Invitation { return nil },
			expectedError: services.ErrAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseDisc := discussion.NewDiscussion("event-1")
			disc, _ := baseDisc.Post(discussion.Message{
				ID: "msg-1", AuthorID: guestID, EventID: "event-1", Text: "Привет!",
			}, access.Decision{Allow: true})

			repoInv := &services.MockInvitationRepo{
				Items: map[domain.InvitationID]*invitation.Invitation{},
			}
			if inv := tt.makeInv(); inv != nil {
				repoInv.Items[inv.ID()] = inv
			}

			repoDisc := &services.MockDiscussionRepo{
				Items: map[domain.EventID]*discussion.Discussion{"event-1": &disc},
			}

			identity := &services.MockIdentity{UserID: tt.userID, Email: tt.userEmail}
			eventQuery := &services.MockEventQuery{Refs: map[domain.EventID]access.EventRef{
				"event-1": tt.eventRef,
			}}
			policy := access.NewGuestAccessPolicy()

			service := NewDiscussionService(eventQuery, identity, repoInv, repoDisc, policy)
			messages, err := service.ReadDiscussion("event-1")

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

// R5: гость одного события не видит обсуждение другого по известному ID.
func TestReadDiscussion_AnotherEvent_Denied(t *testing.T) {
	guestID := domain.UserID("guest-1")
	guestEmail := "guest@example.com"
	org1 := domain.UserID("org-1")
	org2 := domain.UserID("org-2")

	baseInv := invitation.NewInvitation("inv-1", "event-1", guestEmail)
	acceptedInv, _ := baseInv.Accept(guestID)

	baseDisc1 := discussion.NewDiscussion("event-1")
	disc1, _ := baseDisc1.Post(discussion.Message{
		ID: "m1", AuthorID: guestID, EventID: "event-1", Text: "event 1",
	}, access.Decision{Allow: true})

	baseDisc2 := discussion.NewDiscussion("event-2")
	disc2, _ := baseDisc2.Post(discussion.Message{
		ID: "m2", AuthorID: org2, EventID: "event-2", Text: "event 2 secret",
	}, access.Decision{Allow: true})

	repoInv := &services.MockInvitationRepo{
		Items: map[domain.InvitationID]*invitation.Invitation{acceptedInv.ID(): &acceptedInv},
	}
	repoDisc := &services.MockDiscussionRepo{
		Items: map[domain.EventID]*discussion.Discussion{
			"event-1": &disc1,
			"event-2": &disc2,
		},
	}
	identity := &services.MockIdentity{UserID: guestID, Email: guestEmail}
	eventQuery := &services.MockEventQuery{Refs: map[domain.EventID]access.EventRef{
		"event-1": {ID: "event-1", OrganizerID: org1, Status: access.StatusActive},
		"event-2": {ID: "event-2", OrganizerID: org2, Status: access.StatusActive},
	}}
	policy := access.NewGuestAccessPolicy()

	service := NewDiscussionService(eventQuery, identity, repoInv, repoDisc, policy)

	msgs1, err := service.ReadDiscussion("event-1")
	require.NoError(t, err)
	assert.Len(t, msgs1, 1)

	msgs2, err := service.ReadDiscussion("event-2")
	assert.ErrorIs(t, err, services.ErrAccessDenied)
	assert.Nil(t, msgs2)
}
