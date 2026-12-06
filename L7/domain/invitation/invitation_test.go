package invitation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInvitation_Accept_Success(t *testing.T) {
	inv := NewInvitation("inv-1", "event-1", "1", "test@example.com")
	err := inv.Accept()
	assert.NoError(t, err)
	assert.Equal(t, StatusAccepted, inv.Status())
}

func TestInvitation_Accept_Throws(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(inv *Invitation)
		expectedError error
	}{
		{
			name: "Ошибка при попытке Accept уже принятого приглашения",
			setup: func(inv *Invitation) {
				_ = inv.Accept()
			},
			expectedError: ErrAlreadyAccepted,
		},
		{
			name: "Ошибка при попытке Accept уже отозванного приглашения",
			setup: func(inv *Invitation) {
				_ = inv.Revoke()
			},
			expectedError: ErrAlreadyRevoked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := NewInvitation("inv-1", "event-1", "1", "test@example.com")
			tt.setup(inv)
			err := inv.Accept()
			assert.ErrorIs(t, err, tt.expectedError)
		})
	}
}

func TestInvitation_Revoke_Throws(t *testing.T) {
	inv := NewInvitation("inv-1", "event-1", "1", "test@example.com")
	err := inv.Revoke()
	err = inv.Revoke()
	assert.ErrorIs(t, err, ErrAlreadyRevoked)
}

func TestInvitation_Revoke_Success(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(inv *Invitation)
		expectedError error
	}{
		{
			name: "Успех при попытке Revoke уже принятого приглашения",
			setup: func(inv *Invitation) {
				_ = inv.Accept()
			},
			expectedError: nil,
		},
		{
			name: "Ошибка при попытке Revoke рассматриваемого приглашения",
			setup: func(inv *Invitation) {
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := NewInvitation("inv-1", "event-1", "1", "test@example.com")
			tt.setup(inv)
			err := inv.Revoke()
			assert.ErrorIs(t, err, tt.expectedError)
		})
	}
}
