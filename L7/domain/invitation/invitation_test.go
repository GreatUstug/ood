package invitation

import (
	"testing"

	"L7/domain"

	"github.com/stretchr/testify/assert"
)

func TestInvitation_Accept_Success(t *testing.T) {
	inv := NewInvitation("inv-1", "event-1", "test@example.com")
	newInv, err := inv.Accept("user-1")

	assert.NoError(t, err)
	assert.Equal(t, StatusAccepted, newInv.Status())
	assert.Equal(t, domain.UserID("user-1"), newInv.AcceptedUserID())

	assert.Equal(t, StatusPending, inv.Status())
	assert.Equal(t, domain.UserID(""), inv.AcceptedUserID())
}

func TestInvitation_Accept_Throws(t *testing.T) {
	tests := []struct {
		name          string
		setup         func() Invitation
		expectedError error
	}{
		{
			name: "Ошибка при попытке Accept уже принятого приглашения",
			setup: func() Invitation {
				inv := NewInvitation("inv-1", "event-1", "test@example.com")
				accepted, _ := inv.Accept("user-1")
				return accepted
			},
			expectedError: ErrAlreadyAccepted,
		},
		{
			name: "Ошибка при попытке Accept уже отозванного приглашения",
			setup: func() Invitation {
				inv := NewInvitation("inv-1", "event-1", "test@example.com")
				revoked, _ := inv.Revoke()
				return revoked
			},
			expectedError: ErrAlreadyRevoked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := tt.setup()
			_, err := inv.Accept("user-1")
			assert.ErrorIs(t, err, tt.expectedError)
		})
	}
}

func TestInvitation_Revoke_Success(t *testing.T) {
	tests := []struct {
		name  string
		setup func() Invitation
	}{
		{
			name: "Revoke на Pending",
			setup: func() Invitation {
				return NewInvitation("inv-1", "event-1", "test@example.com")
			},
		},
		{
			name: "Revoke на Accepted",
			setup: func() Invitation {
				inv := NewInvitation("inv-1", "event-1", "test@example.com")
				accepted, _ := inv.Accept("user-1")
				return accepted
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := tt.setup()
			revoked, err := inv.Revoke()
			assert.NoError(t, err)
			assert.Equal(t, StatusRevoked, revoked.Status())

			assert.NotEqual(t, StatusRevoked, inv.Status())
		})
	}
}

func TestInvitation_Revoke_Throws(t *testing.T) {
	inv := NewInvitation("inv-1", "event-1", "test@example.com")
	revoked, _ := inv.Revoke()
	_, err := revoked.Revoke()
	assert.ErrorIs(t, err, ErrAlreadyRevoked)
}
