package access

import (
	"L7/domain"
	"L7/domain/invitation"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGuestAccessPolicy(t *testing.T) {
	const (
		organizerID    = domain.UserID("user-organizer")
		guestID        = domain.UserID("user-guest")
		guestEmail     = "guest@example.com"
		organizerEmail = "organizer@example.com"
	)

	activeEvent := EventRef{
		ID:          "event-1",
		OrganizerID: organizerID,
		Status:      StatusActive,
	}

	cancelledEvent := activeEvent
	cancelledEvent.Status = StatusCancelled

	baseOrg := invitation.NewInvitation("inv-1", "event-1", organizerEmail)
	organizerInv, _ := baseOrg.Accept(organizerID)

	baseAcc := invitation.NewInvitation("inv-1", "event-1", guestEmail)
	acceptedInv, _ := baseAcc.Accept(guestID)

	pendingInv := invitation.NewInvitation("inv-2", "event-1", guestEmail)

	baseRev := invitation.NewInvitation("inv-3", "event-1", guestEmail)
	revokedInv, _ := baseRev.Revoke()

	baseOther := invitation.NewInvitation("inv-4", "event-1", "other@example.com")
	otherInv, _ := baseOther.Accept(domain.UserID("other-user"))

	policy := NewGuestAccessPolicy()

	tests := []struct {
		name        string
		action      string
		event       EventRef
		inv         *invitation.Invitation
		user        domain.UserID
		email       string
		expectAllow bool
	}{
		{
			name:        "Организатор НЕ может читать обсуждение своего события",
			action:      "read_discussion",
			event:       activeEvent,
			inv:         &organizerInv,
			user:        organizerID,
			email:       organizerEmail,
			expectAllow: false,
		},
		{
			name:        "Организатор НЕ может писать в обсуждение",
			action:      "post_message",
			event:       activeEvent,
			inv:         &organizerInv,
			user:        organizerID,
			email:       organizerEmail,
			expectAllow: false,
		},
		{
			name:        "Гость с Accepted может читать обсуждение",
			action:      "read_discussion",
			event:       activeEvent,
			inv:         &acceptedInv,
			user:        guestID,
			email:       guestEmail,
			expectAllow: true,
		},
		{
			name:        "Гость с Pending НЕ может читать обсуждение (R1)",
			action:      "read_discussion",
			event:       activeEvent,
			inv:         &pendingInv,
			user:        guestID,
			email:       guestEmail,
			expectAllow: false,
		},
		{
			name:        "Гость с Revoked НЕ может писать (R3)",
			action:      "post_message",
			event:       activeEvent,
			inv:         &revokedInv,
			user:        guestID,
			email:       guestEmail,
			expectAllow: false,
		},
		{
			name:        "Чужое приглашение НЕ дает доступ (R6)",
			action:      "read_discussion",
			event:       activeEvent,
			inv:         &otherInv,
			user:        guestID,
			email:       guestEmail,
			expectAllow: false,
		},
		{
			name:        "В отмененном событии нельзя читать обсуждение",
			action:      "read_discussion",
			event:       cancelledEvent,
			inv:         &acceptedInv,
			user:        guestID,
			email:       guestEmail,
			expectAllow: false,
		},
		{
			name:        "Организатор МОЖЕТ читать свои подарки",
			action:      "read_gifts",
			event:       activeEvent,
			inv:         &organizerInv,
			user:        organizerID,
			email:       organizerEmail,
			expectAllow: true,
		},
		{
			name:        "Гость с Accepted МОЖЕТ читать подарки",
			action:      "read_gifts",
			event:       activeEvent,
			inv:         &acceptedInv,
			user:        guestID,
			email:       guestEmail,
			expectAllow: true,
		},
		{
			name:        "Гость с Pending НЕ может читать подарки",
			action:      "read_gifts",
			event:       activeEvent,
			inv:         &pendingInv,
			user:        guestID,
			email:       guestEmail,
			expectAllow: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var decision Decision
			switch tt.action {
			case "read_discussion":
				decision = policy.CanReadDiscussion(tt.event, tt.inv, tt.user, tt.email)
			case "post_message":
				decision = policy.CanPostMessage(tt.event, tt.inv, tt.user, tt.email)
			case "read_gifts":
				decision = policy.CanReadGiftList(tt.event, tt.inv, tt.user, tt.email)
			default:
				t.Fatalf("unknown action: %s", tt.action)
			}

			assert.Equal(t, tt.expectAllow, decision.Allow, "Неверное решение доступа")
			if !tt.expectAllow {
				assert.NotEmpty(t, decision.Reason, "При отказе должна быть указана причина")
			}
		})
	}
}
